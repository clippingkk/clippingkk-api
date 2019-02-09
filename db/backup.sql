--
-- PostgreSQL database cluster dump
--

SET default_transaction_read_only = off;

SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;

--
-- Drop databases (except postgres and template1)
--

DROP DATABASE clippingkk;




--
-- Drop roles
--

DROP ROLE postgres;


--
-- Roles
--

CREATE ROLE postgres;
ALTER ROLE postgres WITH SUPERUSER INHERIT CREATEROLE CREATEDB LOGIN REPLICATION BYPASSRLS PASSWORD 'md5244af1e2823d5eaeeffc42c5096d8260';






--
-- PostgreSQL database dump
--

-- Dumped from database version 11.1 (Debian 11.1-3.pgdg90+1)
-- Dumped by pg_dump version 11.1 (Debian 11.1-3.pgdg90+1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET client_min_messages = warning;
SET row_security = off;

UPDATE pg_catalog.pg_database SET datistemplate = false WHERE datname = 'template1';
DROP DATABASE template1;
--
-- Name: template1; Type: DATABASE; Schema: -; Owner: postgres
--

CREATE DATABASE template1 WITH TEMPLATE = template0 ENCODING = 'UTF8' LC_COLLATE = 'en_US.utf8' LC_CTYPE = 'en_US.utf8';


ALTER DATABASE template1 OWNER TO postgres;

\connect template1

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: DATABASE template1; Type: COMMENT; Schema: -; Owner: postgres
--

COMMENT ON DATABASE template1 IS 'default template for new databases';


--
-- Name: template1; Type: DATABASE PROPERTIES; Schema: -; Owner: postgres
--

ALTER DATABASE template1 IS_TEMPLATE = true;


\connect template1

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: DATABASE template1; Type: ACL; Schema: -; Owner: postgres
--

REVOKE CONNECT,TEMPORARY ON DATABASE template1 FROM PUBLIC;
GRANT CONNECT ON DATABASE template1 TO PUBLIC;


--
-- PostgreSQL database dump complete
--

--
-- PostgreSQL database dump
--

-- Dumped from database version 11.1 (Debian 11.1-3.pgdg90+1)
-- Dumped by pg_dump version 11.1 (Debian 11.1-3.pgdg90+1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: clippingkk; Type: DATABASE; Schema: -; Owner: postgres
--

CREATE DATABASE clippingkk WITH TEMPLATE = template0 ENCODING = 'UTF8' LC_COLLATE = 'en_US.utf8' LC_CTYPE = 'en_US.utf8';


ALTER DATABASE clippingkk OWNER TO postgres;

\connect clippingkk

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_with_oids = false;

--
-- Name: clippings; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.clippings (
    id integer NOT NULL,
    title character varying(255) DEFAULT ''::character varying NOT NULL,
    content text DEFAULT ''::text NOT NULL,
    book_id character varying(255) DEFAULT ''::character varying NOT NULL,
    page_at character varying(255) DEFAULT ''::character varying NOT NULL,
    data_id character varying(255) DEFAULT ''::character varying NOT NULL,
    seq integer DEFAULT 0 NOT NULL,
    created_by integer DEFAULT 0 NOT NULL,
    created_at timestamp without time zone DEFAULT now() NOT NULL,
    updated_at timestamp without time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.clippings OWNER TO postgres;

--
-- Name: clippings_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.clippings_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER TABLE public.clippings_id_seq OWNER TO postgres;

--
-- Name: clippings_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.clippings_id_seq OWNED BY public.clippings.id;


--
-- Name: collections; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.collections (
    id integer NOT NULL,
    clip_id integer DEFAULT 0 NOT NULL,
    user_id integer DEFAULT 0 NOT NULL,
    created_at timestamp without time zone DEFAULT now() NOT NULL,
    updated_at timestamp without time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.collections OWNER TO postgres;

--
-- Name: collections_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.collections_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER TABLE public.collections_id_seq OWNER TO postgres;

--
-- Name: collections_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.collections_id_seq OWNED BY public.collections.id;


--
-- Name: comments; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.comments (
    id integer NOT NULL,
    belongs_to integer DEFAULT 0 NOT NULL,
    created_by integer DEFAULT 0 NOT NULL,
    content character varying(255) DEFAULT ''::character varying NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    created_at timestamp without time zone DEFAULT now() NOT NULL,
    updated_at timestamp without time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.comments OWNER TO postgres;

--
-- Name: comments_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.comments_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER TABLE public.comments_id_seq OWNER TO postgres;

--
-- Name: comments_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.comments_id_seq OWNED BY public.comments.id;


--
-- Name: users; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.users (
    id integer NOT NULL,
    name character varying(255) NOT NULL,
    email character varying(255) NOT NULL,
    pwd character varying(255) NOT NULL,
    avatar character varying(255) DEFAULT ''::character varying NOT NULL,
    checked boolean DEFAULT false NOT NULL,
    created_at timestamp without time zone DEFAULT now() NOT NULL,
    updated_at timestamp without time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.users OWNER TO postgres;

--
-- Name: users_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.users_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER TABLE public.users_id_seq OWNER TO postgres;

--
-- Name: users_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.users_id_seq OWNED BY public.users.id;


--
-- Name: versions; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.versions (
    id integer NOT NULL,
    platform character varying(36) DEFAULT 'Android'::character varying NOT NULL,
    version character varying(36) DEFAULT '0.0.0'::character varying NOT NULL,
    info text DEFAULT ''::text NOT NULL,
    url character varying(255) DEFAULT 'https://kindle.annatarhe.com'::character varying NOT NULL,
    created_at timestamp without time zone DEFAULT now() NOT NULL,
    updated_at timestamp without time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.versions OWNER TO postgres;

--
-- Name: versions_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.versions_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER TABLE public.versions_id_seq OWNER TO postgres;

--
-- Name: versions_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.versions_id_seq OWNED BY public.versions.id;


--
-- Name: clippings id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.clippings ALTER COLUMN id SET DEFAULT nextval('public.clippings_id_seq'::regclass);


--
-- Name: collections id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.collections ALTER COLUMN id SET DEFAULT nextval('public.collections_id_seq'::regclass);


--
-- Name: comments id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.comments ALTER COLUMN id SET DEFAULT nextval('public.comments_id_seq'::regclass);


--
-- Name: users id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.users ALTER COLUMN id SET DEFAULT nextval('public.users_id_seq'::regclass);


--
-- Name: versions id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.versions ALTER COLUMN id SET DEFAULT nextval('public.versions_id_seq'::regclass);


--
-- Data for Name: clippings; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.clippings (id, title, content, book_id, page_at, data_id, seq, created_by, created_at, updated_at) FROM stdin;
1	古兰经	真主在考验信士们﹐在金钱的机会或兴趣浓厚的游戏时毅然选择主麻聚礼﹐将有更大的收益﹐精神的收获比任何物质利益更加高贵。	0	Location 15859-15861	7d181a3887b84e17120e944e5ff0e9f36503e30c0d8872856522787bc4bfa8b1	1	1	2019-02-02 05:26:39.063934	2019-02-02 05:26:39.063934
2	古兰经	﹐证实先知穆圣的学识和智慧不是来自后天的次等求学﹐而是来自真主的上等启示教诲﹐因为他是一个众所周知的文盲。	0	Location 15869-15870	b72cd01f124ae4eaaad03846941ef3b1ed083c3b01036e2d4ca790337aa604ca	2	1	2019-02-02 05:26:39.083521	2019-02-02 05:26:39.083521
3	古兰经	下等人闻道﹐大笑之。不笑﹐不足以有道。	0	Location 16596-16597	9b704361832f54da0b99081813859633cab6e1c75ce36c128b19103b40509bcf	3	1	2019-02-02 05:26:39.094167	2019-02-02 05:26:39.094167
4	古兰经	他本人的财富和地位都不重要﹐重要的是他所宣传的真理﹐纠正蒙昧民众的错误人生观	0	Location 17105-17105	1cb8a59a89918d15e55520b332a461ab2afe0210027d1050272b79c2aa8440ce	4	1	2019-02-02 05:26:39.103191	2019-02-02 05:26:39.103191
5	古兰经	至于自满者﹐你都奉迎他﹐他不受熏陶﹐于你何干﹖至于殷切的来请教你﹐而	0	Location 17241-17241	cb50c1c238917f266866fb647eb208eac8ae5676fd3c1b2b61db8f1917dc96f8	5	1	2019-02-02 05:26:39.112257	2019-02-02 05:26:39.112257
6	古兰经	至于自满者﹐你都奉迎他﹐他不受熏陶﹐于你何干﹖至于殷切的来请教你﹐而且心怀敬畏者﹐你却怠慢他。绝不然﹗这确是一种教训	0	Location 17241-17242	9a323fd13a0c3efe637cd83ca6bbf5b780ae0ba445e80abae2367e4633adec75	6	1	2019-02-02 05:26:39.121794	2019-02-02 05:26:39.121794
7	掘金：让文字沿着路径动起来	产品经理跟我说文字是不会变的，我知道这是最大的谎言。	0	Location 96-97	d22694164bda027f7e795f7d160b2ed105e7b32f1e4b5a2b2289a31999d1acea	7	1	2019-02-02 05:26:39.129684	2019-02-02 05:26:39.129684
8	伯罗奔尼撒战争史	无论伯里克利如何雄辩滔滔，雅典民众却并不领情。他们投票剥夺其权力，并处罚金。不久，雅典人又推举他再度出山。公元前429年，伯里克利再一次当选为将军。同年9月，心力交瘁的他染上瘟疫，不治身亡。	0	Location 197-199	54d0623d0244b82bbfeb84a569a9c0d2253f56f0ee933a66575af89e37dbbbaa	8	1	2019-02-02 05:26:39.136494	2019-02-02 05:26:39.136494
9	伯罗奔尼撒战争史	雅典方面损失约600人，主将克里昂阵亡；斯巴达方面仅战死7人，但主将伯拉西达重伤致死。	0	Location 226-227	635788d0693bedf21db87bf798bc60a42498fd0ce35e31f5655c2a77c2660f49	9	1	2019-02-02 05:26:39.142727	2019-02-02 05:26:39.142727
10	伯罗奔尼撒战争史	雅典社会已形成一边倒的舆论，就是有人反对这样的冒险，也不敢说出来，生怕别人说他们不爱国	0	Location 244-245	4617bdfcc1bcb5c1c06ebeca030bae266abdc42b6f569273fad41eb522998e3c	10	1	2019-02-02 05:26:39.148198	2019-02-02 05:26:39.148198
11	伯罗奔尼撒战争史	修昔底德认为，既然人的本性始终如此，历史也同样会不断重演，因而其著作是永远不会失去价值的。	0	Location 351-352	a406bc43026da1a85d9cbbb6a172720228c1a1444aaf2f7c2efe89efb9c2f944	11	1	2019-02-02 05:26:39.154119	2019-02-02 05:26:39.154119
12	伯罗奔尼撒战争史	因为他们追求的是吸引听众而不是说出事实真相；	0	Location 764-764	8ce415fa995d134295c1fab8e0907b7cfacc2a5b63531a88707fb11052297cf4	12	1	2019-02-02 05:26:39.160708	2019-02-02 05:26:39.160708
13	源氏物语	如此看来，凡人总须以学问为本，再具备大和智慧(注释1)而见用于世，便是强者。	0	Location 5838-5838	3fc20f363086c8007397c51e9042408cb8a168cd53c71adf3e512e9f928d15f3	13	1	2019-02-02 05:26:39.16733	2019-02-02 05:26:39.16733
14	沉默的大多数	某些单调机械的行为，比如吃、排泄、性交，也能带来快感，但因为过于简单，不能和这样的快乐相比	0	Location 371-372	b7373ba3a86fab80e27f77aa9108134eed209c2ddc37f3521d86497ea2d84472	14	1	2019-02-02 05:26:39.172472	2019-02-02 05:26:39.172472
15	沉默的大多数	恕我直言，能够带来思想快乐的东西，只能是人类智慧至高的产物。比这再低一档的东西，只会给人带来痛苦；而这种低档货，就是出于功利的种种想法。	0	Location 374-375	37e9d8998623648f7f89a8cdce6e5b0ccc60e056a1841f201bb052f2bef882db	15	1	2019-02-02 05:26:39.177255	2019-02-02 05:26:39.177255
16	沉默的大多数	最大的痛苦莫过于总有人想要用种种理由消灭幸福所需要的参差多态。这些人想要这样做，最重要的理由是道德；说得更确切些，是出于功利方面的考虑	0	Location 382-383	a202543cf9d435cb956afcb0d988a917c5feccc08bc02c0deb725db292bbe20e	16	1	2019-02-02 05:26:39.182067	2019-02-02 05:26:39.182067
17	沉默的大多数	一般人认为，善良而低智的人是无辜的。假如这种低智是先天造成的，我同意。但是人可以发展自己的智力，所以后天的低智算不了无辜	0	Location 409-410	051783a998230cf4a39d6d58312b76b6881905b7bf29b44a3af4aa17eac4db68	17	1	2019-02-02 05:26:39.187141	2019-02-02 05:26:39.187141
18	沉默的大多数	我上大学时，有一次我的数学教授在课堂上讲到：我现在所教的数学，你们也许一生都用不到，但我还要教，因为这些知识是好的，应该让你们知道。	0	Location 875-876	ab9674b37c1b32b85423f35d941148faea94b193a8a407da5a58cd09a13305c6	18	1	2019-02-02 05:26:39.192125	2019-02-02 05:26:39.192125
19	沉默的大多数	李赤先生死后面带幸福的微笑，只是身上臭烘烘的。	0	Location 1207-1207	d75e8f5e2cc808a52689d0f7ce1c0346b5f1c5a09bef656f0eca5abed3ef5c96	19	1	2019-02-02 05:26:39.196983	2019-02-02 05:26:39.196983
20	沉默的大多数	四书也好，《红楼梦》也罢，本来只是几本书，却硬要把整个大千世界都塞在其中。我相信世界不会因此得益，而是因此受害。	0	Location 1264-1265	2ee151ab9f637cc3e9f4fab0aa4a153df5ab87ed962ef69541b239d7b8fa6c91	20	1	2019-02-02 05:26:39.204755	2019-02-02 05:26:39.204755
21	沉默的大多数	追求智慧与利益无干，这是一种兴趣。现代文明的特快列车竟发轫于一种兴趣，说来叫人不能相信，但恐怕真是这样。	0	Location 1298-1299	41371ce9d51035f51a33cc3f74d5a13dbe8d315e90e7b4c31ec51fafc7b4e8c4	21	1	2019-02-02 05:26:39.223669	2019-02-02 05:26:39.223669
22	少有人走的路1：心智成熟的旅程	自律是解决人生问题最主要的工具，也是消除人生痛苦最主要的方法。	0	Location 97-98	6a4f7c5ffe8d3da958ebd11f4390ccd384a36a998353cde2b1583c2fd56042b5	22	1	2019-02-02 05:26:39.23176	2019-02-02 05:26:39.23176
23	少有人走的路1：心智成熟的旅程	父母习惯用严厉的体罚教训孩子，本质上不是教育，而是发泄自己心中的怨气和不满。	0	Location 200-201	958dad22b2d41e286c9995652ef6f873b97c5954b66e36ef80c2b81cc167a43d	23	1	2019-02-02 05:26:39.239782	2019-02-02 05:26:39.239782
24	少有人走的路1：心智成熟的旅程	对自我价值的认可是自律的基础，因为当一个人觉得自己很有价值时，就会采取一切必要的措施来照顾自己。	0	Location 222-223	8e84c9fb19db4443228e8772bd19bab65a6854d2d571e6964689b0fb7b3324a4	24	1	2019-02-02 05:26:39.246071	2019-02-02 05:26:39.246071
25	菊与刀（唯一一本名家作序·慢读系列）	他们从来没有把自己的任务看成是意识形态的革命，而是当作一项事业。他们心中的目标就是要使日本成为世界上一个举足轻重的强国。	0	Location 942-943	8de7e4ba1f0576cc4f64e31ae19e9ddcdbd11c7cfc9d6f1ea9c29ba04510be2a	25	1	2019-02-02 05:26:39.254314	2019-02-02 05:26:39.254314
26	菊与刀（唯一一本名家作序·慢读系列）	在舆论不赞成改用太阳历、兴办学校及废除对秽多等贱民的不平等待遇等时，他们丝毫没有想去迎合。	0	Location 951-952	941be047c63af68fa4119d65fce9527d76832ac9bde9d2c51efe93614e5513ef	26	1	2019-02-02 05:26:39.261272	2019-02-02 05:26:39.261272
27	菊与刀（唯一一本名家作序·慢读系列）	日本所完成的，是以最小的失败和浪费来建立它最需要的企业。	0	Location 1083-1084	5fff58e767a1f9abe651c3feced423dbef8563f8d2dbd3fd756f480b233a0550	27	1	2019-02-02 05:26:39.267011	2019-02-02 05:26:39.267011
28	菊与刀（唯一一本名家作序·慢读系列）	日军官兵看到各占领区居民们根本不欢迎他们时，十分吃惊。尽管很低，但日本不是给了他们一个地位了吗？难道那些底层人不想要一个等级制吗？	0	Location 1117-1118	6bf6d8da834eddc176f392cf9a2b866f8a344e0dce433b4a108b3a94d58e914f	28	1	2019-02-02 05:26:39.272813	2019-02-02 05:26:39.272813
29	菊与刀（唯一一本名家作序·慢读系列）	日本人对大街上发生的事故一般不大理睬，并不只是因为缺乏主动精神，而是因为他们认为，除了官方警察以外，任何人随便插手都会使对方背上恩情。	0	Location 1214-1216	32c49704d35ecb95b8690899dfca04e8ab28c93f7083438e7098e3eefd29a951	29	1	2019-02-02 05:26:39.277762	2019-02-02 05:26:39.277762
30	菊与刀（唯一一本名家作序·慢读系列）	西方人倾向认为，反对陈规旧习，克服障碍去争取幸福，这是强者的标志。而日本人则认为，所谓强者，恰恰在于敢于抛弃个人幸福而去履行义务。他们认为，性格的坚强不是表现为反抗，而是表现为顺从。	0	Location 2352-2353	deafddde3c196cd532000938bda1c8656e9c9c6cb9f71fff82b6664af59c0e32	30	1	2019-02-02 05:26:39.282503	2019-02-02 05:26:39.282503
31	菊与刀（唯一一本名家作序·慢读系列）	真正的耻感文化依靠外部的强制力来约束行为，而不像真正的罪感文化那样，依靠对罪恶的内省来约束行为。	0	Location 2511-2512	bcb93c6c06deac664531fe52a92eb8bc319c5b475605d6e8182b06c2d9c2e569	31	1	2019-02-02 05:26:39.287628	2019-02-02 05:26:39.287628
32	菊与刀（唯一一本名家作序·慢读系列）	即使恶行未被人发觉，自己也会有罪恶感，而且这种罪恶感会因坦白忏悔而确实得到解脱。	0	Location 2514-2515	90b77a0ffd649f635ab29fbaba3735804ff6cbf793d1e5442005f868d0a63048	32	1	2019-02-02 05:26:39.292617	2019-02-02 05:26:39.292617
33	菊与刀（唯一一本名家作序·慢读系列）	这些上流的中国姑娘人人都具有近乎皇家的仪表，仿佛她们就是这个社会的真正主人，使我感到她们是世界上最文雅的人。即使在高度机械与速度的文明中，她们也不为所动，其安详和沉着与我们日本姑娘的怯懦、拘谨形成强烈对比，显示出社会背景所造成的本质差异”。	0	Location 2545-2548	ea8955ed80accb39bfabf55d672551a4aaff0e191fe7d806366ee0506afe5d80	33	1	2019-02-02 05:26:39.298065	2019-02-02 05:26:39.298065
34	菊与刀（唯一一本名家作序·慢读系列）	禅所求者，唯在己身可发现之光明，不容任何障碍。除尔途中一切孽障，……遇佛杀佛，逢祖灭祖，遇圣剿圣。唯此一途，可以得救	0	Location 2713-2714	0ed4b6ce8395360b29ea7a463d59d2ffc372bd5f2ddb5295a91282ddd0e764ac	34	1	2019-02-02 05:26:39.303108	2019-02-02 05:26:39.303108
35	沉默的大多数	从孔孟到如今，中国的哲学家从来不挑担、不推车。所以他们的智慧从不考虑降低肉体的痛苦，专门营造站着说话不腰疼的理论	0	Location 1664-1665	1a091f7e1fee430aac01a65658fc9a252c75a608033dca77f876a37d73921ab7	35	1	2019-02-02 05:26:39.30786	2019-02-02 05:26:39.30786
36	源氏物语	女子不答复男子，男子痛恨她冷酷无情，此时难免做出违心之事。女子若是身分低微之人，而不理睬男子，男子便怪她无礼，亦不免做出非礼之行。男子若是并无深情，来信只是吟花咏蝶，而女子也用风雅态度对付他，则反而煽动了他的热情。此时可以不睬，就此绝交，女子亦不任其咎。倘男子只是逢场作戏，偶尔寄书，则女子切不可立刻作复，否则后患无穷。总之，凡女子不知谨慎，任心而动，自以为知情识趣，所有兴会都不放过，其结果必然不佳	0	Location 6883-6887	8e2e1e3468f8b7e8110a4be18e728a95a371f5c143b62061c2c838e030000334	36	1	2019-02-02 05:26:39.31262	2019-02-02 05:26:39.31262
37	全球通史	第二次伟大的冒险	0	Location 1221-1221	2f30ba32b2d1943da1b02de32a37468dc8ede5e002641335f1a4876fa8b1149a	37	1	2019-02-02 05:26:39.317375	2019-02-02 05:26:39.317375
38	全球通史	最终产生了文明	0	Location 1223-1223	bb9140a02c48d4ec344cad06b23767fc0d403864fc726f37d921fd2f85c5fba0	38	1	2019-02-02 05:26:39.322554	2019-02-02 05:26:39.322554
39	SEO实战密码:60天网站流量提高20倍	当你的网站不能成为权威页面时，就让它成为枢纽页面	0	Location 1169-1169	e70deed12c38c90968cd8b32fd2599d4842f7f1794f1eac71936a94a9802eba6	39	1	2019-02-02 05:26:39.327575	2019-02-02 05:26:39.327575
40	SEO实战密码:60天网站流量提高20倍	要记住，流量本身并不一定是资产，很可能是浪费带宽、客服的无谓付出，只有能转化的有效流量才是资产	0	Location 1528-1528	f93b54e5d4722aa7a431558f183a6511220b8e3bdd55a9757d488689f3d20ae2	40	1	2019-02-02 05:26:39.33299	2019-02-02 05:26:39.33299
41	全球通史	当时获得新型的铁器不仅需要发现一种新金属，还需要发明一套新的冶金技术，这绝不是凭以往经验行事的早期铁匠所能做到的。	0	Location 1718-1719	eae2d69778f96a0930ef70eecccde6ed8f261696d19dc0967a004e3952e3e23b	41	1	2019-02-02 05:26:39.348493	2019-02-02 05:26:39.348493
42	全球通史	享有特权的知识分子集团对缩小这种差距一般都是支持的，因为他们在国家中居于垄断地位，需要追求国家的稳定和发展。但是这种潮流却遭到了那些头脑简单的书吏的反对，他们在国内煽起某种骚动，从而影响到了政治和文化两个领域。	0	Location 2052-2054	06f18b3ab2a0070752b6bdfcabcb9c0b6bdadee27312c496b98b07710fcda400	42	1	2019-02-02 05:26:39.354693	2019-02-02 05:26:39.354693
43	全球通史	。适手做人民领袖的不是那些有学问的人，或诚实的人，而是那些无知而卑鄙的人	0	Location 2448-2449	652789c8bfc9bebbf8d20de05bb059e8a189f1f762bfb1378a8734daad73a349	43	1	2019-02-02 05:26:39.360425	2019-02-02 05:26:39.360425
44	全球通史	发人深思的是，唯有战争提供的动力才能稍稍抵消一些当时普遍存在的技术上的萧条状态	0	Location 3516-3517	1efff0a5930949a3d5abe83469721f7cb6d26c432e3dd1a6dfcd85f86ef26a6e	44	1	2019-02-02 05:26:39.365634	2019-02-02 05:26:39.365634
45	全球通史	这种轻视劳动的观念依然普遍存在。在中国，人们热衷于蓄长指甲就是这方面的一个例证。	0	Location 3543-3544	a6d197311aac862486b957c98f9f2ab5259335791342d9f577692c1a70e6df46	45	1	2019-02-02 05:26:39.371296	2019-02-02 05:26:39.371296
46	全球通史	究其原因恰恰是因为中东的古代文明在公元前2000年的侵略中得以幸存下来，而边缘地区的古代文明却被毁灭，从而为新的开端——新的古典文明的出现——扫清了道路。	0	Location 3795-3796	15698e69a58c1e225c006f71ed666494334b636537692715afc611e42af5ba52	46	1	2019-02-02 05:26:39.377586	2019-02-02 05:26:39.377586
47	全球通史	所有的雅文化中“地狱”占据着极为突出的地位，它是那些敢于反对世俗或宗教首领的人的永久集中营。	0	Location 3850-3851	04eeb934eb69921eac89a3529e17a0023d738ebdd9569df459daea4d3f2f2515	47	1	2019-02-02 05:26:39.384781	2019-02-02 05:26:39.384781
48	全球通史	。中国受到欧洲人的关注，不仅是因为它很富庶，也因为它不信奉伊斯兰教，因此被看作反对穆斯林的可能联盟。	0	Location 4040-4041	fcc5d73f18ce1fff1bd2cb4cf3fdc606184d9a5700368469c6600bbf9a6da346	48	1	2019-02-02 05:26:39.390527	2019-02-02 05:26:39.390527
103	演员自我修养	所有的小线条都朝向同一方向，构成贯穿整个剧本的一条主线。	0	Location 3522-3522	73dcc88ae0172a2fdd94066f042d73de712647852bdbe8c5f13cbd87a8e070f7	103	1	2019-02-02 05:26:39.743635	2019-02-02 05:26:39.743635
49	全球通史	正是他所描写的有关中国和香料群岛的迷人景象，召唤着伟大的探险者们在穆斯林帝国封锁陆上道路之后为直接寻找一条海上航线而继续前进。	0	Location 4093-4094	f6529d4fcc2c7d6d68680dc10d7ed201ab0d76b8d69fad80a888ff091cb9e606	49	1	2019-02-02 05:26:39.395963	2019-02-02 05:26:39.395963
50	全球通史	阿拔斯王朝不仅以富裕和豪华著称于世，而且以一段时期内宗教信仰较为自由而闻名，很明显这种自由在当时的西方是绝对没有的。	0	Location 4269-4270	52c8b2891003043679489f2a75cb6607b85148c4feb77c7735641c4c7bd7f661	50	1	2019-02-02 05:26:39.401493	2019-02-02 05:26:39.401493
51	全球通史	铁木真12岁时父亲中毒身亡，因此这位未来大汗的童年生活非常悲惨，、铁木真精通部落政治的复杂艺术，将忠诚、狡猾、无情的背叛及自身的勇猛等各种因素创造性地混合在一起。正是由于这一点，他才能够扭转其早年地位低下的逆境，并在转而反对他的首领和消灭所有对手之后最后统一了所有讲蒙古语的部落。	0	Location 4410-4413	df68a2e4a969b6f2aafd227a99df521d2a3156ddc3262b0bbc7e6bae8f0e8c1f	51	1	2019-02-02 05:26:39.40649	2019-02-02 05:26:39.40649
52	全球通史	拜占廷1000年的存在只产生了灭绝；而西方在中世纪1000年中的努力却产生了文艺复兴、现代社会，并最终产生了自由世界。——威廉·卡罗尔·巴克	0	Location 4609-4611	7a094a17a4acc935b1c51a4608f94ece848a06196341736dd443cacff2c0d180	52	1	2019-02-02 05:26:39.411271	2019-02-02 05:26:39.411271
53	全球通史	起义在中国传统上是一种宪法赋予的合法手段，人们经常以此种方式来阻止武断而暴戾的立法和行政。	0	Location 5041-5042	08e8abeb26af83ec3005223c7f5a2b15b11ed4f234f2fadf9b63ce4d1c470982	53	1	2019-02-02 05:26:39.417366	2019-02-02 05:26:39.417366
54	全球通史	自治市的自由民从一开始就表现出自信和独立，而这种精神正是欧亚大陆其他任何地区都没有的	0	Location 5308-5309	405cf4f8e602210712e52962c7a2fe10dcc339b6ae78ea5c8bd9bf419f93c94e	54	1	2019-02-02 05:26:39.423326	2019-02-02 05:26:39.423326
55	全球通史	他出身贫寒，无法获得一个正式的高等学位。但古话说塞翁失马焉知非福，他因此而得以免受当时典型的奥斯曼教育，即潜心进行肤浅而教条的穆斯林神学研究。	0	Location 5412-5413	679e3fd0db01fa4b81113924429e6db7e3278756663cd5d6a079bc3d7254416f	55	1	2019-02-02 05:26:39.428299	2019-02-02 05:26:39.428299
56	全球通史	勒比警告他的人民，如果不放弃教条主义，他们将很快地“用张得像牛眼一样大的眼睛来看这个世界。”他的预见是先知先觉的。在他身后土耳其人仍然像其他非西方人一样固守着他们的宗教蒙昧主义，他们为此付出了沉重的代价。而基督教的异教徒通过运用他们的知识不仅最终成为新大陆的主人，而且成为古伊斯兰教帝国和儒教帝国的主人。	0	Location 5422-5425	80b7ca2f5f0d938cfca4714cb53fcc9d35b672632f33eee8a8864bc0e5692eb2	56	1	2019-02-02 05:26:39.433028	2019-02-02 05:26:39.433028
57	全球通史	尽管当时在西方被认为是理所当然，但与中国人的观念却仍是背道而驰的。	0	Location 6608-6609	d6a49a0a058d9adc760d9e90e4414eb17b7e5093a13542f3f19afd02033ad9b8	57	1	2019-02-02 05:26:39.439017	2019-02-02 05:26:39.439017
58	全球通史	不断变化和“进步”的观念，尽管当时在西方被认为是理所当然，但与中国人的观念却仍是背道而驰的。	0	Location 6608-6609	7bbf698653291f48279f1313114719792a7489605fd6f481576e3214d3840eb3	58	1	2019-02-02 05:26:39.444112	2019-02-02 05:26:39.444112
59	深入解析Go	如果那么做，存储结构将变成key1/value1/key2/value2… 设想如果是这样的一个map[int64]int8，考虑到字节对齐，会浪费很多存储空间。不得不说通过上述的一个小细节，可以看出Go在设计上的深思熟虑。	0	Location 369-370	a24841f75c3ad8e72d89c321343f403e18737bf0acad308deae653d46812b823	59	1	2019-02-02 05:26:39.448948	2019-02-02 05:26:39.448948
60	深入解析Go	goroutine切换时，上下文信息保存在结构体的sched域中。goroutine是轻量级的 线程 或者称为 协程 ，切换时并不必陷入到操作系统内核中，所以保存过程很轻量	0	Location 997-1001	c245499ca880f07ce927ac78ab065294b07481770db92f7835dbb5cc637ecbe5	60	1	2019-02-02 05:26:39.454031	2019-02-02 05:26:39.454031
61	全球通史	其中一个声音来自卡提比·舍勒比——17世纪上半期土耳其著名的书志编纂家、百科全书作家和历史学家。由于出身贫寒，他没有杌会接受正规的高等教育。但这简直是一件幸事，使他免受了当时土耳其肤浅的、专业分类极其细化的穆斯林教学的束缚	0	Location 6822-6824	1406d87d60364ef48e28dd500436a55343de7f28c57b555318d10e2fe9b6d215	61	1	2019-02-02 05:26:39.471964	2019-02-02 05:26:39.471964
62	全球通史	获取高利贷的人去地狱，不这么干的人只好去贫民窟。	0	Location 7108-7109	8f5891604175a86a62beda6e51dc4e2436c2f6afb2833fc406498058c4fede0e	62	1	2019-02-02 05:26:39.479636	2019-02-02 05:26:39.479636
63	全球通史	当地理大发现揭示出有更多的穆斯林有待于消灭，有新的异教徒有待于从盲目崇拜中解救出来时，伊比利亚人的圣战也就随之扩展到了大洋彼岸。	0	Location 7333-7335	0826439d93015f18e1bf859b0cd6d25f4bf54de278b9e7d2e435eb4f336bdea2	63	1	2019-02-02 05:26:39.487773	2019-02-02 05:26:39.487773
64	全球通史	西班牙君主坚定地支持哥伦布，投人大笔资金为他装备了另外三支远征队。	0	Location 7399-7399	1b2a23c69da45c17209f6ad15d673b7010159026ecbcfdf24a6035769d68af26	64	1	2019-02-02 05:26:39.494279	2019-02-02 05:26:39.494279
65	全球通史	另一艘船则成功地完成了一次令人难以置信的航行：它先穿过望加锡海峡、越过印度洋，然后绕过好望角，沿非洲西岸北航。1522年9月3日，这艘唯一幸存的船——船体严重漏水、船员已大批死亡的“维多利亚号”缓慢地驶人塞维利亚港。	0	Location 7497-7499	2f8f255bed360b42f5b13c5cdd5a95293cf45a70195bfbe920386c85f31f59c1	65	1	2019-02-02 05:26:39.499586	2019-02-02 05:26:39.499586
66	全球通史	富于讽刺意味的是，西班牙海外事业的最终结果是进一步刺激了西北欧迅速发展的资本主义经济，而在伊比利亚半岛它却仅仅提供了足够的财富以阻碍早该实行的基本制度改革。这就是帝国繁荣数十年后突然无可挽回地衰落的根本原因。	0	Location 7623-7625	1d3feab05db7c9c8e5804ab9fede77ce9e40561e4eba86229bc105e09465c86c	66	1	2019-02-02 05:26:39.506284	2019-02-02 05:26:39.506284
67	全球通史	当欧洲人发现新的海洋、大陆和文明时，他们有一种瞪大眼睛的惊讶感觉。他们在贪婪地为战利品和贸易而战时，还表现出某种谦卑。他们有时甚至焦急地探求良知，就像在如何对待西属美洲的印第安人时所显示的那样。	0	Location 8301-8303	d1146535adbd183aae7109970ba11cdbb622df41212dde185b56aac058ee9830	67	1	2019-02-02 05:26:39.511859	2019-02-02 05:26:39.511859
68	全球通史	在古代，存在着一种反对将创造性的学习与体力劳动结合起来的强烈偏见	0	Location 8460-8460	d5516c40277d79763ecf1701cdd34e716ecc6a9c70739212a525c7e8771d2bc1	68	1	2019-02-02 05:26:39.517933	2019-02-02 05:26:39.517933
69	全球通史	这一程序在今天看来似乎是合情合理、显而易见的，但在哈维的时代却不可想象。在哈维生活的时代就能使用今天看起来很平常的科学方法，是需要巨大的勇气的	0	Location 8468-8470	d27ae96dabdad4480672b76ba686dd15c58a392a2a10f7f83cb2393e3700056e	69	1	2019-02-02 05:26:39.523649	2019-02-02 05:26:39.523649
70	特朗普登台：美国不可预测的未来	世界银行和普华永道会计师事务所也发布了全球企业税负情况报告，该报告统计了190个国家和地区企业税费负担指标的总税率。这里的“总税率”指的是企业税收和各种强制性缴费占商业利润的比例。其中中国内地总税率为68%，远高于世界平均水平，位列世界第12位。世界平均总税率是40.6%，香港为22.9%、新加坡为19.1%、台湾为34.5%。近四年来，世行公布的企业总税率，中国内地一直在此高位徘徊，没有丝毫降低	0	Location 76-79	b92c77723a580ec2ab9c38310e6c995bbb3d3e3f42ffda223dcadee83091eae9	70	1	2019-02-02 05:26:39.528052	2019-02-02 05:26:39.528052
71	特朗普登台：美国不可预测的未来	过去一个世纪令人瞩目的公共卫生进步被埋葬在美国人越来越大的腰围的皱褶里	0	Location 354-355	9dc39a9b3b0bacc51fdccd5d33fe849906280db4db7b091c3b8dee529e436d47	71	1	2019-02-02 05:26:39.532544	2019-02-02 05:26:39.532544
72	特朗普登台：美国不可预测的未来	这让人想起罗斯福新政，当年人们坚信是罗斯福把美国从1930年代的大萧条里拯救出来的，但很多经济学家认为，如果没有罗斯福新政，大萧条会更快结束	0	Location 910-911	2685b29d3e90360fd7276677f2b37713c5bb82ada48c76b07cd162b98deb300b	72	1	2019-02-02 05:26:39.537413	2019-02-02 05:26:39.537413
73	特朗普登台：美国不可预测的未来	如果人类没有超越自己的理想，社会也发展不到今天。我觉得任何时候，理想主义都不应该被嘲笑	0	Location 948-949	2d5aeae77b5a4e4d85c1ce69f8567d8f33f0c4107e78a7b02df55b678d43bceb	73	1	2019-02-02 05:26:39.542215	2019-02-02 05:26:39.542215
74	全球通史	这些变化大都是在国内很多人的激烈反对下完成的。彼得在其整个统治期间不仅要与群众的冷漠和怀疑作斗争，还必须与保守的大贵族和教士的公开或隐蔽的反对作斗争	0	Location 9539-9541	e005c451ecfa02c25a0a87be9b0494ce43d7e565e61520b065d1b9123d40d14e	74	1	2019-02-02 05:26:39.546964	2019-02-02 05:26:39.546964
75	全球通史	她比独断的彼得有知识得多，她积极地赞助文学、艺术、戏剧和报刊。	0	Location 9545-9545	732c46552b3c4fdb59640d5d18a59c2220ead416b7efd508bfdefde68c477dfb	75	1	2019-02-02 05:26:39.551667	2019-02-02 05:26:39.551667
76	全球通史	流血星期日无可挽救地打碎了许多俄罗斯人历来所珍爱的沙皇仁慈的“小父亲”形象。整个帝国的公民都转而反对沙皇政权，致使1905年的俄罗斯大革命突然发生	0	Location 9740-9742	4c5461221a9d861b0e57209bfd34ba94b6b0d9e0b300b9fd7044ce5b89ebf16d	76	1	2019-02-02 05:26:39.556757	2019-02-02 05:26:39.556757
77	全球通史	19世纪后半期，西方列强为了阻止俄罗斯对中东的扩张，积极鼓励土耳其人搞军事现代化。被派到国外去上外国军事学院的许多年轻人中，有一部分人除了吸收西方的军事技术外，还吸收了西方的思想意识，这是不可避免的。因此，当奥斯曼旧政权于1908年被最后推翻时，发动政变的既不是一个政党，也不是一个群众运动，而是一个军方小团体，也就不足为奇了。	0	Location 9876-9879	ada6eb6578fbc4fed85a9fe9b6e20738d96236de653b9fa0008b1053c329234a	77	1	2019-02-02 05:26:39.563348	2019-02-02 05:26:39.563348
78	全球通史	回顾起来，这场战争是远东历史乃至世界历史上的一个重要转折点。毫无疑问，它确立了日本的强国地位，改变远东地区的力量对比。更有意义的是，历史上第一次有一个亚洲国家战胜了一个欧洲国家，而且是一个大帝国。这对整个亚洲均产生了鼓舞人心的影响。它向各殖民地民族的千百万人表明，欧洲的统治并非神圣和命中注定的。自征服者时代以来白人第一次被打败，全球所有的非白人民族都充满了令人激动的希望。从这种意义上来说，日俄战争是近代历史上的一个里程碑，是非欧洲民族充分觉醒的序幕。	0	Location 10286-10291	9519cc83b9ce8c7603e6f9c409adb0bb5008c5e84a63ae47fb49c7d2315a1e31	78	1	2019-02-02 05:26:39.569665	2019-02-02 05:26:39.569665
79	全球通史	由于利润丰厚，各大既得利益集团都坚决反对任何控制或废除奴隶贸易的建议。首先，所有的非洲酋长就反对，因为他们用一个强壮的奴隶可以换得20到30英镑。	0	Location 10347-10348	d9c7fa813bc7249ddd7b209255044c402e20f4431bc6cfc7f2fd8e05a072a47a	79	1	2019-02-02 05:26:39.575019	2019-02-02 05:26:39.575019
80	全球通史	其实远在欧洲人出现之前，阿拉伯人就已开始从事奴隶贸易，而在整个19世纪中，甚至是在进入20世纪以后，这一贸易仍在进行。被俘的奴隶或被迫穿过撒哈拉大沙漠抵达北非市场，或被带到东非沿岸的港口，再被装上船运往桑给巴尔、马达加斯加、阿拉伯半岛、土耳其、波斯乃至印度——大部分奴隶都在印度洋一些岛屿上的丁香种植园和甘蔗种植园中工作。这一贸易比起西非沿岸的贸易更难禁绝，尽管英国海军不断地在红海和印度洋上巡逻，但它却仍然一直持续到第一次世界大战以前和第一次世界大战以后。	0	Location 10370-10374	0dd09e85f0899ae910469fd00e02c8d326752a9aa28f07e8c5e4190f775f7fc7	80	1	2019-02-02 05:26:39.579998	2019-02-02 05:26:39.579998
81	全球通史	他根据对农村的亲身考察断定，占人口70％的贫农是“革命的先锋……没有贫农就没有革命。”这对莫斯科来说绝对是异端邪说，但毛泽东却自行其是，将农民组织起来，建立了独立的军队和政府。	0	Location 11391-11393	3890bb342c05140d3d344bd944719e5d0c3d75ef419d5ff87032a315bd47b4d0	81	1	2019-02-02 05:26:39.595418	2019-02-02 05:26:39.595418
82	全球通史	变环境来适应我们这个种族，而不是像其他所有种族那样去适应环境。	0	Location 13213-13214	3521dbb5923b874a5f35c90feaf7296dff7d59595e54fa006f83440830ef593e	82	1	2019-02-02 05:26:39.602539	2019-02-02 05:26:39.602539
83	全球通史	然而文化变更则引起了恐慌和抵抗，因为它威胁到了传统的、人们已经习惯的价值和实践。	0	Location 13246-13247	910977ec500e2bb41cb1ecebe6c392b6ade21c39f318bb3f092b35ec5d9f8303	83	1	2019-02-02 05:26:39.609682	2019-02-02 05:26:39.609682
84	沉默的大多数	现在我想，与其在车技上下苦功，还不如把路修修	0	Location 2200-2200	13db915965037f60f4a18a91c1372593176c230171dfcdfaacb08fb6f3b42f64	84	1	2019-02-02 05:26:39.616507	2019-02-02 05:26:39.616507
85	沉默的大多数	老师们说，怎么做对是科学，怎么做好则是艺术；前者有判断真伪的法则，后者则没有；艺术的真谛就是要叫人感到好，甚至是完美无缺。传授科学知识就是告诉你这些法则，而艺术的修养是无法传授的，只能够潜移默化	0	Location 2455-2457	4b2c7e97e20f1ef59c8564b58b17bbb16b3122f29b0d8a750e193d76445a2514	85	1	2019-02-02 05:26:39.623853	2019-02-02 05:26:39.623853
86	嫌疑人X的献身（5冠王推理杰作，包揽直木奖、本格推理小说大奖和3大推理小说榜年度总冠军，东野圭吾称“这是我所能想到最纯粹的爱情、最好的诡计”）	我向来不主张做不必要的事。毕竟我将来要专攻物理，只要运用数学家提出的定理就行了，证明的工作交给你们。	0	Location 722-723	c122f9207e26e7a1a39b01da1262de86a17feac1fca33251e575d5e8337d717c	86	1	2019-02-02 05:26:39.630023	2019-02-02 05:26:39.630023
104	沉默的大多数	我现在用计算机写作，软件是我自己编的，机器坏了也不求人，都是自己鼓捣。这么干的确可以培养自豪感。	0	Location 5743-5744	ead50b4ec4c09564e5740e70b44c9446207c043bf7077ca829fb0466f81e7a51	104	1	2019-02-02 05:26:39.748929	2019-02-02 05:26:39.748929
87	嫌疑人X的献身（5冠王推理杰作，包揽直木奖、本格推理小说大奖和3大推理小说榜年度总冠军，东野圭吾称“这是我所能想到最纯粹的爱情、最好的诡计”）	可惜太多老师不愿回答这种单纯的疑问。不，是答不出，石神知道，他们也没真正理解数学，只是按照既定的教材照本宣科，只想着让学生拿到好分数。	0	Location 1849-1851	7f7acf367d97fccd59f4a06cc92367d180b45f0de8c1dc8554ba6d3ce3741e64	87	1	2019-02-02 05:26:39.636128	2019-02-02 05:26:39.636128
88	源氏物语	原来故事小说，虽然并非如实记载某一人的事迹，但不论善恶，都是世间真人真事。观之不足、听之不足，但觉此种情节不能笼闭在一人心中，必须传告后世之人，于是执笔写作。因此欲写一善人时，则专选其人之善事，而突出善的一方；在写恶的一方时，则又专选稀世少见的恶事，使两者互相对比	0	Location 7104-7107	d0d8f9f7d3ebe8e60ac59e7b1d65168b23bda160ec1ced0129a99ce99669c711	88	1	2019-02-02 05:26:39.641979	2019-02-02 05:26:39.641979
89	源氏物语	不但小说中如此，现世也有这样的人。这些女子自以为是，与人异趣，难道她不懂得随机应变么？人品高尚的父母悉心教养出来的女儿，只养成了一个天真烂漫的性格，此外不如人之处甚多，则旁人就要怀疑她的家庭教育，连她的父母也看不起，实甚遗憾。反之，女儿长得象模象样，适合她的身分，则父母教养有功，面目光采。又有些女子，幼时受旁人极口赞誉，而成人之后所作之事，所说之言，全无可观之处，这便是不足道的了。所以切不可让没见识的人赞誉你的女儿。	0	Location 7129-7133	51ba2e653dd00e521c26592155a87638fcfd61be71871a083f35e511007c0ccb	89	1	2019-02-02 05:26:39.646794	2019-02-02 05:26:39.646794
90	沉默的大多数	但不管怎么说，美国的左派人品都非常之好，这一点连“右”派也不得不承认。	0	Location 3683-3684	1ef179c83a66a600b650c056e185b5cbfd1265fa576910da0bbf2a9ce301c09b	90	1	2019-02-02 05:26:39.653396	2019-02-02 05:26:39.653396
91	沉默的大多数	青年的动人之处，就在于勇气，和他们的远大前程。	0	Location 3768-3769	00e85e4fdbbe5017d9e71fa896ca270198559b54855f704c8c99332303159c89	91	1	2019-02-02 05:26:39.658574	2019-02-02 05:26:39.658574
92	沉默的大多数	个人例外。拉小提琴的是个金发小伙子，穿件毛衣，一条宽松的裤子，简朴但异常整洁。他似是这三个人的头头，虽然专注于演奏，但也常看看同伴，给她们无声的鼓励。有一位金发姑娘在吹奏长笛，她穿一套花呢套裙，眼睛里有点笑意。还有一个东亚女孩坐着拉大提琴，乌黑的齐耳短发下一张白净的娃娃脸，穿着短短的裙子、白袜子和学生穿的黑皮鞋；她有点慌张，不敢看人，只敢看乐谱。三个人都不到二十岁，全都漂亮至极。至于他们的音乐，就如童声一样，是一种天籁。这世界上没有哪个音乐家会说他们演奏得不好。我猜这个故事会是这样的：他们三个是音乐学院的同学，头一天晚上，男孩说：敢不敢到歌剧院门前去演奏？金发女孩说：敢！有什么不敢的！至于那东亚女孩，我觉得她是我们的同胞。她有点害羞，答应了又反悔，反悔了又答应，最后终于被他们拉来了。除了我们之外，也有十几个人在听，但都远远地站着，恐怕会打扰他们。有时会有个老太太走近去放下一些钱，但他们看都不看，沉浸在音乐里。我坚信，这一幕是当日维也纳最美丽的风景。我看了以后有点嫉妒，因为他们太年轻了。青年的动人之处，就在于勇气，和他们的远大前程。	0	Location 3759-3769	df79edd8c0f87c0aff71cdd94d9b29343c14b9534a802f9d5efc3b1dbce3ba9f	92	1	2019-02-02 05:26:39.6637	2019-02-02 05:26:39.6637
93	沉默的大多数	但这一族的人数是越来越少了，将来也许会像恐龙一样灭绝掉。我问我哥儿们，现在干吗呢，他说坐在那里给人家操作软件包，气得我吼了起来：咱们这样的人应该做研究工作——谁给他打软件包？但是他说，人家给钱就得了，管它干什么	0	Location 4170-4173	593d518b78e473b13ed7fb03e0ef501a35c8a83fe2848462c59838e31fc6c0a3	93	1	2019-02-02 05:26:39.672254	2019-02-02 05:26:39.672254
94	演员自我修养	这结果真是让人纠结。我们本应该是在灵感激发之下进行创作，而只有潜意识能让我们产生灵感，我们只能通过意识来使用潜意识，而一旦使用了意识，潜意识又随之消亡	0	Location 167-168	8bbcd72fd72df06e9a6bd9f513c74252d9c7bb2c30cafff2d91c856f65d37ae5	94	1	2019-02-02 05:26:39.678506	2019-02-02 05:26:39.678506
95	演员自我修养	我说的‘关’门，是想让你把门关上，然后风就吹不进来，或者是隔壁房间的人就听不到我们所说的话。而你所做的只是把门关上，心里没想着为什么要把门关上，这样关门它很有可能又会被弹开，这不，你看，门真的又开了。	0	Location 539-541	2f90d965882c66838ba87d8b5b57464fe8d0500c7d6f9ffe3ba646272eb1d5d4	95	1	2019-02-02 05:26:39.684912	2019-02-02 05:26:39.684912
96	演员自我修养	吹毛求疵的批评会促成创作上更多的虚假，因为，被他们评头论足的演员会不由自主地放弃正确的表演道路，转而过分在意真实本身，最终会将真实夸大到虚假的地步。	0	Location 1678-1680	b38dc78a793038acdcc5ecc0c1ecac1f827a57ac7836cebe0e99209841361a69	96	1	2019-02-02 05:26:39.6896	2019-02-02 05:26:39.6896
97	演员自我修养	我问她当时在‘悲剧的静止’那几分钟她脑子里都在想些什么。她说，她在听到丈夫死讯的前几分钟正打算外出给丈夫买东西……但是丈夫却突然去世了，那她就应该做点其他的事情了。该做什么呢？想着自己正准备要做的事情，一瞬间一切都变了，过去和眼前，从以前生活的回忆到眼前的绝境，还有为未来的担忧，这一切都在脑海里出现。彻底的绝望让她失去了知觉。	0	Location 1768-1772	8ce51f649b72a6a7c44705012ec241b692040b229046e0d32c1b82ba9921bb28	97	1	2019-02-02 05:26:39.705036	2019-02-02 05:26:39.705036
98	演员自我修养	大家通常认为，导演运用舞台上的布景、灯光、音响效果和其他舞台道具的首要目的是为了给观众留下深刻印象。实际上完全不是这么回事。导演运用这些手段更多是为了演员的演出效果考虑的。我们是想尽办法从各个方面着手帮助演员将注意力放在舞台上面	0	Location 2340-2342	a99f4252e6e901ea22481b9151ff25bfb897e6e3c5be8d66a55009e649644c13	98	1	2019-02-02 05:26:39.711406	2019-02-02 05:26:39.711406
99	演员自我修养	我坚持主张你们不要跟想象的对象交流，而要跟活的对象交流，同时要在有丰富经验的人的督导下来进行交流	0	Location 2592-2593	f4d97212cae5a4364c239da73f50fa0f5460fcf51c823c3f709fda7ab15ee2a0	99	1	2019-02-02 05:26:39.717297	2019-02-02 05:26:39.717297
100	演员自我修养	我们排斥的只是由枯燥无趣的算计衍生出来的冰冷的、纯理性的表演类型。	0	Location 3206-3207	82cd1a25b143550279b226a44d7b8ea76c4ca10e224c39a40f44b8661e9ed338	100	1	2019-02-02 05:26:39.726118	2019-02-02 05:26:39.726118
101	沉默的大多数	做这样不可思议的事情的人都是英雄。而那些永远不肯或不能越出自己限度的人是平庸的人。	0	Location 5252-5253	a4ed2cb9358010357c764c54481be03153f187cf981013226c392618c51e501c	101	1	2019-02-02 05:26:39.731617	2019-02-02 05:26:39.731617
102	演员自我修养	观众们发现她失去了最重要的特质，也就是灵感的自然流露。取而代之的是，枯燥的诠释、自然主义的细节、形式主义的表演手法和其他类似的一些缺点	0	Location 3500-3501	ebdf8b21d4c46e5d9f95e8dfc1fc5e184e4768a89bc85e8768751c63c1854a67	102	1	2019-02-02 05:26:39.738073	2019-02-02 05:26:39.738073
105	哈姆莱特	因为一个人成长的过程，不仅是肌肉和体格的增强，而且随着身体的发展，精神和心灵也同时扩大。也许他现在爱你，他的真诚的意志是纯洁而不带欺诈的；可是你必须留心，他有这样高的地位，他的意志并不属于他自己，因为他自己也要被他的血统所支配；他不能像一般庶民一样为自己选择，因为他的决定足以影响到整个国家的安危，他是全身的首脑，他的选择必须得到各部分肢体的同意	0	Location 232-235	23aa849a60de9e62b3a637b5e599e4d2084ddf17d503e453fa4f95d57127f974	105	1	2019-02-02 05:26:39.754407	2019-02-02 05:26:39.754407
106	哈姆莱特	可是万一争端已起，就应该让对方知道你不是可以轻侮的。倾听每一个人的意见，可是只对极少数人发表你的意见；接受每一个人的批评，可是保留你自己的判断。尽你的财力购置贵重的衣服，可是不要炫新立异，必须富丽而不浮艳，因为服装往往可以表现人格；法国的名流要人，就是在这点上显得最高尚，与众不同。不要向人告贷，也不要借钱给人；因为债款放了出去，往往不但丢了本钱，而且还失去了朋友；向人告贷的结果，容易养成因循懒惰的习惯。尤其要紧的，你必须对你自己忠实；正像有了白昼才有黑夜一样，对自己忠实，才不会对别人欺诈	0	Location 249-254	bb1c21e4785b05af2453d38c993fef8eb56beb66846c726dc652c672e8563a38	106	1	2019-02-02 05:26:39.759711	2019-02-02 05:26:39.759711
107	哈姆莱特	不，他们还是跟从前一样努力；可是，殿下，他们的地位已经被一群羽毛未丰的黄口小儿占夺了去。这些娃娃们的嘶叫博得了台下疯狂的喝采，他们是目前流行的宠儿，他们的声势压倒了所谓普通的戏班，以至于许多腰佩长剑的上流顾客，都因为惧怕批评家鹅毛管的威力，而不敢到那边去。	0	Location 628-631	00daf49a3ca8ab97a153e5d0459cb5edb41d7e44b77080becd3d58ae1adf2c42	107	1	2019-02-02 05:26:39.76507	2019-02-02 05:26:39.76507
108	哈姆莱特	人们往往用至诚的外表和虔敬的行动，掩饰一颗魔鬼般的内心，这样的例子是太多了。	0	Location 814-814	815adb74c82d42a7c5357167f221a71eae8c4129e278e9d1c67e02214592cc77	108	1	2019-02-02 05:26:39.770243	2019-02-02 05:26:39.770243
109	哈姆莱特	说一句老实话，要是死的不是一位贵家女子，他们决不会按照基督徒的仪式把她下葬的。	0	Location 1613-1614	e3f841b9b9c2621cb7426a3597a34af5a70132d4d7f62f4fa586b0146f9d6c31	109	1	2019-02-02 05:26:39.77601	2019-02-02 05:26:39.77601
110	伯罗奔尼撒战争史	因为没有同等的军事力量，就不可能对共同利益作出同样的贡献，也不可能公平地商讨共同的利益。	0	Location 1438-1439	b5b28ee0d9e44c9e112865f6419d9726e748c3808eaa4ade87ca6452db29e0cc	110	1	2019-02-02 05:26:39.781197	2019-02-02 05:26:39.781197
111	源氏物语	源氏又说：“无论何种学问，用心钻研起来，便可知道任何才艺都无止境。能够永不自满，锐意进取，实乃难得之事。老实说，精通博学之人，在今世几同凤毛麟角。能够正确地学得某种学问之一端，其人就此满足了。	0	Location 9853-9855	d1d1208f2fe91769686cced7ba2dfb874c76332eeffa1baaab78c29dd5251e3a	111	1	2019-02-02 05:26:39.786665	2019-02-02 05:26:39.786665
112	源氏物语	回想自己从前写情书时，深恐落入他人之手，故即使要写此种细情，亦必略去隐事，措词暧昧。如此看来，一个人要能深思远虑，不是容易之事。”便连柏木的智力也看不起了。	0	Location 10218-10219	bfd5a1b664600d64341bd4163b48be0a4b8e10a1bd8cb4b28f09b635a1614eff	112	1	2019-02-02 05:26:39.791757	2019-02-02 05:26:39.791757
113	毛泽东选集	毛泽东在这里是借来比喻共产党人应当善于教育和启发农民，使农民自觉地去破除迷信和其他不良的风俗习惯，而不是不顾农民的觉悟程度，靠发号施令代替农民去破除。	0	Location 773-774	e7e0fbfd46c684d00f8bc2d146d95a09a14850aeed2f1a7969717bdf014741db	113	1	2019-02-02 05:26:39.797002	2019-02-02 05:26:39.797002
114	毛泽东选集	对敌军的宣传，最有效的方法是释放俘虏和医治伤兵。敌军的士兵和营、连、排长被我们俘虏过来，即对他们进行宣传工作，分为愿留愿去两种，愿去的即发路费释放。这样就把敌人所谓“共匪见人就杀”的欺骗，立即打破。杨池生的《九师旬刊》，对于我们的这种办法有“毒矣哉”的惊叹。红军士兵们对于所捉俘虏的抚慰和欢送，十分热烈，在每次“欢送新弟兄大会”上，俘虏兵演说也回报我们以热烈的感激。医治敌方伤兵，效力也很大	0	Location 1073-1077	fc20f02855065300f99e4b6f44c5fcf5f55a56703b8f4d137cd9ee5e5fa8dac8	114	1	2019-02-02 05:26:39.802266	2019-02-02 05:26:39.802266
115	失控（全新修订版）	生命的核心价值不在于它繁殖的不变性，而在于它繁殖的不稳定性。”生命的密钥在于略微失调地繁衍，而不是中规中矩地繁衍。这种几近坠落乃至混沌的运行状态确保了生命的增殖	0	Location 1910-1911	e9b4722a71fe6a19723fa8404c92bf4077efc86505c60b578cadd8f8dd2fb461	115	1	2019-02-02 05:26:39.80835	2019-02-02 05:26:39.80835
116	失控（全新修订版）	无论在自然界还是人工仿真界，通过将生物投入恶劣而变化多端的环境都能产生更多的多样性	0	Location 2477-2478	f8ed339026cbc65dfaf392ac60b2fcc749708ef8b58f5596949c9c9f8cc1dbf6	116	1	2019-02-02 05:26:39.824371	2019-02-02 05:26:39.824371
117	毛泽东选集	那些封建皇帝的城池宫殿还不坚固吗？群众一起来，一个个都倒了	0	Location 2035-2035	1dad36ff43b850a729af4624d768914feb71aea5d32a9b37b4be0497d421e961	117	1	2019-02-02 05:26:39.831146	2019-02-02 05:26:39.831146
118	乡土中国	亚普罗式的文化认定宇宙的安排有一个完善的秩序，这个秩序超于人力的创造，人不过是去接受它，安于其位，维持它；但是人连维持它的力量都没有，天堂遗失了，黄金时代过去了。这是西方古典的精神。现代的文化却是浮士德式的。他们把冲突看成存在的基础，生命是阻碍的克服；没有了阻碍，生命也就失去了意义。他们把前途看成无尽的创造过程，不断的变	0	Location 589-593	91af7e9928f0d2d79e375c63f4cabda000a42d1679449eee644e476a244bd98a	118	1	2019-02-02 05:26:39.837346	2019-02-02 05:26:39.837346
119	乡土中国	在这里是冷静的考虑，不是感情，于是理性支配着人们的活动——这一切是现代社会的特性，也正是乡土社会所缺的。	0	Location 985-986	a3bfaf891c8cd685bafd1654f98f9383109e4c6756ad8b3a4f0c99b1a5c16b8f	119	1	2019-02-02 05:26:39.843295	2019-02-02 05:26:39.843295
120	乡土中国	譬如驱鬼，实际上却是驱除了心理上的恐惧。鬼有没有是不紧要的，恐惧却得驱除	0	Location 1105-1106	a87807fee581c7d4d7fa43fa3f17fe6de6959cf4e65d2dfad91b07a65169f6dc	120	1	2019-02-02 05:26:39.852889	2019-02-02 05:26:39.852889
121	洛克菲勒留给儿子的38封信	每一次说不	0	Location 96-96	08860243d2281ed7291b73f32d03b7873cd3e8597aefec440a75742cd8a50b46	121	1	2019-02-02 05:26:39.859889	2019-02-02 05:26:39.859889
122	洛克菲勒留给儿子的38封信	每一次说不懂的机会，都会成为我们人生的转折点。	0	Location 96-96	a3e51ef39b151a7b95eafd0519f260cbc0c47420ee25514875cfde7123729ad1	122	1	2019-02-02 05:26:39.866825	2019-02-02 05:26:39.866825
123	呐喊	“假如一间铁屋子，是绝无窗户而万难破毁的，里面有许多熟睡的人们，不久都要闷死了，然而是从昏睡入死灭，并不感到就死的悲哀。现在你大嚷起来，惊起了较为清醒的几个人，使这不幸的少数者来受无可挽救的临终的苦楚，你倒以为对得起他们么？”	0	Location 53-55	6abf5197a6369711f4a3606e29cd5a411caea23d125dcc2835d00629e8ca1d18	123	1	2019-02-02 05:26:39.873069	2019-02-02 05:26:39.873069
124	呐喊	大意仿佛说，中国戏是大敲，大叫，大跳，使看客头昏脑眩，很不适于剧场，但若在野外散漫的所在，远远的看起来，也自有他的风致	0	Location 1143-1144	a133ba9377e76fe90504880b5f17df43a24ee8a17508d33dd1c4a669830d94f4	124	1	2019-02-02 05:26:39.878329	2019-02-02 05:26:39.878329
125	维特根斯坦传：天才之为责任（被罗素称为“天才人物的最完美范例”的维特根斯坦，这部传记可能是了他生平和思想的最佳方式）	根本上,问题不在于是否在所有情况下讲实话,而在于是否压倒一切地要求自己是真实的——是否应当不顾相反的压力坚持做自己。	0	Location 293-294	4ffd889486d331566db746568043dd073c09cd270965fce109d61d356132943c	125	1	2019-02-02 05:26:39.883302	2019-02-02 05:26:39.883302
126	维特根斯坦传：天才之为责任（被罗素称为“天才人物的最完美范例”的维特根斯坦，这部传记可能是了他生平和思想的最佳方式）	真实于自己是不容违背的责任。	0	Location 343-344	29c8d146f63dadf62f5c3bf09c2e84acd68a527693a3a32c2bcbaf66cf9147bb	126	1	2019-02-02 05:26:39.888511	2019-02-02 05:26:39.888511
127	维特根斯坦传：天才之为责任（被罗素称为“天才人物的最完美范例”的维特根斯坦，这部传记可能是了他生平和思想的最佳方式）	男人应该爱的不是女人,而是他自己的灵魂、他自身中的神性、“住在我胸中的上帝”。	0	Location 446-447	e0f82e46abab0d837ab4a7c075ab4d216466a3ce7993c3aa8ca11bbc24d5a004	127	1	2019-02-02 05:26:39.893409	2019-02-02 05:26:39.893409
128	现代日本史：从德川时代到21世纪	日本亦无法摆脱此种命运，它们把日本的一些本来只不过是陈年旧账的问题引爆成一场革命	0	Location 1134-1135	e43083cedd623ae8cfafd55c8a904fe4f2e411e3b96ba65d1f47698ba9638050	128	1	2019-02-02 05:26:39.898758	2019-02-02 05:26:39.898758
129	现代日本史：从德川时代到21世纪	欧洲各国的军事力量只是表面现象，经济力量才是真正的基础	0	Location 1629-1630	0cb9335e849e1faab59ca1ca66760f2f4203cc81d031432aec122877c08cd1a3	129	1	2019-02-02 05:26:39.904325	2019-02-02 05:26:39.904325
130	现代日本史：从德川时代到21世纪	然而当西化日深时，明治领导人开始真正欣赏西方各种事物及思想，了解到它们才是西方富强之所在	0	Location 1701-1702	e48ea04cd3c9ff10c3d7f446b87915195d28e104f7a706449911cdb104dae083	130	1	2019-02-02 05:26:39.909346	2019-02-02 05:26:39.909346
131	现代日本史：从德川时代到21世纪	高髻黑齿自古以来便被视为女子美丽的象征，直到德川时代仍如此，但在西方的批评及其掌控的主流价值观下，王室一直支持改革黑齿习惯，风气自此方逐渐改变。	0	Location 2585-2587	02cafdf96b67ffea64126034c79b41c60e3ba41ca39170e48df7f9ca3b1776d6	131	1	2019-02-02 05:26:39.914178	2019-02-02 05:26:39.914178
132	现代日本史：从德川时代到21世纪	有关年轻一代颓废的问题并不限于日本一地，其实它是全球现代性议题的一部分。当人类日益富裕时，我们应如何处理及共享财富？在今日时代里，生活愈来愈丰富，但人类的分割亦愈来愈深刻，什么样的社会价值及信念才能把人类结合在一起	0	Location 6014-6016	ad05dfd4173055721079854fa0ccfb0f462211071bf294dc406cebea176eb76d	132	1	2019-02-02 05:26:39.921476	2019-02-02 05:26:39.921476
133	现代日本史：从德川时代到21世纪	这种思维鼓励日本贸易代表在谈判时发表一些令人咋舌的言论，其中一位主张限制牛肉进口的代表说，由于日本人的小肠构造特别，故无法接受进口的牛肉；另一位代表则要维护国内运动器材产业，因此说日本冰雪有其独特性，故无法进口外国雪橇。	0	Location 6721-6724	ef30f80c30520fb171df2abafb2165fe15be491fc3a539b896011dccac071186	133	1	2019-02-02 05:26:39.928573	2019-02-02 05:26:39.928573
134	现代日本史：从德川时代到21世纪	不过厚生省的作风却令人质疑，也就是说官僚及医生为了保护日本国内医药供货商，增加其对外商的竞争力，结果却牺牲了社会大众的健康	0	Location 7367-7368	240a332f0c4ef63a473ab183094943f1d22ab935f46d03378e3b9e32e24eb2cf	134	1	2019-02-02 05:26:39.933644	2019-02-02 05:26:39.933644
135	社会契约论	人生来是自由的〔3〕，但却无处不身戴枷锁。自以为是其他一切的主人的人，反而比其他一切更是奴隶。	0	Location 220-222	8c3239cd719bc9dbe14aa840311c8d72c62a6883f6ec59a7bfff5e8fbca11449	135	1	2019-02-02 05:26:39.950192	2019-02-02 05:26:39.950192
136	社会契约论	在家庭中，父亲对子女的爱表现在他对子女的关心，从对子女的关心中得到乐趣；而在国家中，首领对人民没有这种父爱；他所关心的是如何统治人民，他以统治人民为乐	0	Location 237-239	025f9c809c5c2237bc0e9e9c4c66e1165b9d6c3fc082a7bcbd645beb8b90f726	136	1	2019-02-02 05:26:39.957848	2019-02-02 05:26:39.957848
137	社会契约论	造出了早先的奴隶，他们的懦弱使他们永远当奴隶。	0	Location 255-256	1dbd05da50ca4ed2c0e307d478462c3e2c17df20573ab3388f6ce9445bc435a6	137	1	2019-02-02 05:26:39.964676	2019-02-02 05:26:39.964676
138	社会契约论	那么，他们能从这种社会太平中得到什么呢？如果这种太平本身就是他们遭到的灾难之一，这种太平能给他们带来什么好处？监牢里的生活也很平静，能说在监牢里生活是很幸福的吗？被关在西克洛普〔22〕的洞穴中的希腊人，生活得也很平静，但他们的结局是：一个一个被吃掉	0	Location 293-296	99892e35f0b8c8634f876e7b5f5a2b5f77b909543a2a7e10fc9616d970ddf7f9	138	1	2019-02-02 05:26:39.972222	2019-02-02 05:26:39.972222
139	社会契约论	分歧固然是减少了，但结果却不是公意了。而且，只要这些小集团中有一个是强大到胜过所有的其他小集团，则你所得到的结果就不是小分歧的总和，而是一个唯一的分歧；这样一来，公意没有了，占上风的意见，是个别意见	0	Location 682-684	eeb8e1e3687fa77465e0f33a6d3e1748beacc3d9589955db60fab0e5513199fe	139	1	2019-02-02 05:26:39.978311	2019-02-02 05:26:39.978311
140	社会契约论	刑罚的频繁，表明政府的软弱和无能。没有任何一个坏人是我们无法使之在任何一件事情上都不能做出善行的。我们没有权利擅用死刑，不能借口杀一儆百而杀罪犯，只有在保存他就不可能不给人们带来危险的情况下，我们才能处死他	0	Location 760-762	dd36786af90638b134aca1ba308a85827f6bca4f7f3de51d72d37490054bfa22	140	1	2019-02-02 05:26:39.985655	2019-02-02 05:26:39.985655
141	社会契约论	人民总是希望自己幸福，但他们总是不知道如何才能得到幸福。公意永远是正确的，但引导公意的判断力并不总是明智的。	0	Location 807-808	205da011955d310b67c1593ebf8278dd3553cb3e4ffb10f336762387d7aad748	141	1	2019-02-02 05:26:39.992001	2019-02-02 05:26:39.992001
142	社会契约论	在国家始建之时，宗教是用来达到政治目的的工具	0	Location 870-870	778b12c03300fefeab7f17afa95e20fffb19d8c2ebf31b1baee2e816b69c45ec	142	1	2019-02-02 05:26:39.99682	2019-02-02 05:26:39.99682
143	社会契约论	民族和人一样，只是在他们青年时期是温驯的，到年岁稍长，便变得难以驾驭了。习惯一旦形成，偏见一旦扎根，若想把它们加以革除，那是很危险的而且是徒劳的，如同愚蠢的和缺乏勇气的病人一看见医生就发抖一样，人民甚至不愿意你为了消灭他们的缺点而和他们谈一下他们的缺点。	0	Location 877-880	6b7ca3a4006f36a747c56570385cc7464e49b70da09b504d2d1c0b33c15e45d8	143	1	2019-02-02 05:26:40.00172	2019-02-02 05:26:40.00172
144	社会契约论	俄罗斯人永远不可能成为真正开化的民族，因为他们开化的时间太早了。彼得〔33〕有模仿的天才，但他没有真正的天才；真正的天才是创造性的，是白手起家、从无到有的。在他所做的事情中，虽说有些是好的，但大多数都不合时宜。他知道他的人民是野蛮的，但他没有发现他的人民尚未成熟到可以开化的程度。在需要把他的人民磨砺成吃苦耐劳的民族时，他却想把他们培养成文质彬彬的人；在需要把他的人民培养成俄国人的时候，他却想先把他们培养成德国人或英国人。由于他试图使他的臣民相信他们已经达到了他们尚未达到的那种样子，反而妨碍了他们达到可能达到的样子。有一个法国教师就是这样培养他的学生的：他想使他的学生在孩童时候就显得聪明过人，结果反而使他一事无成	0	Location 892-899	bad5159bff490727cebbd8973742f14f5ba7a62ad923efd2ba4e4779568039e3	144	1	2019-02-02 05:26:40.007051	2019-02-02 05:26:40.007051
145	社会契约论	放弃自己的自由，就是放弃自己做人的资格	0	Location 1020-1020	0e4d903cdcd62e9c831eacf26d99c3b037982ce37edad8751243ddbb46fa2005	145	1	2019-02-02 05:26:40.011772	2019-02-02 05:26:40.011772
146	社会契约论	如果政府的职权是分掌在许多人的手里的话，那么，少数人迟早会独揽大权的，因为，仅仅是为了处理事务方便起见，他们自然而然地就会这样做的	0	Location 1251-1252	4dece3bc2ec5e46bf28340c507471f8881a25616c57002f5b91a2be70002819c	146	1	2019-02-02 05:26:40.016249	2019-02-02 05:26:40.016249
147	社会契约论	政治说教者枉自对国王们说什么人民的力量就是他们的力量，国王的最大利益是人民繁荣昌盛和力量强大；然而国王们非常清楚：这不是真的。因为，国王的个人利益，首先在于把人民弄得很软弱，很贫穷，永远不能抗拒国王	0	Location 1315-1317	2d6633735471cb8480c3377c46fe005589fab2fb13fe765523bfa6d8188d2e1c	147	1	2019-02-02 05:26:40.021012	2019-02-02 05:26:40.021012
148	社会契约论	在民主制下，人民的负担最轻；在贵族制下，负担就比较大了；而在君主制下，人民的负担是最重的。因此，君主制只适合于富国，贵族制适合于在财富和版图方面都适中的国家，而民主制则适合于又小又穷的国家	0	Location 1412-1414	c7fe00512ecf1432feebb25e68c41e2b33aec3342033ef09d9583bba8b6cb0e9	148	1	2019-02-02 05:26:40.027625	2019-02-02 05:26:40.027625
149	社会契约论	一旦为公众服务不再成为公民心目中的主要事情，一旦他们宁肯花钱雇人而不愿自己亲自花力气去服务，则国家便接近于毁灭了。	0	Location 1580-1581	58cc33e8fbe1458bed58ca8e894f5211842fb41a61157729bc49b479f90696ae	149	1	2019-02-02 05:26:40.033237	2019-02-02 05:26:40.033237
150	社会契约论	正直和朴实的人们正是由于他们的单纯，反而不容易受欺骗。诱惑和花言巧语休想引他们上钩，他们甚至精明到还不足以当傻瓜呢	0	Location 1879-1880	6dd17ff01faa88a74b885ee4e374cd4a8a800d9b183d19bf21f5f2da0afb4bf6	150	1	2019-02-02 05:26:40.038728	2019-02-02 05:26:40.038728
151	社会契约论	在罗马，独裁者的任期只有六个月；大多数的独裁者都是在任期未满之前就卸任的。如果任期规定得长的话，他们说不定还想再延长，例如十人会议就想把任期延长为一年。独裁者的时间只能用来应付需要选他当独裁者的那种紧急情况，而不能用来试图做其他的事情。	0	Location 2188-2191	8bbb43a80bb50e7c3f9f9ef43413b1752076248caa4420328da35bf2f1fbed83	151	1	2019-02-02 05:26:40.044247	2019-02-02 05:26:40.044247
152	社会契约论	公众的舆论是不能压服的，所以在为代表公众的舆论而设立的监察官制中，不能采取任何一丁点儿压制的办法。	0	Location 2210-2211	2c090abf9f41caa8db5011981dd5d0d3f98aa1157100ef61389f8a574afb19ec	152	1	2019-02-02 05:26:40.050703	2019-02-02 05:26:40.050703
153	社会契约论	罗马人把自己的神留给被征服者，就同他们把自己的法律留给被征服者是一样的。他们索取的唯一贡品，通常只是向罗马的卡皮托利山〔42〕上的朱庇特奉献一顶神冠	0	Location 2248-2250	b916bb734dbbb852cec36eaffd4af0ac053b2ac909488df86c0fdf84753e4b5b	153	1	2019-02-02 05:26:40.058337	2019-02-02 05:26:40.058337
154	社会契约论	在我们欧洲，英国的国王已经自封为教会的领袖，沙皇也照此办理了。不过，一采用了这个头衔，他们与教会的关系就会变得与其说是教会的主人，还不如说是教会的大臣；他们所得到的，与其说是改革教会的权利，还不如说是维护教会的权力。他们不是教会的立法者，而只不过是教会的君主。凡是在教士形成一个共同体的地方，*则教士就会成为自己的教区的主人和立法者	0	Location 2270-2273	a926cbb0971fddb8816519bdede5f8cea6a4c6798ef395d7cc663540ed577029	154	1	2019-02-02 05:26:40.075694	2019-02-02 05:26:40.075694
155	社会契约论	人之所以合群，是由于他的身体柔弱；我们之所以心爱人类，是由于我们有共同的苦难。如果我们不是人，我们对人类就没有任何责任了。对人的依赖，就是力量不足的表征；如果每一个人都不需要别人的帮助，我们根本就不想同别人联合了。	0	Location 2646-2648	643ab20d210c80195f185d43ecb9d4ef694a809ac3d78a4e4d577a6181a19494	155	1	2019-02-02 05:26:40.084166	2019-02-02 05:26:40.084166
156	社会契约论	我们之所以爱我们的同类，与其说是由于我们感到了他们的快乐，不如说是由于我们感到了他们的痛苦，因为在痛苦中，我们才能更好地看出我们天性的一致，看出他们对我们的爱的保证	0	Location 2649-2650	28c1320571ef800ea1cf1649d5d41fcaeae7e0da4338556fc02331f9bcaf4158	156	1	2019-02-02 05:26:40.091032	2019-02-02 05:26:40.091032
\.


--
-- Data for Name: collections; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.collections (id, clip_id, user_id, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: comments; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.comments (id, belongs_to, created_by, content, enabled, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: users; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.users (id, name, email, pwd, avatar, checked, created_at, updated_at) FROM stdin;
1	AnnatarHe	1@1.cn	bcb15f821479b4d5772bd0ca866c00ad5f926e3580720659cc80d39c9d09802a	https://avatars3.githubusercontent.com/u/8704175?v=4&s=460	t	2019-02-02 05:25:38.042757	2019-02-02 05:25:38.042757
\.


--
-- Data for Name: versions; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.versions (id, platform, version, info, url, created_at, updated_at) FROM stdin;
\.


--
-- Name: clippings_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.clippings_id_seq', 156, true);


--
-- Name: collections_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.collections_id_seq', 1, false);


--
-- Name: comments_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.comments_id_seq', 1, false);


--
-- Name: users_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.users_id_seq', 1, true);


--
-- Name: versions_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.versions_id_seq', 1, false);


--
-- Name: clippings clippings_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.clippings
    ADD CONSTRAINT clippings_pkey PRIMARY KEY (id);


--
-- Name: collections collections_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.collections
    ADD CONSTRAINT collections_pkey PRIMARY KEY (id);


--
-- Name: comments comments_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.comments
    ADD CONSTRAINT comments_pkey PRIMARY KEY (id);


--
-- Name: users users_email_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_email_key UNIQUE (email);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: versions versions_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.versions
    ADD CONSTRAINT versions_pkey PRIMARY KEY (id);


--
-- PostgreSQL database dump complete
--

--
-- PostgreSQL database dump
--

-- Dumped from database version 11.1 (Debian 11.1-3.pgdg90+1)
-- Dumped by pg_dump version 11.1 (Debian 11.1-3.pgdg90+1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET client_min_messages = warning;
SET row_security = off;

DROP DATABASE postgres;
--
-- Name: postgres; Type: DATABASE; Schema: -; Owner: postgres
--

CREATE DATABASE postgres WITH TEMPLATE = template0 ENCODING = 'UTF8' LC_COLLATE = 'en_US.utf8' LC_CTYPE = 'en_US.utf8';


ALTER DATABASE postgres OWNER TO postgres;

\connect postgres

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: DATABASE postgres; Type: COMMENT; Schema: -; Owner: postgres
--

COMMENT ON DATABASE postgres IS 'default administrative connection database';


--
-- PostgreSQL database dump complete
--

--
-- PostgreSQL database cluster dump complete
--

