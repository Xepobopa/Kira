--
-- PostgreSQL database dump
--

\restrict WqtEGwN2TgcwCFOu2cwfMgWd76Waglh4XprPC1ATDbTknEpkuE3pFKZEEMG1d2f

-- Dumped from database version 17.12 (Debian 17.12-1.pgdg13+1)
-- Dumped by pg_dump version 17.12 (Debian 17.12-1.pgdg13+1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: note_links; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.note_links (
    user_uuid uuid NOT NULL,
    note_uuid uuid NOT NULL,
    target_note_uuid uuid NOT NULL,
    kind text NOT NULL,
    CONSTRAINT note_link_kind CHECK ((kind = ANY (ARRAY['related'::text, 'subnote'::text]))),
    CONSTRAINT note_link_not_self CHECK ((note_uuid <> target_note_uuid))
);


--
-- Name: notes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notes (
    uuid uuid DEFAULT gen_random_uuid() NOT NULL,
    user_uuid uuid NOT NULL,
    full_content text NOT NULL,
    short_description text NOT NULL,
    topic text NOT NULL,
    subtopic text NOT NULL,
    intent text NOT NULL
);


--
-- Name: tasks; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.tasks (
    uuid uuid DEFAULT gen_random_uuid() NOT NULL,
    user_uuid uuid NOT NULL,
    title text NOT NULL,
    description text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    deadline timestamp with time zone,
    parent_uuid uuid,
    importance text DEFAULT 'normal'::text NOT NULL,
    status text DEFAULT 'todo'::text NOT NULL,
    done_at timestamp with time zone,
    CONSTRAINT task_done_at CHECK (((status = 'done'::text) = (done_at IS NOT NULL))),
    CONSTRAINT task_importance CHECK ((importance = ANY (ARRAY['high'::text, 'normal'::text, 'low'::text]))),
    CONSTRAINT task_not_own_parent CHECK (((parent_uuid IS NULL) OR (parent_uuid <> uuid))),
    CONSTRAINT task_status CHECK ((status = ANY (ARRAY['todo'::text, 'in_progress'::text, 'done'::text])))
);


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    uuid uuid DEFAULT gen_random_uuid() NOT NULL,
    telegram_user_id bigint NOT NULL
);


--
-- Data for Name: note_links; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.note_links (user_uuid, note_uuid, target_note_uuid, kind) FROM stdin;
15f145c8-4e5a-42a2-9e36-4dce0bc5a384	6ee91c79-ff96-4a7d-972b-75b4638ab912	b1565255-1c82-4de2-97e7-cfed31a59d28	subnote
15f145c8-4e5a-42a2-9e36-4dce0bc5a384	1deed8ed-33a5-40b9-9127-bed9bd3903fd	b1565255-1c82-4de2-97e7-cfed31a59d28	subnote
15f145c8-4e5a-42a2-9e36-4dce0bc5a384	e0d5398d-9821-4770-9bf5-0f0c70c1819b	b1565255-1c82-4de2-97e7-cfed31a59d28	subnote
\.


--
-- Data for Name: notes; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.notes (uuid, user_uuid, full_content, short_description, topic, subtopic, intent) FROM stdin;
7fa4c371-dd4e-4aab-adf5-860b93ad7006	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	https://ascolor.eu	Хороший магазин с heavyweight базовыми вещами	Одежда	база	
652fb11f-09b1-4fb4-a03e-252f5b2606f6	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Загрузить стирку	Загрузить стирку	home		
dfa6f38c-9727-44a7-8e30-92efac44c851	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Купить витамины D	Купить витамины D	health		buy
a3d5c94e-513e-4e03-9285-f2d61b665115	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Билет на концерт группы Skillet, 15.07, Братислава: https://tickets.westlive.com/skillet-bratislava/order/RBBWK/xa2claiocqqxuwzx/download/31067/pdf				
b1565255-1c82-4de2-97e7-cfed31a59d28	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Программа тренировок: раздел с материалами и направлениями для изучения (периодизация, ротация упражнений, длительность тренировок).	Родительский раздел: программа тренировок	Тренировки	Программа тренировок	
6ee91c79-ff96-4a7d-972b-75b4638ab912	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Разобрать метод variation cycle / IP method — ротация видов упражнений в программе тренировок. Что изучить: зачем менять упражнения (вариация), когда их менять, как выбирать замены под ту же группу мышц.\n\nСсылка: https://www.instagram.com/reel/DdvptBCo_N-/?hvrq=MTY5NjYzY3l6NnQ5dg==	Изучить: variation cycle / IP method — смена видов упражнений	Тренировки	Программа тренировок	study
1deed8ed-33a5-40b9-9127-bed9bd3903fd	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Волнообразная периодизация (DUP — Daily Undulating Periodization) или схема «тяжёлый / лёгкий / средний» (Heavy / Light / Medium — HLM). Что изучить: в чём разница между подходами, как раскидать дни недели по интенсивности, кому какой подходит.	Изучить: DUP / HLM — волнообразная периодизация и Heavy/Light/Medium	Тренировки	Программа тренировок	study
e0d5398d-9821-4770-9bf5-0f0c70c1819b	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Тренировки держать в рамках 40–60 минут. Огромные многочасовые сессии не нужны — сократить объём до главного. Отдельно изучить тему: почему короткие тренировки работают и как убрать лишнее из программы.	Тренировка 40–60 минут, без больших сессий; изучить тему	Тренировки	Программа тренировок	study
\.


--
-- Data for Name: tasks; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.tasks (uuid, user_uuid, title, description, created_at, deadline, parent_uuid, importance, status, done_at) FROM stdin;
0c556f13-9845-4a62-8e90-17a6918e2f79	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Улучшить Киру		2026-12-01 16:31:39.873362+00	\N	\N	normal	todo	\N
9602d6a1-d0cc-42f5-b359-ab96d31a2e92	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Улучшить поиск по задачам/заметкам	ИИ подбирает ключевые слова, БД ищет их и в названии, и в описании, а ИИ потом сама выбирает из того, что вышло	2026-12-01 16:31:43.415827+00	\N	0c556f13-9845-4a62-8e90-17a6918e2f79	normal	todo	\N
9f6e8ff6-3aea-4588-b501-bf4eb50415ae	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Подключить iOS Calendar	Подключить Киру к iOS Calendar, чтобы она видела задачи Димы там, учитывала их при планировании и могла добавлять события/задачи	2026-12-02 10:46:22.696239+00	\N	0c556f13-9845-4a62-8e90-17a6918e2f79	normal	todo	\N
96f3bf6d-ad5b-4db8-b079-e72f03740a03	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Посмотреть одежду, в частности зимнюю куртку Jeep		2026-12-06 17:53:33.740018+00	\N	\N	normal	todo	\N
6b2de75c-11b5-443b-8b8a-0d746feba793	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Убрать гиперлордоз	Долгосрочная задача, за раз не решается — как напоминание и сборник упражнений. Упражнения будут добавляться в описание по мере занятий.	2026-12-06 18:06:49.686768+00	\N	\N	normal	todo	\N
9e56e7d9-c23e-4ebd-a4ec-fe94345cf1c9	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Добавить счётчик калорий	Счётчик калорий для Киры: считает калории по фото еды и по записям Димы, ищет калорийность блюд в интернете.	2026-12-07 11:17:29.404596+00	\N	0c556f13-9845-4a62-8e90-17a6918e2f79	normal	todo	\N
92703c10-a4f7-4498-8bc1-e85f5aadb689	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Добавить сохранение документов и файлов	Возможность Киры сохранять документы и файлы по просьбе Димы.	2026-12-07 11:17:31.991777+00	\N	0c556f13-9845-4a62-8e90-17a6918e2f79	normal	todo	\N
665f08d2-c1c7-4d75-bd38-5866fac22a56	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Использовать другую модель для сложных размышлений	Использовать другую модель для сложных размышлений (более сильную модель при сложных задачах Киру).	2026-12-07 11:22:45.000396+00	\N	0c556f13-9845-4a62-8e90-17a6918e2f79	normal	todo	\N
164146ea-0654-4b5c-94e5-771cad9a8ab7	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Подумать над векторной базой данных	Продумать возможность сделать Кире векторную базу данных.	2026-12-07 11:22:46.646182+00	\N	0c556f13-9845-4a62-8e90-17a6918e2f79	normal	todo	\N
d89c9c73-1245-41c1-8d9a-5ab0895118fb	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Projekt 2 Presen	Презентация по проекту 2, срок — середина января	2026-12-07 12:57:41.998745+00	\N	\N	normal	todo	\N
502a523f-37eb-433f-a89a-846e0c32010b	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Приготовить поесть	Срок — сегодня, 7 декабря	2026-12-07 12:57:43.065634+00	\N	\N	normal	todo	\N
4d4549ef-efee-409a-91a9-06c83d718cfd	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Бакаларка		2026-12-07 12:57:37.897426+00	2026-12-14 08:00:00+00	\N	high	todo	\N
2e1fdf97-d115-4b4e-a395-241ca2bfb089	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	UIb Тест		2026-12-07 12:57:38.420177+00	2026-12-16 08:00:00+00	\N	high	todo	\N
3dc04180-9660-4f64-931d-d3c07c781734	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Сделать Кире работу с голосом	Добавить Кире работу с голосом (голосовые сообщения и/или голосовой ввод).	2026-12-07 12:59:54.308528+00	\N	0c556f13-9845-4a62-8e90-17a6918e2f79	normal	todo	\N
2296eeb9-6c12-4ce2-be0d-32d1a128aad7	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Выбрать зимнюю одежду		2026-12-07 13:02:27.438907+00	\N	\N	normal	todo	\N
a239a110-4a05-46a4-aea0-b613d64086de	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Сдать общие анализы	Сдать общие анализы: гормоны, витамины и т.д.	2026-12-07 13:07:51.176459+00	\N	\N	normal	todo	\N
0e155f60-1a70-4379-bc66-1578a9ee9435	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Сдать тест по SAP		2026-12-08 17:08:00.424759+00	2026-12-15 08:00:00+00	\N	high	todo	\N
cd939e15-6672-47de-94b4-2eaba3583623	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Autoškola Test		2026-12-07 12:57:40.155341+00	2026-12-16 16:00:00+00	\N	high	todo	\N
f282fefd-2683-42b7-9eb4-21b3fe8ce02e	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	UIb проект		2026-12-08 17:11:33.046262+00	2026-12-11 10:59:00+00	\N	high	todo	\N
f3eb50e2-79de-4f4b-a817-1d9e3ad42c61	15f145c8-4e5a-42a2-9e36-4dce0bc5a384	Почитать про AI	Почитать/посмотреть про AI: https://www.instagram.com/reel/Dfp-SA9haHb/?dmpr=ZjU4cjRkZDcxYmEz	2026-12-10 00:33:35.18677+00	\N	\N	normal	todo	\N
\.


--
-- Data for Name: users; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.users (uuid, telegram_user_id) FROM stdin;
15f145c8-4e5a-42a2-9e36-4dce0bc5a384	555220733
\.


--
-- Name: note_links note_links_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.note_links
    ADD CONSTRAINT note_links_pkey PRIMARY KEY (user_uuid, note_uuid, target_note_uuid, kind);


--
-- Name: notes notes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notes
    ADD CONSTRAINT notes_pkey PRIMARY KEY (uuid);


--
-- Name: tasks tasks_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT tasks_pkey PRIMARY KEY (uuid);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (uuid);


--
-- Name: idx_note_owner_uuid; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_note_owner_uuid ON public.notes USING btree (user_uuid, uuid);


--
-- Name: idx_task_owner_uuid; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_task_owner_uuid ON public.tasks USING btree (user_uuid, uuid);


--
-- Name: idx_tasks_done_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_tasks_done_at ON public.tasks USING btree (done_at);


--
-- Name: idx_tasks_parent_uuid; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_tasks_parent_uuid ON public.tasks USING btree (parent_uuid);


--
-- Name: idx_users_telegram_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_users_telegram_user_id ON public.users USING btree (telegram_user_id);


--
-- Name: note_links fk_note_links_target; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.note_links
    ADD CONSTRAINT fk_note_links_target FOREIGN KEY (user_uuid, target_note_uuid) REFERENCES public.notes(user_uuid, uuid) ON UPDATE RESTRICT ON DELETE CASCADE;


--
-- Name: notes fk_notes_user; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notes
    ADD CONSTRAINT fk_notes_user FOREIGN KEY (user_uuid) REFERENCES public.users(uuid) ON UPDATE RESTRICT ON DELETE RESTRICT;


--
-- Name: tasks fk_tasks_parent; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT fk_tasks_parent FOREIGN KEY (user_uuid, parent_uuid) REFERENCES public.tasks(user_uuid, uuid) ON UPDATE RESTRICT ON DELETE RESTRICT;


--
-- Name: tasks fk_tasks_user; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT fk_tasks_user FOREIGN KEY (user_uuid) REFERENCES public.users(uuid) ON UPDATE RESTRICT ON DELETE RESTRICT;


--
-- PostgreSQL database dump complete
--

\unrestrict WqtEGwN2TgcwCFOu2cwfMgWd76Waglh4XprPC1ATDbTknEpkuE3pFKZEEMG1d2f

