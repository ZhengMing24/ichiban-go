--
-- PostgreSQL database dump
--

\restrict CoBh6H6CgthOU3GLLC7LWMT5skuqJUYlNpid9frny6pDjYO5oUgCebbpRrfmOYD

-- Dumped from database version 17.11
-- Dumped by pg_dump version 17.11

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
-- Name: daily_task_progresses; Type: TABLE; Schema: public; Owner: ichiban
--

CREATE TABLE public.daily_task_progresses (
    id text NOT NULL,
    user_id text NOT NULL,
    date text NOT NULL,
    checked_in boolean DEFAULT false NOT NULL,
    claimed_spend_tier bigint DEFAULT 0 NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);


ALTER TABLE public.daily_task_progresses OWNER TO ichiban;

--
-- Name: draw_records; Type: TABLE; Schema: public; Owner: ichiban
--

CREATE TABLE public.draw_records (
    id text NOT NULL,
    user_id text NOT NULL,
    product_id text NOT NULL,
    prize_id text NOT NULL,
    cost bigint NOT NULL,
    slot_number bigint,
    shipment_id text,
    created_at timestamp with time zone
);


ALTER TABLE public.draw_records OWNER TO ichiban;

--
-- Name: point_adjustments; Type: TABLE; Schema: public; Owner: ichiban
--

CREATE TABLE public.point_adjustments (
    id text NOT NULL,
    user_id text NOT NULL,
    admin_id text NOT NULL,
    delta bigint NOT NULL,
    balance_after bigint NOT NULL,
    reason text NOT NULL,
    created_at timestamp with time zone
);


ALTER TABLE public.point_adjustments OWNER TO ichiban;

--
-- Name: prizes; Type: TABLE; Schema: public; Owner: ichiban
--

CREATE TABLE public.prizes (
    id text NOT NULL,
    product_id text NOT NULL,
    tier text NOT NULL,
    name text NOT NULL,
    stock bigint DEFAULT 0 NOT NULL,
    total_stock bigint DEFAULT 0 NOT NULL,
    weight bigint DEFAULT 1 NOT NULL,
    sort_order bigint DEFAULT 0 NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    image_url text DEFAULT ''::text NOT NULL
);


ALTER TABLE public.prizes OWNER TO ichiban;

--
-- Name: products; Type: TABLE; Schema: public; Owner: ichiban
--

CREATE TABLE public.products (
    id text NOT NULL,
    price bigint NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    title text DEFAULT ''::text NOT NULL,
    category text DEFAULT ''::text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    original_price bigint,
    status text DEFAULT '現貨'::text NOT NULL,
    cover_gradient text DEFAULT ''::text NOT NULL,
    icon text DEFAULT ''::text NOT NULL,
    image_url text DEFAULT ''::text NOT NULL,
    is_hot boolean DEFAULT false NOT NULL,
    is_new boolean DEFAULT false NOT NULL,
    sale_start text DEFAULT ''::text NOT NULL,
    sale_end text DEFAULT ''::text NOT NULL,
    is_published boolean DEFAULT false NOT NULL,
    sort_order bigint DEFAULT 0 NOT NULL
);


ALTER TABLE public.products OWNER TO ichiban;

--
-- Name: shipments; Type: TABLE; Schema: public; Owner: ichiban
--

CREATE TABLE public.shipments (
    id text NOT NULL,
    user_id text NOT NULL,
    recipient_name text NOT NULL,
    phone text NOT NULL,
    address text NOT NULL,
    note text,
    created_at timestamp with time zone,
    status text DEFAULT 'pending'::text NOT NULL,
    carrier text DEFAULT ''::text NOT NULL,
    tracking_number text DEFAULT ''::text NOT NULL,
    shipped_at timestamp with time zone,
    delivered_at timestamp with time zone,
    updated_at timestamp with time zone
);


ALTER TABLE public.shipments OWNER TO ichiban;

--
-- Name: shop_items; Type: TABLE; Schema: public; Owner: ichiban
--

CREATE TABLE public.shop_items (
    id text NOT NULL,
    name text NOT NULL,
    description text NOT NULL,
    category text DEFAULT ''::text NOT NULL,
    cost bigint NOT NULL,
    stock bigint DEFAULT 0 NOT NULL,
    sort_order bigint DEFAULT 0 NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);


ALTER TABLE public.shop_items OWNER TO ichiban;

--
-- Name: shop_redemptions; Type: TABLE; Schema: public; Owner: ichiban
--

CREATE TABLE public.shop_redemptions (
    id text NOT NULL,
    user_id text NOT NULL,
    shop_item_id text NOT NULL,
    cost bigint NOT NULL,
    shipment_id text,
    created_at timestamp with time zone
);


ALTER TABLE public.shop_redemptions OWNER TO ichiban;

--
-- Name: topup_orders; Type: TABLE; Schema: public; Owner: ichiban
--

CREATE TABLE public.topup_orders (
    id text NOT NULL,
    merchant_trade_no text NOT NULL,
    user_id text NOT NULL,
    amount bigint NOT NULL,
    points bigint NOT NULL,
    payment_method text NOT NULL,
    status text NOT NULL,
    ecpay_trade_no text,
    paid_at timestamp with time zone,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);


ALTER TABLE public.topup_orders OWNER TO ichiban;

--
-- Name: users; Type: TABLE; Schema: public; Owner: ichiban
--

CREATE TABLE public.users (
    id text NOT NULL,
    email text NOT NULL,
    password_hash text NOT NULL,
    nickname text NOT NULL,
    phone text NOT NULL,
    real_name text NOT NULL,
    address text NOT NULL,
    points bigint DEFAULT 0 NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    is_admin boolean DEFAULT false NOT NULL
);


ALTER TABLE public.users OWNER TO ichiban;

--
-- Data for Name: daily_task_progresses; Type: TABLE DATA; Schema: public; Owner: ichiban
--

COPY public.daily_task_progresses (id, user_id, date, checked_in, claimed_spend_tier, created_at, updated_at) FROM stdin;
9a6e5804-704b-442f-8faf-78314c4929cc	9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	2026-09-30	t	1	2026-09-30 04:59:59.135171+00	2026-09-30 05:00:02.735577+00
b8125b73-eb2c-4848-9231-ec9a82c750d6	9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	2026-10-01	t	0	2026-10-01 04:24:46.693259+00	2026-10-01 04:24:48.469784+00
b3ee49c2-29ee-4c8b-9d3f-f0fbc7c6a0b9	9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	2026-10-13	t	1	2026-10-13 07:56:34.901953+00	2026-10-13 07:57:41.265234+00
8e7200fd-80d2-4d5b-8e77-e6dd6c618057	9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	2026-10-16	t	0	2026-10-16 06:43:10.044423+00	2026-10-16 09:53:37.363305+00
2d4b5f93-8e81-4981-8c36-78c6f6f7708f	9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	2026-10-19	f	0	2026-10-19 04:06:33.959881+00	2026-10-19 04:06:33.959881+00
c31df901-937d-4950-8b22-e0a3b760d93c	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	2026-10-19	f	0	2026-10-19 09:11:40.470592+00	2026-10-19 09:11:40.470592+00
8d5385dd-b624-4c21-ad12-f4672f9ca167	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	2026-11-02	t	0	2026-11-02 04:47:08.954365+00	2026-11-02 04:47:09.882373+00
fac86193-8a21-489c-ad86-267c603611a1	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	2026-12-18	t	5	2026-12-18 05:19:46.396123+00	2026-12-18 05:20:39.561968+00
e27efeca-216a-48ae-b3bf-4808ff6f4c8f	3669ae19-2aaa-4df5-8d39-5723920b3011	2026-12-23	f	0	2026-12-23 06:27:40.429291+00	2026-12-23 06:27:40.429291+00
\.


--
-- Data for Name: draw_records; Type: TABLE DATA; Schema: public; Owner: ichiban
--

COPY public.draw_records (id, user_id, product_id, prize_id, cost, slot_number, shipment_id, created_at) FROM stdin;
b4b0b542-cd29-41b6-8ded-c044094384ff	9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	spyxfamily-mission	0eac0239-c7f3-460a-a05e-045d53c06bde	320	\N	\N	2026-10-13 07:56:55.212626+00
8d66eb39-edb8-454b-bb9a-2107352b0f22	9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	spyxfamily-mission	23a7ac90-dbe0-4148-b2b1-54d28d7d4565	320	\N	\N	2026-10-13 07:57:02.939341+00
7842fcbd-fa66-4806-b854-05a80a9c9b14	9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	spyxfamily-mission	0eac0239-c7f3-460a-a05e-045d53c06bde	320	\N	\N	2026-10-13 07:57:02.939341+00
a2c64288-665a-4335-b896-aee5fc4e49c7	9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	spyxfamily-mission	cf2e5bb7-2abb-4659-b59a-5d393d42e306	320	\N	d4f04b4a-3af5-426d-8bda-7292a2ab8060	2026-10-13 07:57:02.939341+00
fbe0c2ef-04f2-4d63-b1ca-2ecf1cdee187	9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	spyxfamily-mission	23a7ac90-dbe0-4148-b2b1-54d28d7d4565	320	\N	d4f04b4a-3af5-426d-8bda-7292a2ab8060	2026-10-13 07:57:19.152429+00
08e0e6dd-7507-4725-942e-d18d132deeaf	9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	spyxfamily-mission	7059b3b9-a935-45f5-a9c9-47337a985038	320	\N	ba549dda-06f3-466d-a551-b9887881311d	2026-10-13 07:57:02.939341+00
247ce5b1-8ffc-4317-b33b-d52315d864b1	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	demonslayer-hashira	c95ba3bf-069e-411a-8ba3-f4b13f64e7e5	380	\N	\N	2026-12-18 06:10:51.118965+00
e6e0a3d7-bfb7-452f-810f-dc7a26ee0f6f	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	demonslayer-hashira	ed6c74ba-2bab-4a2b-ac78-9b9ee0521b96	380	\N	\N	2026-12-18 06:10:51.118965+00
ae6f30ca-81df-42e9-93f2-8270746ebdeb	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	demonslayer-hashira	ed6c74ba-2bab-4a2b-ac78-9b9ee0521b96	380	\N	\N	2026-12-18 06:10:51.118965+00
032883ba-5175-475b-a2c9-5bda35f88023	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	spyxfamily-mission	7059b3b9-a935-45f5-a9c9-47337a985038	320	\N	\N	2026-12-21 07:33:19.005795+00
32f446e1-337a-4788-825f-d3df45ef73a3	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	spyxfamily-mission	cf2e5bb7-2abb-4659-b59a-5d393d42e306	320	\N	\N	2026-12-21 07:33:19.005795+00
c4ee24bf-cd3d-46aa-9f32-a9e950f239b7	9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	haikyu-karasuno	f0da1364-5900-4b5f-a11b-7969bab1f930	400	\N	\N	2026-12-23 06:26:27.160148+00
938a4178-31df-47e7-b923-ed9cbab0f1b0	9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	haikyu-karasuno	f0da1364-5900-4b5f-a11b-7969bab1f930	400	\N	\N	2026-12-23 06:26:56.54077+00
2bba9742-da84-4416-83bf-3062598ab0de	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	spyxfamily-mission	7059b3b9-a935-45f5-a9c9-47337a985038	320	\N	\N	2026-12-21 07:33:22.316718+00
\.


--
-- Data for Name: point_adjustments; Type: TABLE DATA; Schema: public; Owner: ichiban
--

COPY public.point_adjustments (id, user_id, admin_id, delta, balance_after, reason, created_at) FROM stdin;
09bd2229-990c-4501-af12-eb183a615263	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	1000	299180	補償	2026-10-19 05:23:46.581448+00
c04b2040-0579-4f6a-8fce-3c58d472995e	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	300000	318389	被盜光	2026-12-18 05:22:47.062023+00
0f4db4b8-5de3-47d4-b0d0-2587ee74aabf	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	280680	607349	退回 12/18 抽獎點數（抽獎紀錄已移除）	2026-12-18 05:56:10.974485+00
f95d2ebe-98d2-4fcb-99ea-c0d74b18f444	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	-300000	307349	拿來	2026-12-18 06:01:49.117485+00
003be9a7-e1c5-4c7d-94a4-b568fa4a12ba	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	600	307949	退回 12/18 商城兌換點數（行動電源，兌換已取消）	2026-12-18 06:03:03.61778+00
\.


--
-- Data for Name: prizes; Type: TABLE DATA; Schema: public; Owner: ichiban
--

COPY public.prizes (id, product_id, tier, name, stock, total_stock, weight, sort_order, created_at, updated_at, image_url) FROM stdin;
6592f634-2773-47cb-a2b8-6c075e09973e	jujutsukaisen-shibuya	D賞	釘崎野薔薇 徽章組	25	25	10	3	2026-09-30 04:39:56.104057+00	2026-12-18 05:58:27.999599+00	/uploads/jujutsukaisen-shibuya/jujutsukaisen-shibuya-d-dab58d96.jpg
8de36557-2c60-4b4e-82d2-615a7d0e96d9	hunterxhunter-greed-island	A賞	奇犽 1/7 手辦	2	2	1	0	2026-09-30 04:39:56.098404+00	2026-12-18 05:56:10.974485+00	/uploads/hunterxhunter-greed-island/hunterxhunter-greed-island-a-70aca25d.jpg
8e48bfdd-7445-49c3-a8b9-8180b53148b1	deep-sea-tank	E賞	浮魚擺件	21	21	14	4	2026-09-30 04:39:56.100001+00	2026-12-18 05:56:10.974485+00	/uploads/deep-sea-tank/deep-sea-tank-e.jpg
85dd4656-57d4-42ff-8986-634551a7475a	spyxfamily-mission	A賞	安妮亞·佛傑 (外出服) 公仔	2	2	1	0	2026-09-30 04:39:56.105565+00	2026-12-18 05:58:27.999599+00	/uploads/spyxfamily-mission/spyxfamily-mission-a-bbd0c16b.jpg
23a7ac90-dbe0-4148-b2b1-54d28d7d4565	spyxfamily-mission	B賞	洛伊德＆約兒 雙人公仔	4	4	2	1	2026-09-30 04:39:56.105565+00	2026-12-18 05:58:27.999599+00	/uploads/spyxfamily-mission/spyxfamily-mission-b.jpg
bb4b0e06-1b4a-424b-9318-912d5a2e86b6	hunterxhunter-greed-island	最後賞	貪婪之島篇 隨機一名成員公仔	1	1	1	5	2026-09-30 04:39:56.098404+00	2026-12-18 05:56:10.974485+00	/uploads/hunterxhunter-greed-island/hunterxhunter-greed-island-last-b1f74561.jpg
81661566-fbda-4cc5-b31c-a9314d8c3a51	cozy-room-living	D賞	仿真多肉小盆栽	14	14	10	3	2026-09-30 04:39:56.102007+00	2026-12-18 05:58:27.999599+00	/uploads/cozy-room-living/cozy-room-living-d.jpg
32cf0314-2863-481e-a3e0-207c710f0801	hunterxhunter-greed-island	B賞	小傑 躍動模型	5	5	2	1	2026-09-30 04:39:56.098404+00	2026-12-18 05:56:10.974485+00	/uploads/hunterxhunter-greed-island/hunterxhunter-greed-island-b-b765c4b7.jpg
b41cb624-9d51-4780-adb8-345f52a3b62d	hunterxhunter-greed-island	C賞	庫拉皮卡 亞克力立牌	15	15	6	2	2026-09-30 04:39:56.098404+00	2026-12-18 05:56:10.974485+00	/uploads/hunterxhunter-greed-island/hunterxhunter-greed-island-c-35099080.jpg
b2ac95f4-cebd-42ee-bafc-6a984ad03891	frieren-journey-1	最後賞	葬送的芙莉蓮 半身公仔(隨機一款)	1	1	1	5	2026-09-30 04:39:56.09736+00	2026-12-18 05:56:10.974485+00	/uploads/frieren-journey-1/frieren-journey-1-last.jpg
c187332c-6589-4abe-9cac-6a8cf35d046d	frieren-journey-1	B賞	欣梅爾 紀念雕像	5	5	2	1	2026-09-30 04:39:56.09736+00	2026-12-18 05:56:10.974485+00	/uploads/frieren-journey-1/frieren-journey-1-b-d15ab6da.jpg
ede1297a-bbf6-4f9c-9c4e-71c5eeeb5b68	scratch-lucky-star	最後賞	星空玻璃瓶擺件	1	1	1	5	2026-09-30 04:39:56.10134+00	2026-12-18 05:56:10.974485+00	/uploads/scratch-lucky-star/scratch-lucky-star-last-4a47283e.jpg
afca9b69-38c5-4634-aa42-19416b66dcdd	frieren-journey-1	E賞	芙莉蓮全員公仔吊飾(隨機一款)	34	34	14	4	2026-09-30 04:39:56.09736+00	2026-12-18 05:58:27.999599+00	/uploads/frieren-journey-1/frieren-journey-1-e.jpg
4de17f65-5b45-4ec9-9e70-60e1c547e37f	frieren-journey-1	C賞	海塔 亞克力立牌	15	15	6	2	2026-09-30 04:39:56.09736+00	2026-12-18 05:58:27.999599+00	/uploads/frieren-journey-1/frieren-journey-1-c.jpg
c95ba3bf-069e-411a-8ba3-f4b13f64e7e5	demonslayer-hashira	E賞	九柱 日輪刀造型吊飾(隨機一款)	32	32	14	4	2026-09-30 04:39:56.104647+00	2026-12-23 06:34:51.262269+00	/uploads/demonslayer-hashira/demonslayer-hashira-e-aa68ce51.jpg
e4dc944e-8c96-46f4-be79-bdc07aa9fbc2	frieren-journey-1	A賞	芙莉蓮 1/7 手辦	2	2	1	0	2026-09-30 04:39:56.09736+00	2026-12-18 05:58:27.999599+00	/uploads/frieren-journey-1/frieren-journey-1-a-0d496f5d.jpg
628f6f91-c5a7-4d2b-af0b-da24ef3c0c45	onepunchman-hero	D賞	一拳超人 Ｑ版埼玉吊飾	24	24	10	3	2026-10-20 04:48:14.248642+00	2026-12-18 05:58:27.999599+00	/uploads/onepunchman-hero/onepunchman-hero-d-0906731b.jpg
eac7ff4d-0481-40ed-8e27-a6aba909c9e9	scratch-lucky-star	A賞	星空投影燈	6	6	1	0	2026-09-30 04:39:56.10134+00	2026-12-18 05:56:10.974485+00	/uploads/scratch-lucky-star/scratch-lucky-star-a.jpg
a23e3ae2-9825-41cf-ac89-2169bf5e9d9e	iphone-16-pro-max	D賞	MagSafe 行動電源	9	9	10	3	2026-09-30 04:39:56.100622+00	2026-12-18 05:56:10.974485+00	/uploads/iphone-16-pro-max/iphone-16-pro-max-d.jpg
a5a2b889-b30d-48b3-b79a-9052f583499c	onepiece-wano-1	E賞	喬巴 絨毛玩偶	30	30	14	4	2026-09-30 04:39:56.09922+00	2026-12-18 05:56:10.974485+00	/uploads/onepiece-wano-1/onepiece-wano-1-e-c284a763.jpg
58fc8849-30c1-498a-bf83-b0512bdfd572	hunterxhunter-greed-island	D賞	雷歐力 鑰匙圈	25	25	10	3	2026-09-30 04:39:56.098404+00	2026-12-18 05:56:10.974485+00	/uploads/hunterxhunter-greed-island/hunterxhunter-greed-island-d.jpg
3bec3458-8672-474c-8c11-e0b7acb2b571	onepunchman-hero	E賞	埼玉 認真系列 毛巾	34	34	14	4	2026-10-20 04:48:14.248642+00	2026-12-18 05:56:10.974485+00	/uploads/onepunchman-hero/onepunchman-hero-e.jpg
0eac0239-c7f3-460a-a05e-045d53c06bde	spyxfamily-mission	D賞	角色小方巾(隨機一款)	18	18	10	3	2026-09-30 04:39:56.105565+00	2026-12-18 05:58:27.999599+00	/uploads/spyxfamily-mission/spyxfamily-mission-d.jpg
c3c49b1d-34ad-431a-b05a-633e58951054	frieren-journey-1	D賞	修塔爾克 徽章組	24	24	10	3	2026-09-30 04:39:56.09736+00	2026-12-18 05:58:27.999599+00	/uploads/frieren-journey-1/frieren-journey-1-d.jpg
7059b3b9-a935-45f5-a9c9-47337a985038	spyxfamily-mission	C賞	邦德 絨毛玩偶	11	11	6	2	2026-09-30 04:39:56.105565+00	2026-12-23 06:34:51.262269+00	/uploads/spyxfamily-mission/spyxfamily-mission-c-ca00812c.jpg
e41ae8d6-912d-4c60-ae1e-37bb2eef7b35	cozy-room-living	最後賞	金屬幾何造型水果籃擺飾	1	1	1	5	2026-09-30 04:39:56.102007+00	2026-12-18 05:56:10.974485+00	/uploads/cozy-room-living/cozy-room-living-last.jpg
8b3e14d4-b428-497d-bc5c-4be4ad05afaf	demonslayer-hashira	C賞	甘露寺蜜璃 亞克力立牌	14	14	6	2	2026-09-30 04:39:56.104647+00	2026-12-18 05:56:10.974485+00	/uploads/demonslayer-hashira/demonslayer-hashira-c-a1ebc8d0.jpg
b77ffd51-37f2-4907-addb-3e56ec361dc1	jujutsukaisen-shibuya	E賞	人物吊飾鑰匙圈(隨機一款)	34	34	14	4	2026-09-30 04:39:56.104057+00	2026-12-18 05:58:27.999599+00	/uploads/jujutsukaisen-shibuya/jujutsukaisen-shibuya-e-c0914327.jpg
818f07d9-f7d1-4d03-80fb-6e15822d180a	onepunchman-hero	B賞	傑諾斯 戰鬥模型	5	5	2	1	2026-10-20 04:48:14.248642+00	2026-12-18 05:56:10.974485+00	/uploads/onepunchman-hero/onepunchman-hero-b-d4a00b01.jpg
693060eb-e997-4c8a-bc44-1a0ce2cae61e	haikyu-karasuno	B賞	影山飛雄 托球公仔	4	4	2	1	2026-09-30 04:39:56.103394+00	2026-12-18 05:56:10.974485+00	/uploads/haikyu-karasuno/haikyu-karasuno-b-dabfa7db.jpg
07556bd6-b7c6-4eb5-bb49-1fef1f3472ba	scratch-lucky-star	D賞	夜光星星鑰匙圈	61	61	10	3	2026-09-30 04:39:56.10134+00	2026-12-18 05:56:10.974485+00	/uploads/scratch-lucky-star/scratch-lucky-star-d-002a396a.jpg
78be548f-42cb-462f-86e9-c6fd2502d90f	onepiece-wano-1	B賞	索隆 三刀流 模型	4	4	2	1	2026-09-30 04:39:56.09922+00	2026-12-18 05:56:10.974485+00	/uploads/onepiece-wano-1/onepiece-wano-1-b-cb0e3a2e.jpg
5a47d942-e51f-4602-979f-1d7c8822f1c5	deep-sea-tank	B賞	花枝靈樹	3	3	2	1	2026-09-30 04:39:56.100001+00	2026-12-18 05:56:10.974485+00	/uploads/deep-sea-tank/deep-sea-tank-b.jpg
13ae0749-5602-417d-9d79-1aa5dadb529c	demonslayer-hashira	最後賞	主公宅邸	1	1	1	5	2026-09-30 04:39:56.104647+00	2026-12-18 05:56:10.974485+00	/uploads/demonslayer-hashira/demonslayer-hashira-last.jpg
1802d61d-caa5-4eba-aa0d-96dd1b59908c	jujutsukaisen-shibuya	最後賞	五條悟 獄門疆封印 場景模型	1	1	1	5	2026-09-30 04:39:56.104057+00	2026-12-18 05:56:10.974485+00	/uploads/jujutsukaisen-shibuya/jujutsukaisen-shibuya-last-f356d449.jpg
2b824851-fc66-4023-95ef-0ea0c979bce1	onepunchman-hero	最後賞	一拳超人 全員小型公仔	1	1	1	5	2026-10-20 04:48:14.248642+00	2026-12-18 05:56:10.974485+00	/uploads/onepunchman-hero/onepunchman-hero-last-b9a3728c.jpg
6bf30309-062e-49b6-8768-7a960f2d5a33	demonslayer-hashira	A賞	竈門炭治郎 柱稽古 手辦	2	2	1	0	2026-09-30 04:39:56.104647+00	2026-12-18 05:56:10.974485+00	/uploads/demonslayer-hashira/demonslayer-hashira-a-2473db68.jpg
65672160-c547-459c-808a-efde5c35b4fa	jujutsukaisen-shibuya	A賞	五條悟 1/7 手辦	2	2	1	0	2026-09-30 04:39:56.104057+00	2026-12-18 05:56:10.974485+00	/uploads/jujutsukaisen-shibuya/jujutsukaisen-shibuya-a-dcbddc53.jpg
3e579811-cfd9-411a-8681-8169c78dccc6	cozy-room-living	B賞	無火香氛擴香瓶組	3	3	2	1	2026-09-30 04:39:56.102007+00	2026-12-18 05:56:10.974485+00	/uploads/cozy-room-living/cozy-room-living-b.jpg
2336e32a-0682-4430-9e3e-88fc9ecaebb4	spyxfamily-mission	最後賞	佛傑一家 伊甸學園入學典禮 場景模型	1	1	1	5	2026-09-30 04:39:56.105565+00	2026-12-18 05:56:10.974485+00	/uploads/spyxfamily-mission/spyxfamily-mission-last.jpg
416bffd3-d868-4c2e-b855-429832cc3ae0	scratch-lucky-star	C賞	月球燈 8cm 小夜燈	36	36	6	2	2026-09-30 04:39:56.10134+00	2026-12-18 05:56:10.974485+00	/uploads/scratch-lucky-star/scratch-lucky-star-c.jpg
67fe52b1-d492-4664-b5cd-0077fa6d7d29	jujutsukaisen-shibuya	C賞	伏黑惠 式神立牌	15	15	6	2	2026-09-30 04:39:56.104057+00	2026-12-18 05:56:10.974485+00	/uploads/jujutsukaisen-shibuya/jujutsukaisen-shibuya-c-f5060472.jpg
90baa737-d374-4f2c-942f-cb149cc32f4b	cozy-room-living	E賞	木質相框 4×6 吋	19	19	14	4	2026-09-30 04:39:56.102007+00	2026-12-18 05:56:10.974485+00	/uploads/cozy-room-living/cozy-room-living-e.jpg
edd80235-ce3c-4562-8c3e-394b5886f1b1	iphone-16-pro-max	A賞	iPhone 16 Pro Max 1TB 鈦金屬	1	1	1	0	2026-09-30 04:39:56.100622+00	2026-12-18 05:56:10.974485+00	/uploads/iphone-16-pro-max/iphone-16-pro-max-a-0eeeaa55.jpg
4b83bbf4-f3c7-49b2-b9d6-cc83703a1b74	haikyu-karasuno	E賞	烏野排球部 運動毛巾	25	25	14	4	2026-09-30 04:39:56.103394+00	2026-12-18 05:56:10.974485+00	/uploads/haikyu-karasuno/haikyu-karasuno-e-813e0687.jpg
bb0cc266-73d9-4858-97a5-82516f12da1c	onepiece-wano-1	D賞	香吉士 徽章組	21	21	10	3	2026-09-30 04:39:56.09922+00	2026-12-18 05:56:10.974485+00	/uploads/onepiece-wano-1/onepiece-wano-1-d-436e5a53.jpg
325cbdab-6f51-4896-856b-70769ba554a0	demonslayer-hashira	B賞	冨岡義勇 模型	4	4	2	1	2026-09-30 04:39:56.104647+00	2026-12-18 05:56:10.974485+00	/uploads/demonslayer-hashira/demonslayer-hashira-b-13f11585.jpg
bdd5dd7c-ee35-4c78-a97c-bc3dd5e92ad8	onepiece-wano-1	A賞	魯夫 五檔 手辦	2	2	1	0	2026-09-30 04:39:56.09922+00	2026-12-18 05:56:10.974485+00	/uploads/onepiece-wano-1/onepiece-wano-1-a-fbf566bc.jpg
6d84c4f0-1d24-44d4-8575-d9dd72f5be10	cozy-room-living	A賞	北歐風落地燈	1	1	1	0	2026-09-30 04:39:56.102007+00	2026-12-18 05:56:10.974485+00	/uploads/cozy-room-living/cozy-room-living-a.jpg
63aa8164-3bbd-4227-9810-c040293269f7	onepunchman-hero	A賞	埼玉 1/7 手辦	2	2	1	0	2026-10-20 04:48:14.248642+00	2026-12-18 05:56:10.974485+00	/uploads/onepunchman-hero/onepunchman-hero-a-b3202114.jpg
5aab719a-96ad-4be8-adba-f7b5cec0ec9b	onepiece-wano-1	C賞	娜美 亞克力立牌	13	13	6	2	2026-09-30 04:39:56.09922+00	2026-12-18 05:56:10.974485+00	/uploads/onepiece-wano-1/onepiece-wano-1-c-a53a4ec8.jpg
64beeb4e-6f33-4a79-b4dd-806eba41f405	haikyu-karasuno	C賞	烏野高校 全員亞克力立牌	11	11	6	2	2026-09-30 04:39:56.103394+00	2026-12-18 05:56:10.974485+00	/uploads/haikyu-karasuno/haikyu-karasuno-c-c946702d.jpg
1822a773-07b7-4686-b415-643ccfbf20b4	jujutsukaisen-shibuya	B賞	虎杖悠仁 躍動模型	5	5	2	1	2026-09-30 04:39:56.104057+00	2026-12-18 05:56:10.974485+00	/uploads/jujutsukaisen-shibuya/jujutsukaisen-shibuya-b-2cff2166.jpg
848bf48d-d886-4c14-9e35-4a7b25961d92	onepunchman-hero	C賞	戰慄的龍捲 亞克力立牌	15	15	6	2	2026-10-20 04:48:14.248642+00	2026-12-18 05:56:10.974485+00	/uploads/onepunchman-hero/onepunchman-hero-c-f7914952.jpg
c646195e-5bef-44d5-9058-6fe4c4f6da73	haikyu-karasuno	最後賞	日向＆影山 怪人快攻 場景模型	1	1	1	5	2026-09-30 04:39:56.103394+00	2026-12-18 05:56:10.974485+00	/uploads/haikyu-karasuno/haikyu-karasuno-last-13b586ba.jpg
9ca21f68-f089-413c-a64a-0565a0d218c0	deep-sea-tank	C賞	覆藍海草	9	9	6	2	2026-09-30 04:39:56.100001+00	2026-12-18 05:56:10.974485+00	/uploads/deep-sea-tank/deep-sea-tank-c.jpg
7b916779-2804-40e8-bca9-f1f329739621	hunterxhunter-greed-island	E賞	獵人執照卡片	34	34	14	4	2026-09-30 04:39:56.098404+00	2026-12-18 05:56:10.974485+00	/uploads/hunterxhunter-greed-island/hunterxhunter-greed-island-e.jpg
ab8a33fc-6d57-4051-90de-3753c1a35dbd	iphone-16-pro-max	E賞	手機吊繩	13	13	14	4	2026-09-30 04:39:56.100622+00	2026-12-18 05:56:10.974485+00	/uploads/iphone-16-pro-max/iphone-16-pro-max-e-4373ce88.jpg
a10da37f-d340-41aa-bfce-96aefaafbb71	iphone-16-pro-max	最後賞	犀牛盾 透明軍規手機保護殼(型號任選)	1	1	1	5	2026-09-30 04:39:56.100622+00	2026-12-18 05:56:10.974485+00	/uploads/iphone-16-pro-max/iphone-16-pro-max-last-f87b5161.jpg
be828ca0-fb9f-40a3-b48c-7b625a8deff9	haikyu-karasuno	A賞	日向翔陽 扣球公仔	2	2	1	0	2026-09-30 04:39:56.103394+00	2026-12-18 05:56:10.974485+00	/uploads/haikyu-karasuno/haikyu-karasuno-a.jpg
dabd433b-4d81-4d7c-8fa1-55cd160cf005	scratch-lucky-star	B賞	星座水晶手鍊	12	12	2	1	2026-09-30 04:39:56.10134+00	2026-12-18 05:56:10.974485+00	/uploads/scratch-lucky-star/scratch-lucky-star-b.jpg
2c9671e4-cabe-4ac9-8219-1b88cbf3327d	deep-sea-tank	D賞	綠珠海草	15	15	10	3	2026-09-30 04:39:56.100001+00	2026-12-18 05:56:10.974485+00	/uploads/deep-sea-tank/deep-sea-tank-d.jpg
f371b89f-398a-40f0-bc47-796ef0b84b3a	iphone-16-pro-max	B賞	iPhone 15 128GB	2	2	2	1	2026-09-30 04:39:56.100622+00	2026-12-18 05:56:10.974485+00	/uploads/iphone-16-pro-max/iphone-16-pro-max-b-4010c222.jpg
5c9645b1-51dc-4eaf-82e7-9d9ca9a1a0be	iphone-16-pro-max	C賞	AirPods Pro 2	5	5	6	2	2026-09-30 04:39:56.100622+00	2026-12-18 05:56:10.974485+00	/uploads/iphone-16-pro-max/iphone-16-pro-max-c.jpg
5bab9c81-4094-44bf-83cd-e0802f24dcf4	cozy-room-living	C賞	陶瓷花瓶	8	8	6	2	2026-09-30 04:39:56.102007+00	2026-12-18 05:56:10.974485+00	/uploads/cozy-room-living/cozy-room-living-c-7d2fc368.jpg
7bc071d1-fc6e-4309-b044-3b796079b83e	scratch-lucky-star	E賞	星空圖案杯墊	85	85	14	4	2026-09-30 04:39:56.10134+00	2026-12-18 05:56:10.974485+00	/uploads/scratch-lucky-star/scratch-lucky-star-e-9f1173d8.jpg
a4f4c188-c6bb-48ca-b28f-4be376bd1e31	deep-sea-tank	A賞	海底建築造型擺件	2	2	1	0	2026-09-30 04:39:56.100001+00	2026-12-18 05:56:10.974485+00	/uploads/deep-sea-tank/deep-sea-tank-a.jpg
ed6c74ba-2bab-4a2b-ac78-9b9ee0521b96	demonslayer-hashira	D賞	角色小方巾(隨機一款)	23	23	10	3	2026-09-30 04:39:56.104647+00	2026-12-23 06:34:51.262269+00	/uploads/demonslayer-hashira/demonslayer-hashira-d-d9611efc.jpg
f0da1364-5900-4b5f-a11b-7969bab1f930	haikyu-karasuno	D賞	月島螢 徽章組	18	18	10	3	2026-09-30 04:39:56.103394+00	2026-12-23 06:34:51.262269+00	/uploads/haikyu-karasuno/haikyu-karasuno-d-8bcfa1ff.jpg
7b4c423f-d8bf-409d-89f4-db8e883bc2a5	deep-sea-tank	最後賞	海底火山擺件	1	1	1	5	2026-09-30 04:39:56.100001+00	2026-12-18 05:56:10.974485+00	/uploads/deep-sea-tank/deep-sea-tank-last.jpg
89ea9df6-bf79-4e04-9fb5-3a690a715dc1	onepiece-wano-1	最後賞	和之國篇 立體小型公仔(隨機一款)	1	1	1	5	2026-09-30 04:39:56.09922+00	2026-12-18 05:56:10.974485+00	/uploads/onepiece-wano-1/onepiece-wano-1-last-8cf0a05b.jpg
cf2e5bb7-2abb-4659-b59a-5d393d42e306	spyxfamily-mission	E賞	人物吊飾鑰匙圈(隨機一款)	25	25	14	4	2026-09-30 04:39:56.105565+00	2026-12-23 06:34:51.262269+00	/uploads/spyxfamily-mission/spyxfamily-mission-e-c194f6d8.jpg
\.


--
-- Data for Name: products; Type: TABLE DATA; Schema: public; Owner: ichiban
--

COPY public.products (id, price, created_at, updated_at, title, category, description, original_price, status, cover_gradient, icon, image_url, is_hot, is_new, sale_start, sale_end, is_published, sort_order) FROM stdin;
cozy-room-living	220	2026-09-30 04:39:56.101706+00	2026-10-19 06:05:01.68427+00	生活雜貨賞《質感小窩》	生活	居家擺件系列一番賞，收錄北歐風落地燈、香氛擴香瓶、陶瓷花瓶與仿真多肉盆栽。	\N	預購	from-rose-300 via-orange-200 to-amber-200	sofa	/uploads/cozy-room-living/cozy-room-living-cover.jpg	f	t	2026-09-25	2026-11-30	t	6
jujutsukaisen-shibuya	400	2026-09-30 04:39:56.103729+00	2026-10-20 05:24:02.843305+00	日版 一番賞《咒術迴戰》澀谷事變篇	一番賞	《咒術迴戰》澀谷事變篇一番賞，A賞為五條悟 1/7 手辦，預購享優先出貨。	\N	預購	from-purple-700 via-indigo-600 to-slate-800	vortex	/uploads/jujutsukaisen-shibuya/jujutsukaisen-shibuya-cover-cb0cbb95.jpg	f	t	2026-10-01	2026-12-15	t	9
hunterxhunter-greed-island	420	2026-09-30 04:39:56.098021+00	2026-10-19 09:30:06.163098+00	日版 一番賞《HUNTER×HUNTER 獵人》貪婪之島篇	一番賞	《獵人》貪婪之島篇一番賞，A賞為奇犽 1/7 手辦，最後賞為全員紀念場景模型。	\N	現貨	from-green-700 via-lime-500 to-yellow-400	compass	/uploads/hunterxhunter-greed-island/hunterxhunter-greed-island-cover-6d33e18d.jpg	t	f	2026-07-10	2026-10-05	t	1
deep-sea-tank	280	2026-09-30 04:39:56.09963+00	2026-10-20 06:28:52.657078+00	原創一番賞《深海水族箱》	自製賞	手繪深海生物系列，收錄絨毛玩偶、鑰匙圈與透明壓克力吊飾。	\N	現貨	from-teal-500 via-cyan-500 to-blue-600	waves	/uploads/deep-sea-tank/deep-sea-tank-cover-3119211c.jpg	f	f	2026-08-01	2026-10-20	t	3
haikyu-karasuno	400	2026-10-20 05:07:03.469125+00	2026-10-22 04:23:06.421874+00	日版 一番賞《排球少年!!》烏野高校 春高篇	一番賞	《排球少年!!》春高篇一番賞，A賞為日向翔陽 扣球公仔，收錄影山、月島等烏野排球部成員周邊。	\N	現貨	from-emerald-500 via-teal-400 to-cyan-300	crown	/uploads/haikyu-karasuno/haikyu-karasuno-cover-eb20d157.jpg	f	t	2026-10-20	2026-12-31	t	8
onepiece-wano-1	380	2026-09-30 04:39:56.098844+00	2026-10-19 10:00:47.699389+00	日版 一番賞《航海王 ONE PIECE》和之國篇	一番賞	《航海王》和之國篇一番賞，收錄魯夫五檔、索隆三刀流等人氣造型手辦與周邊。	\N	現貨	from-red-600 via-orange-500 to-yellow-400	anchor	/uploads/onepiece-wano-1/onepiece-wano-1-cover-72bf3e01.jpg	f	f	2026-09-20	2026-12-01	t	2
iphone-16-pro-max	500	2026-09-30 04:39:56.100336+00	2026-10-20 01:49:32.568211+00	3C賞《iPhone 16 Pro Max 現貨直抽》	3C賞	電子產品抽獎賞，A賞為 iPhone 16 Pro Max 1TB，另有 AirPods、行動電源等獎項。	\N	現貨	from-gray-800 via-gray-600 to-gray-400	smartphone	/uploads/iphone-16-pro-max/iphone-16-pro-max-cover-022cfa13.jpg	t	f	2026-08-15	2026-10-15	t	4
demonslayer-hashira	380	2026-09-30 04:39:56.104369+00	2026-10-20 06:28:14.559913+00	日版 一番賞《鬼滅之刃》柱稽古篇	一番賞	《鬼滅之刃》柱稽古篇一番賞，收錄炭治郎、義勇等柱與鬼殺隊角色手辦。	420	現貨	from-rose-600 via-pink-500 to-teal-400	flame	/uploads/demonslayer-hashira/demonslayer-hashira-cover-141557ee.jpg	t	f	2026-05-01	2026-09-10	t	10
onepunchman-hero	400	2026-10-20 04:48:14.248642+00	2026-10-20 04:59:40.297299+00	日版 一番賞《一拳超人 ONE PUNCH MAN》英雄協會篇	一番賞	《一拳超人》英雄協會篇一番賞，A賞為埼玉 1/7 手辦，收錄傑諾斯、龍捲等人氣英雄造型周邊。	\N	現貨	from-emerald-500 via-teal-400 to-cyan-300	trophy	/uploads/onepunchman-hero/onepunchman-hero-cover-00aca965.jpg	f	t	2026-10-20	2026-12-31	t	7
scratch-lucky-star	100	2026-09-30 04:39:56.100994+00	2026-10-19 06:05:01.683901+00	刮刮樂《幸運星塵》即刮即中	刮刮樂	低單價刮刮樂，每抽必中小獎，滿額有機會刮中特別大獎。	\N	現貨	from-yellow-400 via-amber-400 to-orange-400	sparkles	/uploads/scratch-lucky-star/scratch-lucky-star-cover.jpg	f	f	2026-09-01	2026-12-31	t	5
spyxfamily-mission	320	2026-09-30 04:39:56.105278+00	2026-10-20 07:30:38.181797+00	日版 一番賞《SPY×FAMILY 間諜家家酒》任務日常	一番賞	佛傑一家日常主題一番賞，預購享優先出貨與限定貼紙加贈。	\N	預購	from-sky-400 via-indigo-300 to-pink-300	glasses	/uploads/spyxfamily-mission/spyxfamily-mission-cover-76a2af94.jpg	f	t	2026-10-05	2026-12-20	t	11
frieren-journey-1	400	2026-09-30 04:39:56.09647+00	2026-12-18 05:56:10.974485+00	日版 一番賞《葬送的芙莉蓮》魔法使的旅途 Vol.1	一番賞	《葬送的芙莉蓮》最新一番賞，收錄芙莉蓮、欣梅爾等人氣角色造型公仔與周邊小物，最後賞為限定紀念場景模型。	\N	現貨	from-emerald-500 via-teal-400 to-cyan-300	wand	/uploads/frieren-journey-1/frieren-journey-1-cover.jpg	f	t	2026-09-01	2026-12-31	t	0
\.


--
-- Data for Name: shipments; Type: TABLE DATA; Schema: public; Owner: ichiban
--

COPY public.shipments (id, user_id, recipient_name, phone, address, note, created_at, status, carrier, tracking_number, shipped_at, delivered_at, updated_at) FROM stdin;
5cc9b13c-7792-484a-b6f9-c99e64f09c1b	9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	劉偉健	0911111111	土城看守所		2026-10-16 06:43:25.722789+00	pending	黑貓宅急便		\N	\N	2026-10-19 05:12:02.384627+00
ba549dda-06f3-466d-a551-b9887881311d	9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	劉偉健	0911111111	土城看守所		2026-10-19 04:57:16.33238+00	shipped	黑貓宅急便	9088-1234-5566	2026-10-19 05:14:02.819929+00	\N	2026-10-19 05:14:02.820154+00
d4f04b4a-3af5-426d-8bda-7292a2ab8060	9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	劉偉健	0911111111	土城看守所		2026-10-19 04:57:03.760992+00	delivered	黑貓宅急便	9088-1234-5592	2026-10-19 05:16:30.337372+00	2026-10-19 05:18:05.011731+00	2026-10-19 05:18:05.011907+00
\.


--
-- Data for Name: shop_items; Type: TABLE DATA; Schema: public; Owner: ichiban
--

COPY public.shop_items (id, name, description, category, cost, stock, sort_order, created_at, updated_at) FROM stdin;
shop-power-bank	10000mAh 快充行動電源	支援 PD 快充，附贈收納袋。	3C	600	15	6	2026-09-30 04:39:56.108499+00	2026-12-18 06:03:03.61778+00
shop-acrylic-stand	人氣角色壓克力立牌組	隨機出貨，共 5 款人氣角色造型任選一款。	周邊小物	450	9	1	2026-09-30 04:39:56.106779+00	2026-12-18 06:12:19.720143+00
shop-canvas-bag	IchibanGo 限定帆布袋	官方限定聯名帆布袋，厚磅帆布材質，可放 A4 文件。	生活雜貨	300	20	0	2026-09-30 04:39:56.106281+00	2026-10-22 04:19:41.563125+00
shop-sticker-pack	一番賞紀念貼紙組	收錄歷年人氣賞品造型貼紙，一組 10 入。	周邊小物	80	60	2	2026-09-30 04:39:56.107187+00	2026-10-22 04:19:41.563505+00
shop-shipping-voucher	全店免運兌換券	下次結帳可折抵一筆訂單的運費。	兌換券	150	0	3	2026-09-30 04:39:56.107528+00	2026-10-22 04:19:41.563639+00
shop-keychain	限量壓克力鑰匙圈	限量編號版壓克力鑰匙圈。	周邊小物	200	0	5	2026-09-30 04:39:56.108204+00	2026-10-22 04:19:41.563892+00
shop-earbuds	真無線藍牙耳機	主動降噪，續航 24 小時（含充電盒）。	3C	800	5	7	2026-09-30 04:39:56.108768+00	2026-10-22 04:19:41.564436+00
shop-mug	質感陶瓷馬克杯	350ml 骨瓷馬克杯，可微波使用。	生活雜貨	350	8	4	2026-09-30 04:39:56.107869+00	2026-10-22 04:19:41.563766+00
\.


--
-- Data for Name: shop_redemptions; Type: TABLE DATA; Schema: public; Owner: ichiban
--

COPY public.shop_redemptions (id, user_id, shop_item_id, cost, shipment_id, created_at) FROM stdin;
eeb70549-1353-4c3b-a7a4-a0ab622c579f	9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	shop-acrylic-stand	450	\N	2026-10-13 07:56:22.831145+00
69f77858-192c-4def-9c92-2e7d0f10041e	9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	shop-acrylic-stand	450	5cc9b13c-7792-484a-b6f9-c99e64f09c1b	2026-10-13 09:36:04.905651+00
a498dde9-fa07-4294-9ffe-f836e1ee7fc0	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	shop-acrylic-stand	450	\N	2026-12-18 06:12:19.720896+00
\.


--
-- Data for Name: topup_orders; Type: TABLE DATA; Schema: public; Owner: ichiban
--

COPY public.topup_orders (id, merchant_trade_no, user_id, amount, points, payment_method, status, ecpay_trade_no, paid_at, created_at, updated_at) FROM stdin;
92bbc1e1-2b46-4091-8321-916e539af749	T2026121813251476594	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	1000	1030	card	paid	2612181325154197	2026-12-18 05:26:23.722629+00	2026-12-18 05:25:14.848818+00	2026-12-18 05:26:23.722673+00
3567fb0b-6497-4874-8e14-589080794051	T2026121813253413108	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	3000	3150	card	paid	2612181325344198	2026-12-18 05:27:20.669682+00	2026-12-18 05:25:34.066974+00	2026-12-18 05:27:20.669736+00
703bf40c-f42b-4bdf-a3aa-546a09a86583	T2026121813181214118	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	30000	33000	card	pending		\N	2026-12-18 05:18:12.024185+00	2026-12-18 05:18:12.024185+00
f689bf22-2cc3-4c96-bba1-1956a900180d	T2026121813205125501	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	1000	1030	card	paid	2612181320524184	2026-12-18 05:21:19.876006+00	2026-12-18 05:20:51.928392+00	2026-12-18 05:21:19.876043+00
630563a3-8307-4dbe-9635-fd2f716fc099	T2026121813235674902	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	30000	33000	cvs	pending		\N	2026-12-18 05:23:56.606001+00	2026-12-18 05:23:56.606001+00
95c8f2e1-ca87-447b-96cf-b68ed94dc980	T2026121813240407865	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	500	510	cvs	pending		\N	2026-12-18 05:24:04.885608+00	2026-12-18 05:24:04.885608+00
f1091bb5-9fb5-43b2-93d2-5e65b5347fc6	T2026121813240634319	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	1000	1030	atm	pending		\N	2026-12-18 05:24:06.919549+00	2026-12-18 05:24:06.919549+00
25232f9e-4eff-4718-a482-00ea1d5d5462	T2026121813241998152	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	500	510	atm	pending		\N	2026-12-18 05:24:19.47584+00	2026-12-18 05:24:19.47584+00
b6d4a9c1-31cf-4103-bf84-30ae8e1322fd	T2026121813243630596	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	5000	5300	card	paid	2612181324374193	2026-12-18 05:25:27.111153+00	2026-12-18 05:24:36.988827+00	2026-12-18 05:25:27.111197+00
ab5b1bad-6fa0-492b-8ae1-7d13f1cbbc7b	T2026121813272825652	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	500	510	card	pending		\N	2026-12-18 05:27:28.266687+00	2026-12-18 05:27:28.266687+00
88af023a-1077-4f6e-b157-946ee836c2da	T2026121813273392077	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	500	510	card	pending		\N	2026-12-18 05:27:33.05067+00	2026-12-18 05:27:33.05067+00
08fa6e4b-6360-4a2a-8f5b-11694ff458cf	T2026121813274300139	e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	500	510	card	pending		\N	2026-12-18 05:27:43.083284+00	2026-12-18 05:27:43.083284+00
\.


--
-- Data for Name: users; Type: TABLE DATA; Schema: public; Owner: ichiban
--

COPY public.users (id, email, password_hash, nickname, phone, real_name, address, points, created_at, updated_at, is_admin) FROM stdin;
3669ae19-2aaa-4df5-8d39-5723920b3011	test2@gmail.com	$2a$10$jvZDWT4OpiAvgAieY/gSYuJzvDIBUw9NF17.5elYohngK2/xieCQq	統神	0911111111	張嘉航	小琉球	100000	2026-09-30 04:44:43.804448+00	2026-09-30 04:45:28.679679+00	f
e4a8be3d-d68d-49b1-b903-2dcc5b9ec8ca	admin@gmail.com	$2a$10$9IeWPcKIxiXVsnz2dBUmaexKtVzXYgEypfXgV7fTGoGQe5JVkvkFC	Toyz3469	0911111111	劉偉健	香港	305399	2026-10-19 05:10:22.848631+00	2026-12-23 06:29:44.350584+00	t
9b8f3c8f-40d3-48cf-af68-bd0bae4816a5	test@gmail.com	$2a$10$D8DqtojK2nKqJbjG1G2rcuvyGbM8YIgJAXtZfF2HjYgggV7X7bXpe	超派	0911111111	雞排	台北	429858	2026-09-30 04:43:32.051195+00	2026-12-23 06:30:14.980484+00	f
\.


--
-- Name: daily_task_progresses daily_task_progresses_pkey; Type: CONSTRAINT; Schema: public; Owner: ichiban
--

ALTER TABLE ONLY public.daily_task_progresses
    ADD CONSTRAINT daily_task_progresses_pkey PRIMARY KEY (id);


--
-- Name: draw_records draw_records_pkey; Type: CONSTRAINT; Schema: public; Owner: ichiban
--

ALTER TABLE ONLY public.draw_records
    ADD CONSTRAINT draw_records_pkey PRIMARY KEY (id);


--
-- Name: point_adjustments point_adjustments_pkey; Type: CONSTRAINT; Schema: public; Owner: ichiban
--

ALTER TABLE ONLY public.point_adjustments
    ADD CONSTRAINT point_adjustments_pkey PRIMARY KEY (id);


--
-- Name: prizes prizes_pkey; Type: CONSTRAINT; Schema: public; Owner: ichiban
--

ALTER TABLE ONLY public.prizes
    ADD CONSTRAINT prizes_pkey PRIMARY KEY (id);


--
-- Name: products products_pkey; Type: CONSTRAINT; Schema: public; Owner: ichiban
--

ALTER TABLE ONLY public.products
    ADD CONSTRAINT products_pkey PRIMARY KEY (id);


--
-- Name: shipments shipments_pkey; Type: CONSTRAINT; Schema: public; Owner: ichiban
--

ALTER TABLE ONLY public.shipments
    ADD CONSTRAINT shipments_pkey PRIMARY KEY (id);


--
-- Name: shop_items shop_items_pkey; Type: CONSTRAINT; Schema: public; Owner: ichiban
--

ALTER TABLE ONLY public.shop_items
    ADD CONSTRAINT shop_items_pkey PRIMARY KEY (id);


--
-- Name: shop_redemptions shop_redemptions_pkey; Type: CONSTRAINT; Schema: public; Owner: ichiban
--

ALTER TABLE ONLY public.shop_redemptions
    ADD CONSTRAINT shop_redemptions_pkey PRIMARY KEY (id);


--
-- Name: topup_orders topup_orders_pkey; Type: CONSTRAINT; Schema: public; Owner: ichiban
--

ALTER TABLE ONLY public.topup_orders
    ADD CONSTRAINT topup_orders_pkey PRIMARY KEY (id);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: ichiban
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: idx_draw_records_created_at; Type: INDEX; Schema: public; Owner: ichiban
--

CREATE INDEX idx_draw_records_created_at ON public.draw_records USING btree (created_at);


--
-- Name: idx_draw_records_product_id; Type: INDEX; Schema: public; Owner: ichiban
--

CREATE INDEX idx_draw_records_product_id ON public.draw_records USING btree (product_id);


--
-- Name: idx_draw_records_shipment_id; Type: INDEX; Schema: public; Owner: ichiban
--

CREATE INDEX idx_draw_records_shipment_id ON public.draw_records USING btree (shipment_id);


--
-- Name: idx_draw_records_user_id; Type: INDEX; Schema: public; Owner: ichiban
--

CREATE INDEX idx_draw_records_user_id ON public.draw_records USING btree (user_id);


--
-- Name: idx_point_adjustments_admin_id; Type: INDEX; Schema: public; Owner: ichiban
--

CREATE INDEX idx_point_adjustments_admin_id ON public.point_adjustments USING btree (admin_id);


--
-- Name: idx_point_adjustments_user_id; Type: INDEX; Schema: public; Owner: ichiban
--

CREATE INDEX idx_point_adjustments_user_id ON public.point_adjustments USING btree (user_id);


--
-- Name: idx_prizes_product_id; Type: INDEX; Schema: public; Owner: ichiban
--

CREATE INDEX idx_prizes_product_id ON public.prizes USING btree (product_id);


--
-- Name: idx_product_slot; Type: INDEX; Schema: public; Owner: ichiban
--

CREATE UNIQUE INDEX idx_product_slot ON public.draw_records USING btree (product_id, slot_number);


--
-- Name: idx_shipments_user_id; Type: INDEX; Schema: public; Owner: ichiban
--

CREATE INDEX idx_shipments_user_id ON public.shipments USING btree (user_id);


--
-- Name: idx_shop_redemptions_created_at; Type: INDEX; Schema: public; Owner: ichiban
--

CREATE INDEX idx_shop_redemptions_created_at ON public.shop_redemptions USING btree (created_at);


--
-- Name: idx_shop_redemptions_shipment_id; Type: INDEX; Schema: public; Owner: ichiban
--

CREATE INDEX idx_shop_redemptions_shipment_id ON public.shop_redemptions USING btree (shipment_id);


--
-- Name: idx_shop_redemptions_shop_item_id; Type: INDEX; Schema: public; Owner: ichiban
--

CREATE INDEX idx_shop_redemptions_shop_item_id ON public.shop_redemptions USING btree (shop_item_id);


--
-- Name: idx_shop_redemptions_user_id; Type: INDEX; Schema: public; Owner: ichiban
--

CREATE INDEX idx_shop_redemptions_user_id ON public.shop_redemptions USING btree (user_id);


--
-- Name: idx_topup_orders_merchant_trade_no; Type: INDEX; Schema: public; Owner: ichiban
--

CREATE UNIQUE INDEX idx_topup_orders_merchant_trade_no ON public.topup_orders USING btree (merchant_trade_no);


--
-- Name: idx_topup_orders_user_id; Type: INDEX; Schema: public; Owner: ichiban
--

CREATE INDEX idx_topup_orders_user_id ON public.topup_orders USING btree (user_id);


--
-- Name: idx_user_date; Type: INDEX; Schema: public; Owner: ichiban
--

CREATE UNIQUE INDEX idx_user_date ON public.daily_task_progresses USING btree (user_id, date);


--
-- Name: idx_users_email; Type: INDEX; Schema: public; Owner: ichiban
--

CREATE UNIQUE INDEX idx_users_email ON public.users USING btree (email);


--
-- PostgreSQL database dump complete
--

\unrestrict CoBh6H6CgthOU3GLLC7LWMT5skuqJUYlNpid9frny6pDjYO5oUgCebbpRrfmOYD

