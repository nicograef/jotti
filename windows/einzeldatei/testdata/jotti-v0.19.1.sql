--
-- PostgreSQL database dump
--

\restrict vnKPshZyzkDqFlFzOag9FB3XQeZ2bSrI0UQ0iyL4lhdZjFFydBnKHaIK6EdhIgJ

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

ALTER TABLE IF EXISTS ONLY public.zusatzdrucker_produkte DROP CONSTRAINT IF EXISTS zusatzdrucker_produkte_zusatzdrucker_id_fkey;
ALTER TABLE IF EXISTS ONLY public.zusatzdrucker_produkte DROP CONSTRAINT IF EXISTS zusatzdrucker_produkte_produkt_id_fkey;
ALTER TABLE IF EXISTS ONLY public.tse_signaturauftraege DROP CONSTRAINT IF EXISTS tse_signaturauftraege_event_id_fkey;
ALTER TABLE IF EXISTS ONLY public.tisch_sessions DROP CONSTRAINT IF EXISTS tisch_sessions_tisch_id_fkey;
ALTER TABLE IF EXISTS ONLY public.tisch_sessions DROP CONSTRAINT IF EXISTS tisch_sessions_last_event_id_fkey;
ALTER TABLE IF EXISTS ONLY public.tisch_sessions DROP CONSTRAINT IF EXISTS tisch_sessions_kassensitzung_nr_fkey;
ALTER TABLE IF EXISTS ONLY public.tisch_favoriten DROP CONSTRAINT IF EXISTS tisch_favoriten_user_id_fkey;
ALTER TABLE IF EXISTS ONLY public.tisch_favoriten DROP CONSTRAINT IF EXISTS tisch_favoriten_tisch_id_fkey;
ALTER TABLE IF EXISTS ONLY public.produkt_varianten DROP CONSTRAINT IF EXISTS produkt_varianten_produkt_id_fkey;
ALTER TABLE IF EXISTS ONLY public.produkt_varianten DROP CONSTRAINT IF EXISTS produkt_varianten_pfand_variante_id_fkey;
ALTER TABLE IF EXISTS ONLY public.kassenjournal DROP CONSTRAINT IF EXISTS kassenjournal_user_id_fkey;
ALTER TABLE IF EXISTS ONLY public.kassenjournal DROP CONSTRAINT IF EXISTS kassenjournal_kassensitzung_nr_fkey;
DROP TRIGGER IF EXISTS tse_stammdaten_je_tss_no_truncate ON public.tse_stammdaten_je_tss;
DROP TRIGGER IF EXISTS tse_stammdaten_je_tss_no_delete ON public.tse_stammdaten_je_tss;
DROP TRIGGER IF EXISTS kassenjournal_no_update ON public.kassenjournal;
DROP TRIGGER IF EXISTS kassenjournal_no_truncate ON public.kassenjournal;
DROP TRIGGER IF EXISTS kassenjournal_no_delete ON public.kassenjournal;
DROP TRIGGER IF EXISTS kassenidentitaet_no_update ON public.kassenidentitaet;
DROP TRIGGER IF EXISTS kassenidentitaet_no_truncate ON public.kassenidentitaet;
DROP TRIGGER IF EXISTS kassenidentitaet_no_insert ON public.kassenidentitaet;
DROP TRIGGER IF EXISTS kassenidentitaet_no_delete ON public.kassenidentitaet;
DROP INDEX IF EXISTS public.idx_zusatzdrucker_produkte_zusatzdrucker_id;
DROP INDEX IF EXISTS public.idx_users_username;
DROP INDEX IF EXISTS public.idx_users_status;
DROP INDEX IF EXISTS public.idx_tse_stoerungen_aktiv;
DROP INDEX IF EXISTS public.idx_tse_signaturauftraege_status_id;
DROP INDEX IF EXISTS public.idx_tse_signaturauftraege_erledigt_am;
DROP INDEX IF EXISTS public.idx_tische_status;
DROP INDEX IF EXISTS public.idx_tische_name_active;
DROP INDEX IF EXISTS public.idx_tisch_sessions_kassensitzung_nr;
DROP INDEX IF EXISTS public.idx_produkte_status;
DROP INDEX IF EXISTS public.idx_produkte_name_active;
DROP INDEX IF EXISTS public.idx_produkt_varianten_status;
DROP INDEX IF EXISTS public.idx_produkt_varianten_produkt_id;
DROP INDEX IF EXISTS public.idx_kassensitzungen_eine_aktiv;
DROP INDEX IF EXISTS public.idx_kassenjournal_verkauf_id_v2;
DROP INDEX IF EXISTS public.idx_kassenjournal_verkauf_id;
DROP INDEX IF EXISTS public.idx_kassenjournal_user_id;
DROP INDEX IF EXISTS public.idx_kassenjournal_type_timestamp;
DROP INDEX IF EXISTS public.idx_kassenjournal_subject_type;
DROP INDEX IF EXISTS public.idx_kassenjournal_rueckgabe_id;
DROP INDEX IF EXISTS public.idx_kassenjournal_pfand_stornierung_id;
DROP INDEX IF EXISTS public.idx_kassenjournal_kassensitzung_nr;
DROP INDEX IF EXISTS public.idx_kassenjournal_geldtransit_id;
DROP INDEX IF EXISTS public.idx_kassenjournal_bon_id;
DROP INDEX IF EXISTS public.idx_kassenjournal_bestellung_id;
DROP INDEX IF EXISTS public.idx_druckauftraege_status_id;
ALTER TABLE IF EXISTS ONLY public.zusatzdrucker_produkte DROP CONSTRAINT IF EXISTS zusatzdrucker_produkte_pkey;
ALTER TABLE IF EXISTS ONLY public.zusatzdrucker DROP CONSTRAINT IF EXISTS zusatzdrucker_pkey;
ALTER TABLE IF EXISTS ONLY public.users DROP CONSTRAINT IF EXISTS users_pkey;
ALTER TABLE IF EXISTS ONLY public.tse_stoerungen DROP CONSTRAINT IF EXISTS tse_stoerungen_pkey;
ALTER TABLE IF EXISTS ONLY public.tse_stammdaten DROP CONSTRAINT IF EXISTS tse_stammdaten_pkey;
ALTER TABLE IF EXISTS ONLY public.tse_stammdaten_je_tss DROP CONSTRAINT IF EXISTS tse_stammdaten_je_tss_pkey;
ALTER TABLE IF EXISTS ONLY public.tse_signaturauftraege DROP CONSTRAINT IF EXISTS tse_signaturauftraege_tx_id_key;
ALTER TABLE IF EXISTS ONLY public.tse_signaturauftraege DROP CONSTRAINT IF EXISTS tse_signaturauftraege_pkey;
ALTER TABLE IF EXISTS ONLY public.tse_signaturauftraege DROP CONSTRAINT IF EXISTS tse_signaturauftraege_event_id_key;
ALTER TABLE IF EXISTS ONLY public.tse_konfiguration DROP CONSTRAINT IF EXISTS tse_konfiguration_pkey;
ALTER TABLE IF EXISTS ONLY public.tische DROP CONSTRAINT IF EXISTS tische_pkey;
ALTER TABLE IF EXISTS ONLY public.tisch_sessions DROP CONSTRAINT IF EXISTS tisch_sessions_pkey;
ALTER TABLE IF EXISTS ONLY public.tisch_favoriten DROP CONSTRAINT IF EXISTS tisch_favoriten_pkey;
ALTER TABLE IF EXISTS ONLY public.schema_migrations DROP CONSTRAINT IF EXISTS schema_migrations_pkey;
ALTER TABLE IF EXISTS ONLY public.produkte DROP CONSTRAINT IF EXISTS produkte_pkey;
ALTER TABLE IF EXISTS ONLY public.produkt_varianten DROP CONSTRAINT IF EXISTS produkt_varianten_pkey;
ALTER TABLE IF EXISTS ONLY public.kassensitzungen DROP CONSTRAINT IF EXISTS kassensitzungen_pkey;
ALTER TABLE IF EXISTS ONLY public.kassenjournal DROP CONSTRAINT IF EXISTS kassenjournal_subject_version_key;
ALTER TABLE IF EXISTS ONLY public.kassenjournal DROP CONSTRAINT IF EXISTS kassenjournal_pkey;
ALTER TABLE IF EXISTS ONLY public.kassenidentitaet DROP CONSTRAINT IF EXISTS kassenidentitaet_pkey;
ALTER TABLE IF EXISTS ONLY public.druckstationen DROP CONSTRAINT IF EXISTS druckstationen_pkey;
ALTER TABLE IF EXISTS ONLY public.druckauftraege DROP CONSTRAINT IF EXISTS druckauftraege_pkey;
ALTER TABLE IF EXISTS ONLY public.betreiber DROP CONSTRAINT IF EXISTS betreiber_pkey;
DROP TABLE IF EXISTS public.zusatzdrucker_produkte;
DROP TABLE IF EXISTS public.zusatzdrucker;
DROP TABLE IF EXISTS public.users;
DROP TABLE IF EXISTS public.tse_stoerungen;
DROP TABLE IF EXISTS public.tse_stammdaten_je_tss;
DROP TABLE IF EXISTS public.tse_stammdaten;
DROP TABLE IF EXISTS public.tse_signaturauftraege;
DROP TABLE IF EXISTS public.tse_konfiguration;
DROP TABLE IF EXISTS public.tische;
DROP TABLE IF EXISTS public.tisch_sessions;
DROP TABLE IF EXISTS public.tisch_favoriten;
DROP TABLE IF EXISTS public.schema_migrations;
DROP TABLE IF EXISTS public.produkte;
DROP VIEW IF EXISTS public.produkt_varianten_json;
DROP TABLE IF EXISTS public.produkt_varianten;
DROP TABLE IF EXISTS public.kassensitzungen;
DROP TABLE IF EXISTS public.kassenjournal;
DROP TABLE IF EXISTS public.kassenidentitaet;
DROP TABLE IF EXISTS public.druckstationen;
DROP TABLE IF EXISTS public.druckauftraege;
DROP TABLE IF EXISTS public.betreiber;
DROP FUNCTION IF EXISTS public.prevent_table_mutation();
DROP FUNCTION IF EXISTS public.kj_extract_zahlung_cents(type text, data jsonb);
DROP FUNCTION IF EXISTS public.kj_extract_umsatz_pro_steuersatz(type text, data jsonb);
DROP FUNCTION IF EXISTS public.kj_extract_stornierung_cents(type text, data jsonb);
DROP FUNCTION IF EXISTS public.kj_extract_pfandrueckgabe_storno_cents(type text, data jsonb);
DROP FUNCTION IF EXISTS public.kj_extract_pfandrueckgabe_cents(type text, data jsonb);
DROP FUNCTION IF EXISTS public.kj_extract_korrektur_cents(type text, data jsonb);
DROP FUNCTION IF EXISTS public.kj_extract_geldtransit_cents(type text, data jsonb);
DROP FUNCTION IF EXISTS public.kj_extract_eroeffnung_cents(type text, data jsonb);
DROP FUNCTION IF EXISTS public.kj_extract_direktverkauf_storno_cents(type text, data jsonb);
DROP FUNCTION IF EXISTS public.kj_extract_direktverkauf_cents(type text, data jsonb);
DROP FUNCTION IF EXISTS public.kj_extract_differenz_cents(type text, data jsonb);
DROP FUNCTION IF EXISTS public.kj_extract_bestellung_cents(type text, data jsonb);
DROP TYPE IF EXISTS public.userrole;
DROP TYPE IF EXISTS public.steuersatz;
DROP TYPE IF EXISTS public.produktkategorie;
DROP TYPE IF EXISTS public.entitystatus;
DROP TYPE IF EXISTS public.druckstationkategorie;
--
-- Name: druckstationkategorie; Type: TYPE; Schema: public; Owner: admin
--

CREATE TYPE public.druckstationkategorie AS ENUM (
    'essen',
    'getraenk',
    'sonstiges',
    'kassenbeleg',
    'abholbon'
);


ALTER TYPE public.druckstationkategorie OWNER TO admin;

--
-- Name: entitystatus; Type: TYPE; Schema: public; Owner: admin
--

CREATE TYPE public.entitystatus AS ENUM (
    'active',
    'inactive',
    'deleted'
);


ALTER TYPE public.entitystatus OWNER TO admin;

--
-- Name: produktkategorie; Type: TYPE; Schema: public; Owner: admin
--

CREATE TYPE public.produktkategorie AS ENUM (
    'essen',
    'getraenk',
    'sonstiges'
);


ALTER TYPE public.produktkategorie OWNER TO admin;

--
-- Name: steuersatz; Type: TYPE; Schema: public; Owner: admin
--

CREATE TYPE public.steuersatz AS ENUM (
    'regel',
    'ermaessigt',
    'befreit',
    'kombi'
);


ALTER TYPE public.steuersatz OWNER TO admin;

--
-- Name: userrole; Type: TYPE; Schema: public; Owner: admin
--

CREATE TYPE public.userrole AS ENUM (
    'admin',
    'serviceleitung',
    'service'
);


ALTER TYPE public.userrole OWNER TO admin;

--
-- Name: kj_extract_bestellung_cents(text, jsonb); Type: FUNCTION; Schema: public; Owner: admin
--

CREATE FUNCTION public.kj_extract_bestellung_cents(type text, data jsonb) RETURNS integer
    LANGUAGE sql IMMUTABLE
    AS $$
    SELECT CASE WHEN type = 'bestellung-aufgenommen:v1' THEN (data->>'gesamtPreisCents')::int END
$$;


ALTER FUNCTION public.kj_extract_bestellung_cents(type text, data jsonb) OWNER TO admin;

--
-- Name: kj_extract_differenz_cents(text, jsonb); Type: FUNCTION; Schema: public; Owner: admin
--

CREATE FUNCTION public.kj_extract_differenz_cents(type text, data jsonb) RETURNS integer
    LANGUAGE sql IMMUTABLE
    AS $$
    SELECT CASE WHEN type = 'differenz-soll-ist-gebucht:v1' THEN (data->>'betragCents')::int END
$$;


ALTER FUNCTION public.kj_extract_differenz_cents(type text, data jsonb) OWNER TO admin;

--
-- Name: kj_extract_direktverkauf_cents(text, jsonb); Type: FUNCTION; Schema: public; Owner: admin
--

CREATE FUNCTION public.kj_extract_direktverkauf_cents(type text, data jsonb) RETURNS integer
    LANGUAGE sql IMMUTABLE
    AS $$
    SELECT CASE WHEN type IN ('direktverkauf-getaetigt:v1', 'direktverkauf-getaetigt:v2') THEN (data->>'gesamtbetragCents')::int END
$$;


ALTER FUNCTION public.kj_extract_direktverkauf_cents(type text, data jsonb) OWNER TO admin;

--
-- Name: kj_extract_direktverkauf_storno_cents(text, jsonb); Type: FUNCTION; Schema: public; Owner: admin
--

CREATE FUNCTION public.kj_extract_direktverkauf_storno_cents(type text, data jsonb) RETURNS integer
    LANGUAGE sql IMMUTABLE
    AS $$
    SELECT CASE WHEN type = 'direktverkauf-storniert:v1' THEN (data->>'gesamtStornierungCents')::int END
$$;


ALTER FUNCTION public.kj_extract_direktverkauf_storno_cents(type text, data jsonb) OWNER TO admin;

--
-- Name: kj_extract_eroeffnung_cents(text, jsonb); Type: FUNCTION; Schema: public; Owner: admin
--

CREATE FUNCTION public.kj_extract_eroeffnung_cents(type text, data jsonb) RETURNS integer
    LANGUAGE sql IMMUTABLE
    AS $$
    SELECT CASE WHEN type = 'kassensitzung-eroeffnet:v1' THEN (data->>'betragCents')::int END
$$;


ALTER FUNCTION public.kj_extract_eroeffnung_cents(type text, data jsonb) OWNER TO admin;

--
-- Name: kj_extract_geldtransit_cents(text, jsonb); Type: FUNCTION; Schema: public; Owner: admin
--

CREATE FUNCTION public.kj_extract_geldtransit_cents(type text, data jsonb) RETURNS integer
    LANGUAGE sql IMMUTABLE
    AS $$
    SELECT CASE
        WHEN type = 'geldtransit-gebucht:v1' AND data->>'richtung' = 'einlage' THEN (data->>'betragCents')::int
        WHEN type = 'geldtransit-gebucht:v1' AND data->>'richtung' = 'entnahme' THEN -(data->>'betragCents')::int
    END
$$;


ALTER FUNCTION public.kj_extract_geldtransit_cents(type text, data jsonb) OWNER TO admin;

--
-- Name: kj_extract_korrektur_cents(text, jsonb); Type: FUNCTION; Schema: public; Owner: admin
--

CREATE FUNCTION public.kj_extract_korrektur_cents(type text, data jsonb) RETURNS integer
    LANGUAGE sql IMMUTABLE
    AS $$
    SELECT CASE WHEN type = 'bestellung-korrigiert:v1' THEN (data->>'gesamtCents')::int END
$$;


ALTER FUNCTION public.kj_extract_korrektur_cents(type text, data jsonb) OWNER TO admin;

--
-- Name: kj_extract_pfandrueckgabe_cents(text, jsonb); Type: FUNCTION; Schema: public; Owner: admin
--

CREATE FUNCTION public.kj_extract_pfandrueckgabe_cents(type text, data jsonb) RETURNS integer
    LANGUAGE sql IMMUTABLE
    AS $$
    SELECT CASE WHEN type = 'pfand-zurueckgegeben:v1' THEN (data->>'gesamtbetragCents')::int END
$$;


ALTER FUNCTION public.kj_extract_pfandrueckgabe_cents(type text, data jsonb) OWNER TO admin;

--
-- Name: kj_extract_pfandrueckgabe_storno_cents(text, jsonb); Type: FUNCTION; Schema: public; Owner: admin
--

CREATE FUNCTION public.kj_extract_pfandrueckgabe_storno_cents(type text, data jsonb) RETURNS integer
    LANGUAGE sql IMMUTABLE
    AS $$
    SELECT CASE WHEN type = 'pfandrueckgabe-storniert:v1' THEN (data->>'gesamtStornierungCents')::int END
$$;


ALTER FUNCTION public.kj_extract_pfandrueckgabe_storno_cents(type text, data jsonb) OWNER TO admin;

--
-- Name: kj_extract_stornierung_cents(text, jsonb); Type: FUNCTION; Schema: public; Owner: admin
--

CREATE FUNCTION public.kj_extract_stornierung_cents(type text, data jsonb) RETURNS integer
    LANGUAGE sql IMMUTABLE
    AS $$
    SELECT CASE WHEN type = 'stornierung-erteilt:v1' THEN (data->>'gesamtStornierungCents')::int END
$$;


ALTER FUNCTION public.kj_extract_stornierung_cents(type text, data jsonb) OWNER TO admin;

--
-- Name: kj_extract_umsatz_pro_steuersatz(text, jsonb); Type: FUNCTION; Schema: public; Owner: admin
--

CREATE FUNCTION public.kj_extract_umsatz_pro_steuersatz(type text, data jsonb) RETURNS TABLE(steuersatz public.steuersatz, brutto_cents integer)
    LANGUAGE sql IMMUTABLE
    AS $$
    SELECT
        (position->>'steuersatz')::Steuersatz AS steuersatz,
        ((position->>'einzelpreisCents')::int * (position->>'menge')::int)
            * CASE WHEN type IN ('direktverkauf-storniert:v1', 'stornierung-erteilt:v1', 'pfand-zurueckgegeben:v1') THEN -1 ELSE 1 END AS brutto_cents
    FROM jsonb_array_elements(data->'positionen') AS position
    WHERE type IN ('zahlung-kassiert:v1', 'zahlung-kassiert:v2', 'direktverkauf-getaetigt:v1', 'direktverkauf-getaetigt:v2', 'direktverkauf-storniert:v1', 'stornierung-erteilt:v1', 'pfand-zurueckgegeben:v1', 'pfandrueckgabe-storniert:v1')
$$;


ALTER FUNCTION public.kj_extract_umsatz_pro_steuersatz(type text, data jsonb) OWNER TO admin;

--
-- Name: kj_extract_zahlung_cents(text, jsonb); Type: FUNCTION; Schema: public; Owner: admin
--

CREATE FUNCTION public.kj_extract_zahlung_cents(type text, data jsonb) RETURNS integer
    LANGUAGE sql IMMUTABLE
    AS $$
    SELECT CASE WHEN type IN ('zahlung-kassiert:v1', 'zahlung-kassiert:v2') THEN (data->>'gesamtZahlungCents')::int END
$$;


ALTER FUNCTION public.kj_extract_zahlung_cents(type text, data jsonb) OWNER TO admin;

--
-- Name: prevent_table_mutation(); Type: FUNCTION; Schema: public; Owner: admin
--

CREATE FUNCTION public.prevent_table_mutation() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    RAISE EXCEPTION 'table % is write-protected: % not allowed', TG_TABLE_NAME, TG_OP;
END;
$$;


ALTER FUNCTION public.prevent_table_mutation() OWNER TO admin;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: betreiber; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.betreiber (
    id integer DEFAULT 1 NOT NULL,
    vereinsname text NOT NULL,
    strasse text NOT NULL,
    plz text NOT NULL,
    ort text NOT NULL,
    steuernummer text,
    ust_id text,
    updated_at timestamp with time zone NOT NULL,
    elster_gemeldet_am date,
    CONSTRAINT betreiber_id_check CHECK ((id = 1))
);


ALTER TABLE public.betreiber OWNER TO admin;

--
-- Name: TABLE betreiber; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.betreiber IS 'Betreiber-Stammdaten (Singleton). Pflichtfeld vor erster Kassensitzung.';


--
-- Name: COLUMN betreiber.vereinsname; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.betreiber.vereinsname IS 'Name des Vereins / Betreibers';


--
-- Name: COLUMN betreiber.strasse; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.betreiber.strasse IS 'Straße und Hausnummer';


--
-- Name: COLUMN betreiber.plz; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.betreiber.plz IS 'Postleitzahl';


--
-- Name: COLUMN betreiber.ort; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.betreiber.ort IS 'Ort';


--
-- Name: COLUMN betreiber.steuernummer; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.betreiber.steuernummer IS 'Steuernummer (optional)';


--
-- Name: COLUMN betreiber.ust_id; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.betreiber.ust_id IS 'USt-ID (optional)';


--
-- Name: COLUMN betreiber.updated_at; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.betreiber.updated_at IS 'Letzte Änderung (UTC)';


--
-- Name: COLUMN betreiber.elster_gemeldet_am; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.betreiber.elster_gemeldet_am IS 'Datum der ELSTER-Kassenmeldung (§ 146a Abs. 4 AO); NULL = noch nicht gemeldet.';


--
-- Name: druckauftraege; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.druckauftraege (
    id integer NOT NULL,
    ziel_ip text NOT NULL,
    payload text NOT NULL,
    status text NOT NULL,
    bon_art text NOT NULL,
    referenz text NOT NULL,
    versuche integer DEFAULT 0 NOT NULL,
    letzter_fehler text,
    erstellt_am timestamp with time zone NOT NULL,
    gedruckt_am timestamp with time zone,
    naechster_versuch_ab timestamp with time zone,
    CONSTRAINT druckauftraege_bon_art_check CHECK ((bon_art = ANY (ARRAY['arbeitsbon'::text, 'kassenbeleg'::text, 'testbon'::text]))),
    CONSTRAINT druckauftraege_status_check CHECK ((status = ANY (ARRAY['offen'::text, 'gedruckt'::text, 'fehlgeschlagen'::text, 'verworfen'::text])))
);


ALTER TABLE public.druckauftraege OWNER TO admin;

--
-- Name: TABLE druckauftraege; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.druckauftraege IS 'Technische Outbox-Warteschlange fuer Druckjobs (Arbeitsbon und Kassenbeleg).';


--
-- Name: COLUMN druckauftraege.payload; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.druckauftraege.payload IS 'Base64-kodierter ESC/POS-Byte-String.';


--
-- Name: COLUMN druckauftraege.status; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.druckauftraege.status IS 'Druckstatus: offen -> gedruckt | fehlgeschlagen (nach 6 Fehlversuchen) -> verworfen oder zurueck auf offen.';


--
-- Name: COLUMN druckauftraege.referenz; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.druckauftraege.referenz IS 'Fachliche Referenz (z. B. Event- oder Zahlung-ID) fuer Nachvollziehbarkeit.';


--
-- Name: COLUMN druckauftraege.versuche; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.druckauftraege.versuche IS 'Anzahl gemeldeter Fehlversuche; ab 6 wird der Auftrag fehlgeschlagen.';


--
-- Name: COLUMN druckauftraege.letzter_fehler; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.druckauftraege.letzter_fehler IS 'Fehlertext des letzten Fehlversuchs (NULL solange kein Fehler gemeldet wurde).';


--
-- Name: COLUMN druckauftraege.naechster_versuch_ab; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.druckauftraege.naechster_versuch_ab IS 'Fruehester Zeitpunkt des naechsten Zustellversuchs (Backoff-Nachdruck). NULL = sofort faellig; wird nach jedem Fehlversuch auf NOW() + Backoff-Wartezeit gesetzt.';


--
-- Name: druckauftraege_id_seq; Type: SEQUENCE; Schema: public; Owner: admin
--

ALTER TABLE public.druckauftraege ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.druckauftraege_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: druckstationen; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.druckstationen (
    kategorie public.druckstationkategorie NOT NULL,
    drucker_ip text NOT NULL,
    bonmodus text,
    updated_at timestamp with time zone NOT NULL,
    CONSTRAINT druckstationen_check CHECK ((((kategorie = 'abholbon'::public.druckstationkategorie) AND (bonmodus = ANY (ARRAY['pro_position'::text, 'pro_bestellung'::text, 'pro_stueck'::text, 'kein_bon'::text]))) OR ((kategorie = ANY (ARRAY['essen'::public.druckstationkategorie, 'getraenk'::public.druckstationkategorie, 'sonstiges'::public.druckstationkategorie])) AND (bonmodus = ANY (ARRAY['pro_position'::text, 'pro_bestellung'::text]))) OR ((kategorie = 'kassenbeleg'::public.druckstationkategorie) AND (bonmodus IS NULL))))
);


ALTER TABLE public.druckstationen OWNER TO admin;

--
-- Name: TABLE druckstationen; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.druckstationen IS 'Drucker-IP und (außer für Kassenbeleg) Bonmodus je Druckstation für den Bondruck.';


--
-- Name: COLUMN druckstationen.drucker_ip; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.druckstationen.drucker_ip IS 'IPv4-Adresse des Bondruckers (leer = kein Drucker konfiguriert)';


--
-- Name: COLUMN druckstationen.bonmodus; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.druckstationen.bonmodus IS 'Bonmodus: pro_position (1 Bon pro Position) oder pro_bestellung (1 Sammelbon) für essen/getraenk/sonstiges/abholbon; nur für abholbon zusätzlich pro_stueck (1 Bon je Einheit) und kein_bon (Direktverkauf druckt keinen Bon); NULL für kassenbeleg.';


--
-- Name: kassenidentitaet; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.kassenidentitaet (
    id integer DEFAULT 1 NOT NULL,
    seriennummer uuid NOT NULL,
    angelegt_am timestamp with time zone NOT NULL,
    CONSTRAINT kassenidentitaet_id_check CHECK ((id = 1))
);


ALTER TABLE public.kassenidentitaet OWNER TO admin;

--
-- Name: TABLE kassenidentitaet; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.kassenidentitaet IS 'Kassenidentität (Singleton). Einmalig bei der DB-Migration eingebrannt, danach read-only (insert-once).';


--
-- Name: COLUMN kassenidentitaet.seriennummer; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.kassenidentitaet.seriennummer IS 'UUID-v4 Seriennummer der Kasse — nie überschreiben';


--
-- Name: COLUMN kassenidentitaet.angelegt_am; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.kassenidentitaet.angelegt_am IS 'Zeitpunkt der ersten Inbetriebnahme (UTC)';


--
-- Name: kassenjournal; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.kassenjournal (
    id integer NOT NULL,
    user_id integer NOT NULL,
    user_name text NOT NULL,
    type text NOT NULL,
    subject text NOT NULL,
    version integer NOT NULL,
    "timestamp" timestamp with time zone NOT NULL,
    data jsonb NOT NULL,
    kassensitzung_nr integer NOT NULL
);


ALTER TABLE public.kassenjournal OWNER TO admin;

--
-- Name: TABLE kassenjournal; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.kassenjournal IS 'Append-only Kassenjournal (Event Store) for all kasse operations (event-sourcing)';


--
-- Name: COLUMN kassenjournal.user_id; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.kassenjournal.user_id IS 'Actor who triggered the event';


--
-- Name: COLUMN kassenjournal.user_name; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.kassenjournal.user_name IS 'Username of the actor at the time of the event (frozen; DSFinV-K BEDIENER_NAME)';


--
-- Name: COLUMN kassenjournal.type; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.kassenjournal.type IS 'Event type identifier, e.g., bestellung-aufgenommen:v1';


--
-- Name: COLUMN kassenjournal.subject; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.kassenjournal.subject IS 'Aggregate key, e.g. "kassensitzung-1/tisch-42" for a tisch session, "kassensitzung-1" for a kassensitzung';


--
-- Name: COLUMN kassenjournal.version; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.kassenjournal.version IS 'Optimistic concurrency version per subject (monotonically increasing)';


--
-- Name: COLUMN kassenjournal."timestamp"; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.kassenjournal."timestamp" IS 'Event time (UTC)';


--
-- Name: COLUMN kassenjournal.data; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.kassenjournal.data IS 'Event data (jsonb), versioned by type';


--
-- Name: COLUMN kassenjournal.kassensitzung_nr; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.kassenjournal.kassensitzung_nr IS 'Kassensitzung number (z_nr) this event belongs to';


--
-- Name: kassenjournal_id_seq; Type: SEQUENCE; Schema: public; Owner: admin
--

ALTER TABLE public.kassenjournal ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.kassenjournal_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: kassensitzungen; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.kassensitzungen (
    z_nr integer NOT NULL,
    datum date NOT NULL,
    bezeichnung text NOT NULL,
    status text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    CONSTRAINT kassensitzungen_status_check CHECK ((status = ANY (ARRAY['offen'::text, 'wird_abgeschlossen'::text, 'abgeschlossen'::text])))
);


ALTER TABLE public.kassensitzungen OWNER TO admin;

--
-- Name: TABLE kassensitzungen; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.kassensitzungen IS 'CRUD entity for Kassensitzung lifecycle. Each row represents one Kassensitzung (one Betriebstag). The z_nr is the DSFinV-K Z_NR: strictly ascending via identity sequence; failed inserts may leave gaps.';


--
-- Name: COLUMN kassensitzungen.z_nr; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.kassensitzungen.z_nr IS 'Fortlaufende Kassensitzungsnummer (Z_NR), DSFinV-K-Pflichtfeld';


--
-- Name: COLUMN kassensitzungen.datum; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.kassensitzungen.datum IS 'Betriebstag der Kassensitzung';


--
-- Name: COLUMN kassensitzungen.bezeichnung; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.kassensitzungen.bezeichnung IS 'Bezeichnung (z.B. "Sommerfest Tag 1")';


--
-- Name: COLUMN kassensitzungen.status; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.kassensitzungen.status IS 'Kassensitzung-Status: offen, wird_abgeschlossen (transienter Abschluss-Zwischenstatus) oder abgeschlossen';


--
-- Name: COLUMN kassensitzungen.created_at; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.kassensitzungen.created_at IS 'Creation timestamp (UTC)';


--
-- Name: COLUMN kassensitzungen.updated_at; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.kassensitzungen.updated_at IS 'Last modification timestamp (UTC)';


--
-- Name: kassensitzungen_z_nr_seq; Type: SEQUENCE; Schema: public; Owner: admin
--

ALTER TABLE public.kassensitzungen ALTER COLUMN z_nr ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.kassensitzungen_z_nr_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: produkt_varianten; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.produkt_varianten (
    id integer NOT NULL,
    produkt_id integer NOT NULL,
    name text NOT NULL,
    preis_cents integer NOT NULL,
    status public.entitystatus NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    reihenfolge integer DEFAULT 0 NOT NULL,
    pfand_variante_id integer,
    CONSTRAINT produkt_varianten_preis_cents_check CHECK ((preis_cents >= 0))
);


ALTER TABLE public.produkt_varianten OWNER TO admin;

--
-- Name: TABLE produkt_varianten; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.produkt_varianten IS 'Varianten von Produkten (verschiedene Größen, Optionen, etc.).';


--
-- Name: COLUMN produkt_varianten.name; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.produkt_varianten.name IS 'Name der Produktvariante';


--
-- Name: COLUMN produkt_varianten.preis_cents; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.produkt_varianten.preis_cents IS 'Preis in Cent (z.B. 199 für 1,99 €)';


--
-- Name: COLUMN produkt_varianten.status; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.produkt_varianten.status IS 'Varianten-Status: active, inactive oder deleted';


--
-- Name: COLUMN produkt_varianten.created_at; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.produkt_varianten.created_at IS 'Creation timestamp (UTC)';


--
-- Name: COLUMN produkt_varianten.updated_at; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.produkt_varianten.updated_at IS 'Last modification timestamp (UTC)';


--
-- Name: COLUMN produkt_varianten.reihenfolge; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.produkt_varianten.reihenfolge IS 'Anzeigereihenfolge innerhalb des Produkts (aufsteigend, Tiebreaker id)';


--
-- Name: COLUMN produkt_varianten.pfand_variante_id; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.produkt_varianten.pfand_variante_id IS 'Pfand-Variante, die der Warenkorb je Stück dieser Variante dazulegt; NULL = kein Pfand. Gleicher Steuersatz, Ziel ist eine Variante eines Pfand-Produkts (geprüft im Backend).';


--
-- Name: produkt_varianten_id_seq; Type: SEQUENCE; Schema: public; Owner: admin
--

ALTER TABLE public.produkt_varianten ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.produkt_varianten_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: produkt_varianten_json; Type: VIEW; Schema: public; Owner: admin
--

CREATE VIEW public.produkt_varianten_json AS
 SELECT id,
    produkt_id,
    status,
    reihenfolge,
    json_build_object('id', id, 'name', name, 'preisCents', preis_cents, 'status', status, 'pfandVarianteId', pfand_variante_id, 'createdAt', created_at, 'updatedAt', updated_at) AS eintrag
   FROM public.produkt_varianten;


ALTER VIEW public.produkt_varianten_json OWNER TO admin;

--
-- Name: produkte; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.produkte (
    id integer NOT NULL,
    name text NOT NULL,
    kategorie public.produktkategorie NOT NULL,
    steuersatz public.steuersatz NOT NULL,
    status public.entitystatus NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    reihenfolge integer DEFAULT 0 NOT NULL,
    pfand boolean DEFAULT false NOT NULL
);


ALTER TABLE public.produkte OWNER TO admin;

--
-- Name: TABLE produkte; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.produkte IS 'Produkte, die von Gästen bestellt werden können.';


--
-- Name: COLUMN produkte.name; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.produkte.name IS 'Name des Produkts';


--
-- Name: COLUMN produkte.kategorie; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.produkte.kategorie IS 'Kategorie des Produkts: essen, getraenk oder sonstiges';


--
-- Name: COLUMN produkte.steuersatz; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.produkte.steuersatz IS 'Steuersatz des Produkts: regel, ermaessigt, befreit oder kombi';


--
-- Name: COLUMN produkte.status; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.produkte.status IS 'Produkt-Status: active, inactive oder deleted';


--
-- Name: COLUMN produkte.created_at; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.produkte.created_at IS 'Creation timestamp (UTC)';


--
-- Name: COLUMN produkte.updated_at; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.produkte.updated_at IS 'Last modification timestamp (UTC)';


--
-- Name: COLUMN produkte.reihenfolge; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.produkte.reihenfolge IS 'Anzeigereihenfolge innerhalb der Kategorie (aufsteigend, Tiebreaker id)';


--
-- Name: COLUMN produkte.pfand; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.produkte.pfand IS 'Pfand-Produkt: seine Varianten bietet die Pfandrückgabe an. Bestellung, Arbeitsbon und Kategorie bleiben davon unberührt.';


--
-- Name: produkte_id_seq; Type: SEQUENCE; Schema: public; Owner: admin
--

ALTER TABLE public.produkte ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.produkte_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: schema_migrations; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.schema_migrations (
    version bigint NOT NULL,
    dirty boolean NOT NULL
);


ALTER TABLE public.schema_migrations OWNER TO admin;

--
-- Name: tisch_favoriten; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.tisch_favoriten (
    user_id integer NOT NULL,
    tisch_id integer NOT NULL,
    created_at timestamp with time zone NOT NULL
);


ALTER TABLE public.tisch_favoriten OWNER TO admin;

--
-- Name: TABLE tisch_favoriten; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.tisch_favoriten IS 'Per-user favourite tables; each service user can mark tables they are responsible for.';


--
-- Name: tisch_sessions; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.tisch_sessions (
    subject text NOT NULL,
    tisch_id integer NOT NULL,
    kassensitzung_nr integer NOT NULL,
    saldo_cents integer NOT NULL,
    unbezahlte_positionen jsonb NOT NULL,
    gesamt_zahlungen_cents integer NOT NULL,
    erste_bestellung_logtime timestamp with time zone,
    last_event_id integer NOT NULL,
    last_event_version integer NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    CONSTRAINT tisch_sessions_gesamt_zahlungen_cents_check CHECK ((gesamt_zahlungen_cents >= 0)),
    CONSTRAINT tisch_sessions_saldo_cents_check CHECK ((saldo_cents >= 0))
);


ALTER TABLE public.tisch_sessions OWNER TO admin;

--
-- Name: TABLE tisch_sessions; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.tisch_sessions IS 'Synchronous CQRS projection of per-tisch-session state, session-scoped (PK: subject), updated within the event-write transaction';


--
-- Name: COLUMN tisch_sessions.subject; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tisch_sessions.subject IS 'Aggregate key of the tisch session, e.g. "kassensitzung-1/tisch-42" (see kassenjournal.subject)';


--
-- Name: COLUMN tisch_sessions.tisch_id; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tisch_sessions.tisch_id IS 'Tisch this session belongs to';


--
-- Name: COLUMN tisch_sessions.kassensitzung_nr; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tisch_sessions.kassensitzung_nr IS 'Kassensitzung number (z_nr) this session belongs to';


--
-- Name: COLUMN tisch_sessions.saldo_cents; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tisch_sessions.saldo_cents IS 'Open balance in cents: sum of the unpaid Bestellungen, never negative';


--
-- Name: COLUMN tisch_sessions.unbezahlte_positionen; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tisch_sessions.unbezahlte_positionen IS 'Positions ordered but not yet paid (JSON array), reduced by Zahlung and Stornierung';


--
-- Name: COLUMN tisch_sessions.gesamt_zahlungen_cents; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tisch_sessions.gesamt_zahlungen_cents IS 'Sum of all Zahlungen collected in this session, in cents';


--
-- Name: COLUMN tisch_sessions.erste_bestellung_logtime; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tisch_sessions.erste_bestellung_logtime IS 'TSE logTime of the first Bestellung (fallback: event time); NULL until the first Bestellung';


--
-- Name: COLUMN tisch_sessions.last_event_id; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tisch_sessions.last_event_id IS 'Last kassenjournal event applied to this projection';


--
-- Name: COLUMN tisch_sessions.last_event_version; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tisch_sessions.last_event_version IS 'Version of the last applied event (optimistic concurrency)';


--
-- Name: COLUMN tisch_sessions.updated_at; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tisch_sessions.updated_at IS 'Last modification timestamp (UTC)';


--
-- Name: tische; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.tische (
    id integer NOT NULL,
    name text NOT NULL,
    status public.entitystatus NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL
);


ALTER TABLE public.tische OWNER TO admin;

--
-- Name: TABLE tische; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.tische IS 'Gäste sitzen an Tischen und geben dort Bestellungen auf.';


--
-- Name: COLUMN tische.name; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tische.name IS 'Name oder Nummer des Tisches (z.B. "Tisch 1")';


--
-- Name: COLUMN tische.status; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tische.status IS 'Tisch-Status: active, inactive oder deleted';


--
-- Name: COLUMN tische.created_at; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tische.created_at IS 'Creation timestamp (UTC)';


--
-- Name: COLUMN tische.updated_at; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tische.updated_at IS 'Last modification timestamp (UTC)';


--
-- Name: tische_id_seq; Type: SEQUENCE; Schema: public; Owner: admin
--

ALTER TABLE public.tische ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.tische_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: tse_konfiguration; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.tse_konfiguration (
    id integer DEFAULT 1 NOT NULL,
    api_key text NOT NULL,
    api_secret text NOT NULL,
    tss_id text NOT NULL,
    client_id text NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    CONSTRAINT tse_konfiguration_id_check CHECK ((id = 1))
);


ALTER TABLE public.tse_konfiguration OWNER TO admin;

--
-- Name: TABLE tse_konfiguration; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.tse_konfiguration IS 'TSE-Konfiguration (Singleton). Speichert API-Zugangsdaten fuer die Cloud-TSE-Integration.';


--
-- Name: COLUMN tse_konfiguration.api_key; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_konfiguration.api_key IS 'API-Key fuer den TSE-Anbieter.';


--
-- Name: COLUMN tse_konfiguration.api_secret; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_konfiguration.api_secret IS 'API-Secret fuer den TSE-Anbieter.';


--
-- Name: COLUMN tse_konfiguration.tss_id; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_konfiguration.tss_id IS 'TSS-ID der TSE-Instanz.';


--
-- Name: COLUMN tse_konfiguration.client_id; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_konfiguration.client_id IS 'Client-ID innerhalb der TSS.';


--
-- Name: COLUMN tse_konfiguration.updated_at; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_konfiguration.updated_at IS 'Letzte Aenderung (UTC)';


--
-- Name: tse_signaturauftraege; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.tse_signaturauftraege (
    id integer NOT NULL,
    event_id integer NOT NULL,
    tx_id text NOT NULL,
    process_type text NOT NULL,
    process_data text NOT NULL,
    status text NOT NULL,
    versuche integer DEFAULT 0 NOT NULL,
    letzter_fehler text,
    naechster_versuch_am timestamp with time zone NOT NULL,
    erstellt_am timestamp with time zone NOT NULL,
    erledigt_am timestamp with time zone,
    transaktion_nummer bigint,
    signatur_zaehler bigint,
    tse_seriennummer text,
    log_time_start timestamp with time zone,
    log_time_end timestamp with time zone,
    signatur text,
    qr_code_data text,
    CONSTRAINT tse_signaturauftraege_status_check CHECK ((status = ANY (ARRAY['offen'::text, 'erledigt'::text, 'fehlgeschlagen'::text, 'tse_nicht_konfiguriert'::text])))
);


ALTER TABLE public.tse_signaturauftraege OWNER TO admin;

--
-- Name: TABLE tse_signaturauftraege; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.tse_signaturauftraege IS 'Transaktionale Outbox der TSE-Signierung: Jeder signaturpflichtige Vorgang schreibt im selben Commit genau einen Auftrag; der Signatur-Worker quittiert die Signatur direkt am Auftrag. Dient zugleich als TSE-Ausfalldokumentation (AEAO zu § 146a, 1.14.1). Aufbewahrungspflichtig, kein DELETE (GoBD).';


--
-- Name: COLUMN tse_signaturauftraege.event_id; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_signaturauftraege.event_id IS 'Kassenjournal-Event des Vorgangs (genau ein Auftrag je Event; kein Auftrag = nicht signaturpflichtig).';


--
-- Name: COLUMN tse_signaturauftraege.tx_id; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_signaturauftraege.tx_id IS 'Zufaellige TSE-Transaktions-ID (UUIDv4), beim Einreihen vergeben.';


--
-- Name: COLUMN tse_signaturauftraege.process_type; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_signaturauftraege.process_type IS 'fiskaly process_type, z. B. Kassenbeleg-V1 (Snapshot beim Einreihen).';


--
-- Name: COLUMN tse_signaturauftraege.process_data; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_signaturauftraege.process_data IS 'fiskaly process_data (Snapshot beim Einreihen).';


--
-- Name: COLUMN tse_signaturauftraege.status; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_signaturauftraege.status IS 'Auftragsstatus: offen -> erledigt | fehlgeschlagen (nach max. Versuchen) | tse_nicht_konfiguriert (endgueltig markiert).';


--
-- Name: COLUMN tse_signaturauftraege.versuche; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_signaturauftraege.versuche IS 'Anzahl fehlgeschlagener Signierversuche; ab dem Maximum wird der Auftrag fehlgeschlagen.';


--
-- Name: COLUMN tse_signaturauftraege.letzter_fehler; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_signaturauftraege.letzter_fehler IS 'Fehlertext des letzten Fehlversuchs (NULL solange kein Fehler auftrat).';


--
-- Name: COLUMN tse_signaturauftraege.naechster_versuch_am; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_signaturauftraege.naechster_versuch_am IS 'Fruehester Zeitpunkt des naechsten Versuchs (Backoff).';


--
-- Name: COLUMN tse_signaturauftraege.erledigt_am; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_signaturauftraege.erledigt_am IS 'Zeitpunkt der Quittierung (UTC).';


--
-- Name: COLUMN tse_signaturauftraege.transaktion_nummer; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_signaturauftraege.transaktion_nummer IS 'TSE-Transaktionsnummer aus der TSE-Antwort (BIGINT: TSE-Zaehler wachsen monoton ohne Obergrenze).';


--
-- Name: COLUMN tse_signaturauftraege.signatur_zaehler; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_signaturauftraege.signatur_zaehler IS 'Signaturzaehler der TSE aus der TSE-Antwort (BIGINT: monoton wachsend, langlebige TSS-Instanz kann INT-Bereich ueberschreiten).';


--
-- Name: COLUMN tse_signaturauftraege.tse_seriennummer; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_signaturauftraege.tse_seriennummer IS 'Seriennummer der TSE, die den Vorgang signiert hat.';


--
-- Name: COLUMN tse_signaturauftraege.log_time_start; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_signaturauftraege.log_time_start IS 'TSE-logTime des Vorgangsbeginns (UTC).';


--
-- Name: COLUMN tse_signaturauftraege.log_time_end; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_signaturauftraege.log_time_end IS 'TSE-logTime des Vorgangsendes (UTC).';


--
-- Name: COLUMN tse_signaturauftraege.signatur; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_signaturauftraege.signatur IS 'TSE-Signatur aus der TSE-Antwort.';


--
-- Name: COLUMN tse_signaturauftraege.qr_code_data; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_signaturauftraege.qr_code_data IS 'DSFinV-K QR-Code-Daten aus der TSE-Antwort.';


--
-- Name: tse_signaturauftraege_id_seq; Type: SEQUENCE; Schema: public; Owner: admin
--

ALTER TABLE public.tse_signaturauftraege ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.tse_signaturauftraege_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: tse_stammdaten; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.tse_stammdaten (
    id integer DEFAULT 1 NOT NULL,
    seriennummer text DEFAULT ''::text NOT NULL,
    signatur_algorithmus text NOT NULL,
    public_key text NOT NULL,
    zertifikat text NOT NULL,
    log_time_format text NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    CONSTRAINT tse_stammdaten_id_check CHECK ((id = 1))
);


ALTER TABLE public.tse_stammdaten OWNER TO admin;

--
-- Name: TABLE tse_stammdaten; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.tse_stammdaten IS 'TSE-Stammdaten der aktuell eingerichteten TSS (Singleton); tse_stammdaten_je_tss hält die jeder TSS.';


--
-- Name: COLUMN tse_stammdaten.seriennummer; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_stammdaten.seriennummer IS 'Seriennummer der TSS (tss_serial_number aus fiskaly; SHA-256 des Public Key, hex-kodiert). DSFinV-K-Feld TSE_SERIAL.';


--
-- Name: COLUMN tse_stammdaten.signatur_algorithmus; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_stammdaten.signatur_algorithmus IS 'Signaturalgorithmus der TSS (z. B. ecdsa-plain-SHA256).';


--
-- Name: COLUMN tse_stammdaten.public_key; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_stammdaten.public_key IS 'Public Key der TSS, base64-kodiert.';


--
-- Name: COLUMN tse_stammdaten.zertifikat; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_stammdaten.zertifikat IS 'TSS-Zertifikat, base64-kodiert.';


--
-- Name: COLUMN tse_stammdaten.log_time_format; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_stammdaten.log_time_format IS 'Format der TSE-Log-Zeitstempel (z. B. unixTime).';


--
-- Name: COLUMN tse_stammdaten.updated_at; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_stammdaten.updated_at IS 'Letzte Aenderung (UTC)';


--
-- Name: tse_stammdaten_je_tss; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.tse_stammdaten_je_tss (
    seriennummer text NOT NULL,
    signatur_algorithmus text NOT NULL,
    public_key text NOT NULL,
    zertifikat text NOT NULL,
    log_time_format text NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    CONSTRAINT tse_stammdaten_je_tss_seriennummer_check CHECK ((seriennummer <> ''::text))
);


ALTER TABLE public.tse_stammdaten_je_tss OWNER TO admin;

--
-- Name: TABLE tse_stammdaten_je_tss; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.tse_stammdaten_je_tss IS 'TSE-Stammdaten jeder je eingerichteten TSS, Schlüssel ist die Seriennummer. Quelle der tse.csv im DSFinV-K-Export; die Signaturaufträge verweisen über tse_seriennummer darauf. Aufbewahrungspflichtig, kein DELETE.';


--
-- Name: COLUMN tse_stammdaten_je_tss.seriennummer; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_stammdaten_je_tss.seriennummer IS 'Seriennummer der TSS (tss_serial_number aus fiskaly; SHA-256 des Public Key, hex-kodiert). DSFinV-K-Feld TSE_SERIAL.';


--
-- Name: COLUMN tse_stammdaten_je_tss.updated_at; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_stammdaten_je_tss.updated_at IS 'Letzter Abruf der Stammdaten bei fiskaly (UTC)';


--
-- Name: tse_stoerungen; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.tse_stoerungen (
    id integer NOT NULL,
    beginn timestamp with time zone NOT NULL,
    ende timestamp with time zone,
    grund_art text NOT NULL,
    fehlertext text NOT NULL,
    CONSTRAINT tse_stoerungen_grund_art_check CHECK ((grund_art = ANY (ARRAY['tse_fehler'::text, 'rueckstand'::text, 'keine_konfiguration'::text])))
);


ALTER TABLE public.tse_stoerungen OWNER TO admin;

--
-- Name: TABLE tse_stoerungen; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.tse_stoerungen IS 'Stoerungsprotokoll der TSE-Signierung: je Stoerung ein Zeitraum (ende NULL solange aktiv). Beleg-Abruf und Kassenabschluss rechnen offene Auftraege ueber den aktiven Zeitraum dem Ausfall zu. Aufbewahrungspflichtig, kein DELETE (GoBD).';


--
-- Name: COLUMN tse_stoerungen.beginn; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_stoerungen.beginn IS 'Beginn des Stoerungszeitraums (UTC).';


--
-- Name: COLUMN tse_stoerungen.ende; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_stoerungen.ende IS 'Ende des Stoerungszeitraums (UTC); NULL solange die Stoerung aktiv ist.';


--
-- Name: COLUMN tse_stoerungen.grund_art; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_stoerungen.grund_art IS 'Grund-Art der Stoerung: tse_fehler (TSE-weiter Fehler), rueckstand (Signatur-Rueckstand ueber der Schwelle), keine_konfiguration (TSE nicht konfiguriert). Jeder Schreiber schliesst nur Zeitraeume seiner Grund-Art.';


--
-- Name: COLUMN tse_stoerungen.fehlertext; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.tse_stoerungen.fehlertext IS 'Fehlertext bzw. Beschreibung der Stoerung.';


--
-- Name: tse_stoerungen_id_seq; Type: SEQUENCE; Schema: public; Owner: admin
--

ALTER TABLE public.tse_stoerungen ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.tse_stoerungen_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: users; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.users (
    id integer NOT NULL,
    name text NOT NULL,
    username text NOT NULL,
    password_hash text,
    onetime_password_hash text,
    onetime_password_attempts integer DEFAULT 0 NOT NULL,
    role public.userrole NOT NULL,
    status public.entitystatus NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    sitzungen_gueltig_ab timestamp with time zone
);


ALTER TABLE public.users OWNER TO admin;

--
-- Name: TABLE users; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.users IS 'System users who perform actions in jotti';


--
-- Name: COLUMN users.name; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.users.name IS 'Full name of the user';


--
-- Name: COLUMN users.username; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.users.username IS 'Unique username';


--
-- Name: COLUMN users.password_hash; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.users.password_hash IS 'Argon2id password hash; NULL if user has not set a password (on first login)';


--
-- Name: COLUMN users.onetime_password_hash; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.users.onetime_password_hash IS 'Argon2id password hash for a one-time password. That can be used to setup a new user or reset their password as an admin. NULL if not set';


--
-- Name: COLUMN users.onetime_password_attempts; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.users.onetime_password_attempts IS 'Fehlversuche gegen das aktuelle Einmalpasswort; nach 5 Fehlversuchen wird es ungueltig (Brute-Force-Schutz)';


--
-- Name: COLUMN users.role; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.users.role IS 'Role of the user, determining access rights';


--
-- Name: COLUMN users.status; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.users.status IS 'Account status: active, inactive, or deleted';


--
-- Name: COLUMN users.created_at; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.users.created_at IS 'Creation timestamp (UTC)';


--
-- Name: COLUMN users.updated_at; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.users.updated_at IS 'Last modification timestamp (UTC)';


--
-- Name: COLUMN users.sitzungen_gueltig_ab; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.users.sitzungen_gueltig_ab IS 'Frühester gültiger Ausstellungszeitpunkt (iat) eines Tokens, auf volle Sekunden gekürzt wie iat; gesetzt bei Passwort-Reset und Passwortwechsel. NULL = keine Einschränkung.';


--
-- Name: users_id_seq; Type: SEQUENCE; Schema: public; Owner: admin
--

ALTER TABLE public.users ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.users_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: zusatzdrucker; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.zusatzdrucker (
    id integer NOT NULL,
    name text NOT NULL,
    drucker_ip text NOT NULL,
    bonmodus text NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    CONSTRAINT zusatzdrucker_bonmodus_check CHECK ((bonmodus = ANY (ARRAY['pro_position'::text, 'pro_bestellung'::text])))
);


ALTER TABLE public.zusatzdrucker OWNER TO admin;

--
-- Name: TABLE zusatzdrucker; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.zusatzdrucker IS 'Benannter Drucker für einzeln zugeordnete Produkte; Konfiguration wie druckstationen, hart gelöscht.';


--
-- Name: COLUMN zusatzdrucker.name; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.zusatzdrucker.name IS 'Anzeigename, steht auch auf dem Testbon (3 bis 100 Zeichen, geprüft im Backend).';


--
-- Name: COLUMN zusatzdrucker.drucker_ip; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.zusatzdrucker.drucker_ip IS 'IPv4-Adresse des Bondruckers (leer = kein Drucker konfiguriert)';


--
-- Name: COLUMN zusatzdrucker.bonmodus; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.zusatzdrucker.bonmodus IS 'Bonmodus: pro_position (1 Bon pro Position) oder pro_bestellung (1 Sammelbon).';


--
-- Name: zusatzdrucker_id_seq; Type: SEQUENCE; Schema: public; Owner: admin
--

ALTER TABLE public.zusatzdrucker ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.zusatzdrucker_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: zusatzdrucker_produkte; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.zusatzdrucker_produkte (
    produkt_id integer NOT NULL,
    zusatzdrucker_id integer NOT NULL
);


ALTER TABLE public.zusatzdrucker_produkte OWNER TO admin;

--
-- Name: TABLE zusatzdrucker_produkte; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON TABLE public.zusatzdrucker_produkte IS 'Zuordnung Produkt → Zusatzdrucker; höchstens ein Zusatzdrucker je Produkt.';


--
-- Name: COLUMN zusatzdrucker_produkte.produkt_id; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.zusatzdrucker_produkte.produkt_id IS 'Zugeordnetes Produkt; sein Arbeitsbon druckt am Zusatzdrucker statt an der Druckstation seiner Kategorie.';


--
-- Name: COLUMN zusatzdrucker_produkte.zusatzdrucker_id; Type: COMMENT; Schema: public; Owner: admin
--

COMMENT ON COLUMN public.zusatzdrucker_produkte.zusatzdrucker_id IS 'Zusatzdrucker des Produkts; Löschen des Zusatzdruckers entfernt die Zuordnung.';


--
-- Data for Name: betreiber; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.betreiber (id, vereinsname, strasse, plz, ort, steuernummer, ust_id, updated_at, elster_gemeldet_am) FROM stdin;
1	Smoke-Verein	Testweg 1	12345	Teststadt	\N	\N	2026-12-23 16:27:51.868516+00	\N
\.


--
-- Data for Name: druckauftraege; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.druckauftraege (id, ziel_ip, payload, status, bon_art, referenz, versuche, letzter_fehler, erstellt_am, gedruckt_am, naechster_versuch_ab) FROM stdin;
\.


--
-- Data for Name: druckstationen; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.druckstationen (kategorie, drucker_ip, bonmodus, updated_at) FROM stdin;
essen		pro_position	2026-12-23 16:27:45.920892+00
getraenk		pro_position	2026-12-23 16:27:45.920892+00
sonstiges		pro_position	2026-12-23 16:27:45.920892+00
kassenbeleg		\N	2026-12-23 16:27:45.920892+00
abholbon		pro_bestellung	2026-12-23 16:27:45.920892+00
\.


--
-- Data for Name: kassenidentitaet; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.kassenidentitaet (id, seriennummer, angelegt_am) FROM stdin;
1	d6abeda7-a49c-42bf-b01f-93153f10729e	2026-12-23 16:27:45.920892+00
\.


--
-- Data for Name: kassenjournal; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.kassenjournal (id, user_id, user_name, type, subject, version, "timestamp", data, kassensitzung_nr) FROM stdin;
1	1	admin	kassensitzung-eroeffnet:v1	kassensitzung-1	1	2026-12-23 16:27:51.880749+00	{"datum": "2026-12-23", "betragCents": 0, "bezeichnung": "smoke", "eroeffnetVon": 1}	1
2	1	admin	direktverkauf-getaetigt:v2	kassensitzung-1/direktverkauf-0f1e2d3c-4b5a-4978-8695-a4b3c2d1e0f0	1	2026-12-23 16:27:51.923329+00	{"kommentar": "aus v0.19.1", "verkaufId": "0f1e2d3c-4b5a-4978-8695-a4b3c2d1e0f0", "positionen": [{"menge": 3, "pfand": false, "kategorie": "sonstiges", "positionId": "be6bc27d-cb46-46b4-8b8f-73e151344ca9", "steuersatz": "regel", "varianteId": 1, "produktName": "Produkt aus v0.19.1", "varianteName": "Standard", "einzelpreisCents": 250}], "gesamtbetragCents": 750}	1
\.


--
-- Data for Name: kassensitzungen; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.kassensitzungen (z_nr, datum, bezeichnung, status, created_at, updated_at) FROM stdin;
1	2026-12-23	smoke	offen	2026-12-23 16:27:51.880117+00	2026-12-23 16:27:51.880117+00
\.


--
-- Data for Name: produkt_varianten; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.produkt_varianten (id, produkt_id, name, preis_cents, status, created_at, updated_at, reihenfolge, pfand_variante_id) FROM stdin;
1	1	Standard	250	active	2026-12-23 16:27:51.90085+00	2026-12-23 16:27:51.914922+00	1	\N
\.


--
-- Data for Name: produkte; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.produkte (id, name, kategorie, steuersatz, status, created_at, updated_at, reihenfolge, pfand) FROM stdin;
1	Produkt aus v0.19.1	sonstiges	regel	active	2026-12-23 16:27:51.88968+00	2026-12-23 16:27:51.88968+00	1	f
\.


--
-- Data for Name: schema_migrations; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.schema_migrations (version, dirty) FROM stdin;
19	f
\.


--
-- Data for Name: tisch_favoriten; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.tisch_favoriten (user_id, tisch_id, created_at) FROM stdin;
\.


--
-- Data for Name: tisch_sessions; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.tisch_sessions (subject, tisch_id, kassensitzung_nr, saldo_cents, unbezahlte_positionen, gesamt_zahlungen_cents, erste_bestellung_logtime, last_event_id, last_event_version, updated_at) FROM stdin;
\.


--
-- Data for Name: tische; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.tische (id, name, status, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: tse_konfiguration; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.tse_konfiguration (id, api_key, api_secret, tss_id, client_id, updated_at) FROM stdin;
1					2026-12-23 16:27:45.920892+00
\.


--
-- Data for Name: tse_signaturauftraege; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.tse_signaturauftraege (id, event_id, tx_id, process_type, process_data, status, versuche, letzter_fehler, naechster_versuch_am, erstellt_am, erledigt_am, transaktion_nummer, signatur_zaehler, tse_seriennummer, log_time_start, log_time_end, signatur, qr_code_data) FROM stdin;
1	2	54b03379-18de-4506-8960-562f768650e8	Kassenbeleg-V1	Beleg^7.50_0.00_0.00_0.00_0.00^7.50:Bar	tse_nicht_konfiguriert	0	\N	2026-12-23 16:27:51.9246+00	2026-12-23 16:27:51.9246+00	\N	\N	\N	\N	\N	\N	\N	\N
\.


--
-- Data for Name: tse_stammdaten; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.tse_stammdaten (id, seriennummer, signatur_algorithmus, public_key, zertifikat, log_time_format, updated_at) FROM stdin;
1						2026-12-23 16:27:45.920892+00
\.


--
-- Data for Name: tse_stammdaten_je_tss; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.tse_stammdaten_je_tss (seriennummer, signatur_algorithmus, public_key, zertifikat, log_time_format, updated_at) FROM stdin;
\.


--
-- Data for Name: tse_stoerungen; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.tse_stoerungen (id, beginn, ende, grund_art, fehlertext) FROM stdin;
1	2026-12-23 16:27:51.932372+00	\N	keine_konfiguration	keine TSE-Konfiguration
\.


--
-- Data for Name: users; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.users (id, name, username, password_hash, onetime_password_hash, onetime_password_attempts, role, status, created_at, updated_at, sitzungen_gueltig_ab) FROM stdin;
1	Administrator	admin	$argon2id$v=19$m=65536,t=2,p=2$CXcFapKDoXXdhQ95D1CC3Q$MViDXThgO/3L6qdAsdDvv9F2xw4Ee/3BFNS2tI/poy4	\N	0	admin	active	2026-12-23 16:27:47.689533+00	2026-12-23 16:27:51.794312+00	2026-12-23 16:27:51+00
\.


--
-- Data for Name: zusatzdrucker; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.zusatzdrucker (id, name, drucker_ip, bonmodus, updated_at) FROM stdin;
\.


--
-- Data for Name: zusatzdrucker_produkte; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.zusatzdrucker_produkte (produkt_id, zusatzdrucker_id) FROM stdin;
\.


--
-- Name: druckauftraege_id_seq; Type: SEQUENCE SET; Schema: public; Owner: admin
--

SELECT pg_catalog.setval('public.druckauftraege_id_seq', 1, false);


--
-- Name: kassenjournal_id_seq; Type: SEQUENCE SET; Schema: public; Owner: admin
--

SELECT pg_catalog.setval('public.kassenjournal_id_seq', 2, true);


--
-- Name: kassensitzungen_z_nr_seq; Type: SEQUENCE SET; Schema: public; Owner: admin
--

SELECT pg_catalog.setval('public.kassensitzungen_z_nr_seq', 1, true);


--
-- Name: produkt_varianten_id_seq; Type: SEQUENCE SET; Schema: public; Owner: admin
--

SELECT pg_catalog.setval('public.produkt_varianten_id_seq', 1, true);


--
-- Name: produkte_id_seq; Type: SEQUENCE SET; Schema: public; Owner: admin
--

SELECT pg_catalog.setval('public.produkte_id_seq', 1, true);


--
-- Name: tische_id_seq; Type: SEQUENCE SET; Schema: public; Owner: admin
--

SELECT pg_catalog.setval('public.tische_id_seq', 1, false);


--
-- Name: tse_signaturauftraege_id_seq; Type: SEQUENCE SET; Schema: public; Owner: admin
--

SELECT pg_catalog.setval('public.tse_signaturauftraege_id_seq', 1, true);


--
-- Name: tse_stoerungen_id_seq; Type: SEQUENCE SET; Schema: public; Owner: admin
--

SELECT pg_catalog.setval('public.tse_stoerungen_id_seq', 1, true);


--
-- Name: users_id_seq; Type: SEQUENCE SET; Schema: public; Owner: admin
--

SELECT pg_catalog.setval('public.users_id_seq', 1, true);


--
-- Name: zusatzdrucker_id_seq; Type: SEQUENCE SET; Schema: public; Owner: admin
--

SELECT pg_catalog.setval('public.zusatzdrucker_id_seq', 1, false);


--
-- Name: betreiber betreiber_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.betreiber
    ADD CONSTRAINT betreiber_pkey PRIMARY KEY (id);


--
-- Name: druckauftraege druckauftraege_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.druckauftraege
    ADD CONSTRAINT druckauftraege_pkey PRIMARY KEY (id);


--
-- Name: druckstationen druckstationen_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.druckstationen
    ADD CONSTRAINT druckstationen_pkey PRIMARY KEY (kategorie);


--
-- Name: kassenidentitaet kassenidentitaet_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.kassenidentitaet
    ADD CONSTRAINT kassenidentitaet_pkey PRIMARY KEY (id);


--
-- Name: kassenjournal kassenjournal_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.kassenjournal
    ADD CONSTRAINT kassenjournal_pkey PRIMARY KEY (id);


--
-- Name: kassenjournal kassenjournal_subject_version_key; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.kassenjournal
    ADD CONSTRAINT kassenjournal_subject_version_key UNIQUE (subject, version);


--
-- Name: kassensitzungen kassensitzungen_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.kassensitzungen
    ADD CONSTRAINT kassensitzungen_pkey PRIMARY KEY (z_nr);


--
-- Name: produkt_varianten produkt_varianten_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.produkt_varianten
    ADD CONSTRAINT produkt_varianten_pkey PRIMARY KEY (id);


--
-- Name: produkte produkte_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.produkte
    ADD CONSTRAINT produkte_pkey PRIMARY KEY (id);


--
-- Name: schema_migrations schema_migrations_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.schema_migrations
    ADD CONSTRAINT schema_migrations_pkey PRIMARY KEY (version);


--
-- Name: tisch_favoriten tisch_favoriten_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.tisch_favoriten
    ADD CONSTRAINT tisch_favoriten_pkey PRIMARY KEY (user_id, tisch_id);


--
-- Name: tisch_sessions tisch_sessions_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.tisch_sessions
    ADD CONSTRAINT tisch_sessions_pkey PRIMARY KEY (subject);


--
-- Name: tische tische_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.tische
    ADD CONSTRAINT tische_pkey PRIMARY KEY (id);


--
-- Name: tse_konfiguration tse_konfiguration_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.tse_konfiguration
    ADD CONSTRAINT tse_konfiguration_pkey PRIMARY KEY (id);


--
-- Name: tse_signaturauftraege tse_signaturauftraege_event_id_key; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.tse_signaturauftraege
    ADD CONSTRAINT tse_signaturauftraege_event_id_key UNIQUE (event_id);


--
-- Name: tse_signaturauftraege tse_signaturauftraege_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.tse_signaturauftraege
    ADD CONSTRAINT tse_signaturauftraege_pkey PRIMARY KEY (id);


--
-- Name: tse_signaturauftraege tse_signaturauftraege_tx_id_key; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.tse_signaturauftraege
    ADD CONSTRAINT tse_signaturauftraege_tx_id_key UNIQUE (tx_id);


--
-- Name: tse_stammdaten_je_tss tse_stammdaten_je_tss_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.tse_stammdaten_je_tss
    ADD CONSTRAINT tse_stammdaten_je_tss_pkey PRIMARY KEY (seriennummer);


--
-- Name: tse_stammdaten tse_stammdaten_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.tse_stammdaten
    ADD CONSTRAINT tse_stammdaten_pkey PRIMARY KEY (id);


--
-- Name: tse_stoerungen tse_stoerungen_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.tse_stoerungen
    ADD CONSTRAINT tse_stoerungen_pkey PRIMARY KEY (id);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: zusatzdrucker zusatzdrucker_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.zusatzdrucker
    ADD CONSTRAINT zusatzdrucker_pkey PRIMARY KEY (id);


--
-- Name: zusatzdrucker_produkte zusatzdrucker_produkte_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.zusatzdrucker_produkte
    ADD CONSTRAINT zusatzdrucker_produkte_pkey PRIMARY KEY (produkt_id);


--
-- Name: idx_druckauftraege_status_id; Type: INDEX; Schema: public; Owner: admin
--

CREATE INDEX idx_druckauftraege_status_id ON public.druckauftraege USING btree (status, id);


--
-- Name: idx_kassenjournal_bestellung_id; Type: INDEX; Schema: public; Owner: admin
--

CREATE UNIQUE INDEX idx_kassenjournal_bestellung_id ON public.kassenjournal USING btree (((data ->> 'bestellungId'::text))) WHERE (type = 'bestellung-aufgenommen:v1'::text);


--
-- Name: idx_kassenjournal_bon_id; Type: INDEX; Schema: public; Owner: admin
--

CREATE UNIQUE INDEX idx_kassenjournal_bon_id ON public.kassenjournal USING btree ((
CASE type
    WHEN 'bestellung-aufgenommen:v1'::text THEN (data ->> 'bestellungId'::text)
    WHEN 'zahlung-kassiert:v1'::text THEN (data ->> 'zahlungId'::text)
    WHEN 'zahlung-kassiert:v2'::text THEN (data ->> 'zahlungId'::text)
    WHEN 'stornierung-erteilt:v1'::text THEN (data ->> 'stornierungId'::text)
    WHEN 'bestellung-korrigiert:v1'::text THEN (data ->> 'korrekturId'::text)
    WHEN 'bestellung-umgebucht:v1'::text THEN
    CASE
        WHEN (split_part(subject, '/tisch-'::text, 2) = (data ->> 'quellTischId'::text)) THEN (data ->> 'umbuchungId'::text)
        ELSE NULL::text
    END
    WHEN 'direktverkauf-getaetigt:v1'::text THEN (data ->> 'verkaufId'::text)
    WHEN 'direktverkauf-getaetigt:v2'::text THEN (data ->> 'verkaufId'::text)
    WHEN 'direktverkauf-storniert:v1'::text THEN (data ->> 'stornierungId'::text)
    WHEN 'pfand-zurueckgegeben:v1'::text THEN (data ->> 'rueckgabeId'::text)
    WHEN 'pfandrueckgabe-storniert:v1'::text THEN (data ->> 'stornierungId'::text)
    WHEN 'geldtransit-gebucht:v1'::text THEN (data ->> 'geldtransitId'::text)
    ELSE NULL::text
END)) WHERE (type = ANY (ARRAY['bestellung-aufgenommen:v1'::text, 'zahlung-kassiert:v1'::text, 'zahlung-kassiert:v2'::text, 'stornierung-erteilt:v1'::text, 'bestellung-korrigiert:v1'::text, 'bestellung-umgebucht:v1'::text, 'direktverkauf-getaetigt:v1'::text, 'direktverkauf-getaetigt:v2'::text, 'direktverkauf-storniert:v1'::text, 'pfand-zurueckgegeben:v1'::text, 'pfandrueckgabe-storniert:v1'::text, 'geldtransit-gebucht:v1'::text]));


--
-- Name: idx_kassenjournal_geldtransit_id; Type: INDEX; Schema: public; Owner: admin
--

CREATE UNIQUE INDEX idx_kassenjournal_geldtransit_id ON public.kassenjournal USING btree (((data ->> 'geldtransitId'::text))) WHERE (type = 'geldtransit-gebucht:v1'::text);


--
-- Name: idx_kassenjournal_kassensitzung_nr; Type: INDEX; Schema: public; Owner: admin
--

CREATE INDEX idx_kassenjournal_kassensitzung_nr ON public.kassenjournal USING btree (kassensitzung_nr);


--
-- Name: idx_kassenjournal_pfand_stornierung_id; Type: INDEX; Schema: public; Owner: admin
--

CREATE UNIQUE INDEX idx_kassenjournal_pfand_stornierung_id ON public.kassenjournal USING btree (((data ->> 'stornierungId'::text))) WHERE (type = 'pfandrueckgabe-storniert:v1'::text);


--
-- Name: idx_kassenjournal_rueckgabe_id; Type: INDEX; Schema: public; Owner: admin
--

CREATE UNIQUE INDEX idx_kassenjournal_rueckgabe_id ON public.kassenjournal USING btree (((data ->> 'rueckgabeId'::text))) WHERE (type = 'pfand-zurueckgegeben:v1'::text);


--
-- Name: idx_kassenjournal_subject_type; Type: INDEX; Schema: public; Owner: admin
--

CREATE INDEX idx_kassenjournal_subject_type ON public.kassenjournal USING btree (subject, type);


--
-- Name: idx_kassenjournal_type_timestamp; Type: INDEX; Schema: public; Owner: admin
--

CREATE INDEX idx_kassenjournal_type_timestamp ON public.kassenjournal USING btree (type, "timestamp");


--
-- Name: idx_kassenjournal_user_id; Type: INDEX; Schema: public; Owner: admin
--

CREATE INDEX idx_kassenjournal_user_id ON public.kassenjournal USING btree (user_id);


--
-- Name: idx_kassenjournal_verkauf_id; Type: INDEX; Schema: public; Owner: admin
--

CREATE UNIQUE INDEX idx_kassenjournal_verkauf_id ON public.kassenjournal USING btree (((data ->> 'verkaufId'::text))) WHERE (type = 'direktverkauf-getaetigt:v1'::text);


--
-- Name: idx_kassenjournal_verkauf_id_v2; Type: INDEX; Schema: public; Owner: admin
--

CREATE UNIQUE INDEX idx_kassenjournal_verkauf_id_v2 ON public.kassenjournal USING btree (((data ->> 'verkaufId'::text))) WHERE (type = ANY (ARRAY['direktverkauf-getaetigt:v1'::text, 'direktverkauf-getaetigt:v2'::text]));


--
-- Name: idx_kassensitzungen_eine_aktiv; Type: INDEX; Schema: public; Owner: admin
--

CREATE UNIQUE INDEX idx_kassensitzungen_eine_aktiv ON public.kassensitzungen USING btree (((status <> 'abgeschlossen'::text))) WHERE (status <> 'abgeschlossen'::text);


--
-- Name: idx_produkt_varianten_produkt_id; Type: INDEX; Schema: public; Owner: admin
--

CREATE INDEX idx_produkt_varianten_produkt_id ON public.produkt_varianten USING btree (produkt_id);


--
-- Name: idx_produkt_varianten_status; Type: INDEX; Schema: public; Owner: admin
--

CREATE INDEX idx_produkt_varianten_status ON public.produkt_varianten USING btree (status);


--
-- Name: idx_produkte_name_active; Type: INDEX; Schema: public; Owner: admin
--

CREATE UNIQUE INDEX idx_produkte_name_active ON public.produkte USING btree (name) WHERE (status <> 'deleted'::public.entitystatus);


--
-- Name: idx_produkte_status; Type: INDEX; Schema: public; Owner: admin
--

CREATE INDEX idx_produkte_status ON public.produkte USING btree (status);


--
-- Name: idx_tisch_sessions_kassensitzung_nr; Type: INDEX; Schema: public; Owner: admin
--

CREATE INDEX idx_tisch_sessions_kassensitzung_nr ON public.tisch_sessions USING btree (kassensitzung_nr);


--
-- Name: idx_tische_name_active; Type: INDEX; Schema: public; Owner: admin
--

CREATE UNIQUE INDEX idx_tische_name_active ON public.tische USING btree (name) WHERE (status <> 'deleted'::public.entitystatus);


--
-- Name: idx_tische_status; Type: INDEX; Schema: public; Owner: admin
--

CREATE INDEX idx_tische_status ON public.tische USING btree (status);


--
-- Name: idx_tse_signaturauftraege_erledigt_am; Type: INDEX; Schema: public; Owner: admin
--

CREATE INDEX idx_tse_signaturauftraege_erledigt_am ON public.tse_signaturauftraege USING btree (erledigt_am) WHERE (status = 'erledigt'::text);


--
-- Name: idx_tse_signaturauftraege_status_id; Type: INDEX; Schema: public; Owner: admin
--

CREATE INDEX idx_tse_signaturauftraege_status_id ON public.tse_signaturauftraege USING btree (status, id);


--
-- Name: idx_tse_stoerungen_aktiv; Type: INDEX; Schema: public; Owner: admin
--

CREATE UNIQUE INDEX idx_tse_stoerungen_aktiv ON public.tse_stoerungen USING btree (((ende IS NULL))) WHERE (ende IS NULL);


--
-- Name: idx_users_status; Type: INDEX; Schema: public; Owner: admin
--

CREATE INDEX idx_users_status ON public.users USING btree (status);


--
-- Name: idx_users_username; Type: INDEX; Schema: public; Owner: admin
--

CREATE UNIQUE INDEX idx_users_username ON public.users USING btree (username);


--
-- Name: idx_zusatzdrucker_produkte_zusatzdrucker_id; Type: INDEX; Schema: public; Owner: admin
--

CREATE INDEX idx_zusatzdrucker_produkte_zusatzdrucker_id ON public.zusatzdrucker_produkte USING btree (zusatzdrucker_id);


--
-- Name: kassenidentitaet kassenidentitaet_no_delete; Type: TRIGGER; Schema: public; Owner: admin
--

CREATE TRIGGER kassenidentitaet_no_delete BEFORE DELETE ON public.kassenidentitaet FOR EACH ROW EXECUTE FUNCTION public.prevent_table_mutation();


--
-- Name: kassenidentitaet kassenidentitaet_no_insert; Type: TRIGGER; Schema: public; Owner: admin
--

CREATE TRIGGER kassenidentitaet_no_insert BEFORE INSERT ON public.kassenidentitaet FOR EACH ROW EXECUTE FUNCTION public.prevent_table_mutation();


--
-- Name: kassenidentitaet kassenidentitaet_no_truncate; Type: TRIGGER; Schema: public; Owner: admin
--

CREATE TRIGGER kassenidentitaet_no_truncate BEFORE TRUNCATE ON public.kassenidentitaet FOR EACH STATEMENT EXECUTE FUNCTION public.prevent_table_mutation();


--
-- Name: kassenidentitaet kassenidentitaet_no_update; Type: TRIGGER; Schema: public; Owner: admin
--

CREATE TRIGGER kassenidentitaet_no_update BEFORE UPDATE ON public.kassenidentitaet FOR EACH ROW EXECUTE FUNCTION public.prevent_table_mutation();


--
-- Name: kassenjournal kassenjournal_no_delete; Type: TRIGGER; Schema: public; Owner: admin
--

CREATE TRIGGER kassenjournal_no_delete BEFORE DELETE ON public.kassenjournal FOR EACH ROW EXECUTE FUNCTION public.prevent_table_mutation();


--
-- Name: kassenjournal kassenjournal_no_truncate; Type: TRIGGER; Schema: public; Owner: admin
--

CREATE TRIGGER kassenjournal_no_truncate BEFORE TRUNCATE ON public.kassenjournal FOR EACH STATEMENT EXECUTE FUNCTION public.prevent_table_mutation();


--
-- Name: kassenjournal kassenjournal_no_update; Type: TRIGGER; Schema: public; Owner: admin
--

CREATE TRIGGER kassenjournal_no_update BEFORE UPDATE ON public.kassenjournal FOR EACH ROW EXECUTE FUNCTION public.prevent_table_mutation();


--
-- Name: tse_stammdaten_je_tss tse_stammdaten_je_tss_no_delete; Type: TRIGGER; Schema: public; Owner: admin
--

CREATE TRIGGER tse_stammdaten_je_tss_no_delete BEFORE DELETE ON public.tse_stammdaten_je_tss FOR EACH ROW EXECUTE FUNCTION public.prevent_table_mutation();


--
-- Name: tse_stammdaten_je_tss tse_stammdaten_je_tss_no_truncate; Type: TRIGGER; Schema: public; Owner: admin
--

CREATE TRIGGER tse_stammdaten_je_tss_no_truncate BEFORE TRUNCATE ON public.tse_stammdaten_je_tss FOR EACH STATEMENT EXECUTE FUNCTION public.prevent_table_mutation();


--
-- Name: kassenjournal kassenjournal_kassensitzung_nr_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.kassenjournal
    ADD CONSTRAINT kassenjournal_kassensitzung_nr_fkey FOREIGN KEY (kassensitzung_nr) REFERENCES public.kassensitzungen(z_nr);


--
-- Name: kassenjournal kassenjournal_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.kassenjournal
    ADD CONSTRAINT kassenjournal_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id);


--
-- Name: produkt_varianten produkt_varianten_pfand_variante_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.produkt_varianten
    ADD CONSTRAINT produkt_varianten_pfand_variante_id_fkey FOREIGN KEY (pfand_variante_id) REFERENCES public.produkt_varianten(id);


--
-- Name: produkt_varianten produkt_varianten_produkt_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.produkt_varianten
    ADD CONSTRAINT produkt_varianten_produkt_id_fkey FOREIGN KEY (produkt_id) REFERENCES public.produkte(id);


--
-- Name: tisch_favoriten tisch_favoriten_tisch_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.tisch_favoriten
    ADD CONSTRAINT tisch_favoriten_tisch_id_fkey FOREIGN KEY (tisch_id) REFERENCES public.tische(id);


--
-- Name: tisch_favoriten tisch_favoriten_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.tisch_favoriten
    ADD CONSTRAINT tisch_favoriten_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id);


--
-- Name: tisch_sessions tisch_sessions_kassensitzung_nr_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.tisch_sessions
    ADD CONSTRAINT tisch_sessions_kassensitzung_nr_fkey FOREIGN KEY (kassensitzung_nr) REFERENCES public.kassensitzungen(z_nr);


--
-- Name: tisch_sessions tisch_sessions_last_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.tisch_sessions
    ADD CONSTRAINT tisch_sessions_last_event_id_fkey FOREIGN KEY (last_event_id) REFERENCES public.kassenjournal(id);


--
-- Name: tisch_sessions tisch_sessions_tisch_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.tisch_sessions
    ADD CONSTRAINT tisch_sessions_tisch_id_fkey FOREIGN KEY (tisch_id) REFERENCES public.tische(id);


--
-- Name: tse_signaturauftraege tse_signaturauftraege_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.tse_signaturauftraege
    ADD CONSTRAINT tse_signaturauftraege_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.kassenjournal(id);


--
-- Name: zusatzdrucker_produkte zusatzdrucker_produkte_produkt_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.zusatzdrucker_produkte
    ADD CONSTRAINT zusatzdrucker_produkte_produkt_id_fkey FOREIGN KEY (produkt_id) REFERENCES public.produkte(id) ON DELETE CASCADE;


--
-- Name: zusatzdrucker_produkte zusatzdrucker_produkte_zusatzdrucker_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.zusatzdrucker_produkte
    ADD CONSTRAINT zusatzdrucker_produkte_zusatzdrucker_id_fkey FOREIGN KEY (zusatzdrucker_id) REFERENCES public.zusatzdrucker(id) ON DELETE CASCADE;


--
-- Name: TABLE kassenidentitaet; Type: ACL; Schema: public; Owner: admin
--

GRANT SELECT ON TABLE public.kassenidentitaet TO PUBLIC;


--
-- Name: TABLE kassenjournal; Type: ACL; Schema: public; Owner: admin
--

GRANT SELECT,INSERT ON TABLE public.kassenjournal TO PUBLIC;


--
-- PostgreSQL database dump complete
--

\unrestrict vnKPshZyzkDqFlFzOag9FB3XQeZ2bSrI0UQ0iyL4lhdZjFFydBnKHaIK6EdhIgJ

