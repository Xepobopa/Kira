# Returns usage of the OpenRouter key from HERMES_HOME/.env (agent/.env locally).

import os
import urllib.request
import urllib.error
import json
from pathlib import Path

def fmt(value):
    return f"{value:.2f}".rstrip("0").rstrip(".")

def main():
    hermes_home = Path(os.environ["HERMES_HOME"]) if os.environ.get("HERMES_HOME") else Path(__file__).resolve().parent.parent / "agent"
    env_path = hermes_home / ".env"

    if not env_path.is_file():
        print(f"❌ Файл {env_path} не найден.")
        return

    api_key = None

    for line in env_path.read_text(encoding="utf-8").splitlines():
        line = line.strip()

        if line.startswith("OPENROUTER_API_KEY="):
            api_key = line.split("=", 1)[1].strip().strip('"\'')
            break

    if not api_key:
        print(f"❌ OPENROUTER_API_KEY не найден в {env_path}.")
        return

    request = urllib.request.Request(
        "https://openrouter.ai/api/v1/key",
        headers={"Authorization": f"Bearer {api_key}"},
    )

    try:
        with urllib.request.urlopen(request, timeout=10) as response:
            data = json.load(response)["data"]

        spent = float(data.get("usage") or 0)
        limit = data.get("limit")

        if limit is not None:
            total = float(limit)
            remaining = data.get("limit_remaining")
            remaining = (
                float(remaining)
                if remaining is not None
                else max(0, total - spent)
            )

            print(f"💸 **Потрачено:** ${fmt(spent)} / ${fmt(total)}")
            print(f"💰 **Доступно:** ${fmt(remaining)}")
        else:
            print(f"💸 **Потрачено:** ${fmt(spent)}")
            print("💰 **Доступно:** лимит ключа не установлен")

    except urllib.error.HTTPError as e:
        print(f"❌ Ошибка OpenRouter: HTTP {e.code}")
    except Exception as e:
        print(f"❌ Не удалось получить баланс: {e}")


if __name__ == "__main__":
    main()
