\restrict dbmate

-- Dumped from database version 17.2 (Debian 17.2-1.pgdg120+1)
-- Dumped by pg_dump version 18.7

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

--
-- Name: flavor_arch; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.flavor_arch AS ENUM (
    'AMD64',
    'ARM64'
);


--
-- Name: image_state; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.image_state AS ENUM (
    'UPLOAD_PENDING',
    'CREATED',
    'ERROR',
    'DELETING'
);


--
-- Name: server_state; Type: TYPE; Schema: public; Owner: -
--

CREATE TYPE public.server_state AS ENUM (
    'PENDING',
    'CREATING',
    'RUNNING',
    'UPDATING',
    'DELETING',
    'ERROR'
);


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: cluster; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.cluster (
    id uuid NOT NULL,
    name character varying(256) DEFAULT ''::character varying NOT NULL,
    slots integer DEFAULT 0 NOT NULL,
    data_plane_address text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: flavor; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.flavor (
    id uuid NOT NULL,
    name character varying(256) DEFAULT ''::character varying NOT NULL,
    description text,
    memory character varying(64) NOT NULL,
    cpu real NOT NULL,
    arch public.flavor_arch NOT NULL,
    supervisor_image character varying(512) NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: image; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.image (
    id uuid NOT NULL,
    name character varying(256) DEFAULT ''::character varying NOT NULL,
    labels jsonb DEFAULT '{}'::jsonb NOT NULL,
    uploaded_at timestamp with time zone,
    pushed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    state public.image_state DEFAULT 'UPLOAD_PENDING'::public.image_state NOT NULL
);


--
-- Name: minigame_server; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.minigame_server (
    id uuid NOT NULL,
    name character varying(256) DEFAULT ''::character varying NOT NULL,
    state public.server_state DEFAULT 'PENDING'::public.server_state NOT NULL,
    labels jsonb DEFAULT '{}'::jsonb NOT NULL,
    address text,
    port integer,
    cluster_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    image_id uuid NOT NULL,
    flavor_id uuid NOT NULL
);


--
-- Name: schema_migrations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.schema_migrations (
    version character varying NOT NULL
);


--
-- Name: cluster cluster_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cluster
    ADD CONSTRAINT cluster_pkey PRIMARY KEY (id);


--
-- Name: flavor flavor_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.flavor
    ADD CONSTRAINT flavor_pkey PRIMARY KEY (id);


--
-- Name: image image_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.image
    ADD CONSTRAINT image_pkey PRIMARY KEY (id);


--
-- Name: schema_migrations schema_migrations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.schema_migrations
    ADD CONSTRAINT schema_migrations_pkey PRIMARY KEY (version);


--
-- Name: minigame_server server_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.minigame_server
    ADD CONSTRAINT server_pkey PRIMARY KEY (id);


--
-- Name: minigame_server minigame_server_flavor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.minigame_server
    ADD CONSTRAINT minigame_server_flavor_id_fkey FOREIGN KEY (flavor_id) REFERENCES public.flavor(id);


--
-- Name: minigame_server server_cluster_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.minigame_server
    ADD CONSTRAINT server_cluster_id_fkey FOREIGN KEY (cluster_id) REFERENCES public.cluster(id);


--
-- Name: minigame_server server_image_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.minigame_server
    ADD CONSTRAINT server_image_id_fkey FOREIGN KEY (image_id) REFERENCES public.image(id);


--
-- PostgreSQL database dump complete
--

\unrestrict dbmate


--
-- Dbmate schema migrations
--

INSERT INTO public.schema_migrations (version) VALUES
    ('20261031125720'),
    ('20261219125801'),
    ('20261220162311'),
    ('20261227141727'),
    ('20261231120000'),
    ('20261231130000'),
    ('20261231140000'),
    ('20261231150000'),
    ('20270101000000');
