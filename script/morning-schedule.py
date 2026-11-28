"""Provision Kira's managed morning job before the Hermes gateway starts."""

import os
from pathlib import Path

from dotenv import load_dotenv


JOB_NAME = "kira-morning-plan"


def telegram_user_id() -> str:
    """Use only the owner ID supplied from the project's root .env."""
    value = os.environ.get("TG_USER_ID", "").strip()
    if not value.isascii() or not value.isdecimal() or not 0 < int(value) <= 9223372036854775807:
        raise ValueError("TG_USER_ID must be a positive numeric Telegram user ID")
    return str(int(value))


def provision() -> None:
    """Create or reconcile one managed job without changing its pause/run state."""
    user_id = telegram_user_id()
    home = Path(os.environ["HERMES_HOME"])
    load_dotenv(home / ".env", override=False)
    # Import after loading the profile environment; Hermes owns cron persistence.
    from cron.jobs import create_job, list_jobs, parse_schedule, update_job
    from hermes_cli.config import load_config

    config = load_config()
    schedule = config.get("morning_plan", {}).get("schedule", "0 8 * * *")
    timezone = config["timezone"]
    chat_id = (
        os.environ.get("MORNING_PLAN_CHAT_ID")
        or os.environ.get("TELEGRAM_HOME_CHANNEL")
        or user_id
    ).strip()
    if not chat_id.lstrip("-").isdecimal() or int(chat_id) == 0:
        raise ValueError("MORNING_PLAN_CHAT_ID must be a numeric Telegram chat ID")
    thread_id = (
        os.environ.get("MORNING_PLAN_THREAD_ID")
        or os.environ.get("TELEGRAM_HOME_CHANNEL_THREAD_ID")
        or ""
    ).strip()
    if thread_id and (not thread_id.isdecimal() or int(thread_id) <= 0):
        raise ValueError("MORNING_PLAN_THREAD_ID must be a positive Telegram topic ID")
    deliver = f"telegram:{chat_id}" + (f":{thread_id}" if thread_id else "")
    prompt = f"""Ты — Кира. Подготовь утренний план дня для пользователя Telegram с tg_user_id={user_id}.
Отвечай только по-русски. Используй текущую дату запуска и часовой пояс {timezone}.
Обязательно получи актуальные задачи пользователя через MCP Kira: инструмент list_tasks
(его полное имя может иметь префикс). Не полагайся на историю чата или память.
Учитывай задачи и все уровни подзадач, не дублируй детей как независимые корни.
Не включай задачи со статусом done в план и список оставшихся дел, но обходи всё дерево:
незавершённые потомки выполненного родителя остаются в плане. Не исключай поддерево
целиком только по статусу родителя; выполненный родитель может служить лишь контекстом.
Выдели просроченные задачи и сроки на сегодня. Предложи 2–3 разумных следующих действия
с учётом важности, ближайших сроков и зависимостей родитель–подзадачи. Остальные задачи
покажи компактно; отметь рекомендованные пункты. Это предложение, не обязательство:
не выдумывай длительности и часы работы, не назначай новые сроки и не меняй задачи.
Если незавершённых задач нет, честно скажи об этом. Если инструмент недоступен или вернул ошибку,
сообщи, что получить актуальные задачи не удалось, и не выдумывай план.
Напиши коротко и дружелюбно, с удобными для Telegram списками и небольшим количеством
уместных эмодзи. В конце пожелай хорошего дня. Не вызывай отправку сообщения отдельно:
планировщик сам доставит твой итоговый ответ в Telegram."""
    desired = {
        "prompt": prompt,
        "deliver": deliver,
        "timezone": timezone,
        "attach_to_session": True,
        "enabled_toolsets": ["mcp-kira"],
        "no_agent": False,
    }
    matches = [job for job in list_jobs(include_disabled=True) if job["name"] == JOB_NAME]
    if len(matches) > 1:
        raise RuntimeError(f"Multiple {JOB_NAME} jobs exist; resolve duplicates before startup")
    if not matches:
        job = create_job(name=JOB_NAME, schedule=schedule, repeat=None, **desired)
        print(f"Created {JOB_NAME} ({job['id']}): {schedule}, {timezone}")
        return

    job = matches[0]
    updates = {key: value for key, value in desired.items() if job.get(key) != value}
    if job["schedule"] != parse_schedule(schedule):
        updates["schedule"] = schedule
    if job["repeat"].get("times") is not None:
        updates["repeat"] = None
    if updates:
        if update_job(job["id"], updates) is None:
            raise RuntimeError("Morning job disappeared during provisioning")
        print(f"Updated {JOB_NAME} ({job['id']}); pause and run state preserved")
    else:
        print(f"Unchanged {JOB_NAME} ({job['id']})")


if __name__ == "__main__":
    provision()
