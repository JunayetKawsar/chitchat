-- VibeKotha backend schema integration, applied to Supabase project
-- project ref: rcvxkdxnatjoabuybijg
-- Migration names recorded by Supabase:
--   20261231084207_vibekotha_admin_controls_report_privacy
--   20261231084526_vibekotha_fk_indexes
--   20261231085733_revoke_public_rls_auto_enable_execute
--   20261231090251_verify_rls_auto_enable_after_acl_revoke
--
-- This file describes the VibeKotha additions/changes to the EXISTING schema.
-- Do not replay it as one new migration: the migration history is authoritative.
-- Existing public sessions/cards/friendships/blocks/reports/sponsor_slots were kept.
-- Chat transcript and report message text are not stored in Supabase.

-- ------------------------------------------------------------
-- Migration: vibekotha_admin_controls_report_privacy
-- ------------------------------------------------------------
CREATE SCHEMA IF NOT EXISTS app_private;
REVOKE ALL ON SCHEMA app_private FROM PUBLIC;
REVOKE ALL ON SCHEMA app_private FROM anon, authenticated;

CREATE TYPE app_private.admin_role AS ENUM ('owner', 'moderator', 'ops');

CREATE TABLE app_private.admin_members (
    user_id uuid PRIMARY KEY REFERENCES auth.users(id) ON DELETE RESTRICT,
    role app_private.admin_role NOT NULL,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE app_private.app_settings (
    setting_key text PRIMARY KEY,
    setting_value jsonb NOT NULL,
    updated_by uuid NOT NULL REFERENCES auth.users(id) ON DELETE RESTRICT,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT app_settings_key_format CHECK (setting_key ~ '^[a-z][a-z0-9_.-]{1,95}$'),
    CONSTRAINT app_settings_value_size CHECK (octet_length(setting_value::text) <= 8192)
);

CREATE TABLE app_private.admin_audit (
    id uuid PRIMARY KEY,
    actor_id uuid NOT NULL REFERENCES auth.users(id) ON DELETE RESTRICT,
    action text NOT NULL,
    entity_type text NOT NULL,
    entity_key text,
    outcome text NOT NULL DEFAULT 'success',
    metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT admin_audit_action_format CHECK (action ~ '^[a-z][a-z0-9_.-]{1,95}$'),
    CONSTRAINT admin_audit_entity_format CHECK (entity_type ~ '^[a-z][a-z0-9_.-]{1,63}$'),
    CONSTRAINT admin_audit_outcome_allowed CHECK (outcome IN ('success', 'denied', 'failed')),
    CONSTRAINT admin_audit_metadata_object CHECK (jsonb_typeof(metadata) = 'object'),
    CONSTRAINT admin_audit_metadata_size CHECK (octet_length(metadata::text) <= 4096)
);
CREATE INDEX admin_audit_created_at_idx ON app_private.admin_audit (created_at DESC);
CREATE INDEX admin_audit_entity_idx ON app_private.admin_audit (entity_type, entity_key, created_at DESC);

-- Existing public.sessions already contains is_banned and banned_until.
-- These extra fields add audit context; existing rows are preserved.
ALTER TABLE public.sessions
    ADD COLUMN ban_reason_code text,
    ADD COLUMN ban_created_at timestamptz,
    ADD COLUMN ban_created_by uuid REFERENCES auth.users(id) ON DELETE SET NULL;
CREATE INDEX sessions_active_ban_idx
    ON public.sessions (anon_id, banned_until)
    WHERE is_banned = true;

-- The old reports table had zero rows when this migration ran. Keep its metadata
-- table but remove its message snapshot column; reports are delivered to Telegram.
ALTER TABLE public.reports DROP COLUMN snapshot;

-- Existing public app tables have RLS enabled and no policies. Browser roles lose
-- direct table privileges; the Go backend is the application data access path.
REVOKE ALL ON TABLE public.sessions, public.cards, public.friendships,
    public.blocks, public.reports, public.sponsor_slots
    FROM anon, authenticated;

ALTER TABLE app_private.admin_members ENABLE ROW LEVEL SECURITY;
ALTER TABLE app_private.app_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE app_private.admin_audit ENABLE ROW LEVEL SECURITY;
REVOKE ALL ON ALL TABLES IN SCHEMA app_private FROM PUBLIC;
REVOKE ALL ON ALL TABLES IN SCHEMA app_private FROM anon, authenticated;

-- ------------------------------------------------------------
-- Migration: vibekotha_fk_indexes
-- ------------------------------------------------------------
CREATE INDEX admin_audit_actor_id_idx ON app_private.admin_audit (actor_id);
CREATE INDEX app_settings_updated_by_idx ON app_private.app_settings (updated_by);
CREATE INDEX friendships_b_anon_id_idx ON public.friendships (b_anon_id);
CREATE INDEX sessions_ban_created_by_idx ON public.sessions (ban_created_by);

-- ------------------------------------------------------------
-- Migration: revoke_public_rls_auto_enable_execute
-- ------------------------------------------------------------
-- Preserve the event trigger; remove direct RPC/Data API execute privileges.
REVOKE EXECUTE ON FUNCTION public.rls_auto_enable() FROM PUBLIC, anon, authenticated;

-- ------------------------------------------------------------
-- Migration: verify_rls_auto_enable_after_acl_revoke
-- ------------------------------------------------------------
-- A temporary public table was created inside this DO block; the existing event
-- trigger enabled RLS, then the table was dropped in the same migration. No probe
-- table remains. This verified event-trigger behavior after revoking direct EXECUTE.
DO $vibe$
DECLARE
    rls_enabled boolean;
BEGIN
    EXECUTE 'CREATE TABLE public.__vibekotha_rls_probe (id integer)';
    SELECT c.relrowsecurity INTO rls_enabled
    FROM pg_class c
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE n.nspname = 'public' AND c.relname = '__vibekotha_rls_probe';
    IF rls_enabled IS DISTINCT FROM true THEN
        RAISE EXCEPTION 'RLS event trigger did not enable RLS on probe table';
    END IF;
    EXECUTE 'DROP TABLE public.__vibekotha_rls_probe';
END;
$vibe$;

-- ------------------------------------------------------------
-- Resulting data model
-- ------------------------------------------------------------
-- Existing public tables retained:
--   sessions: anonymous identity and ban state (`is_banned`, `banned_until`);
--   cards: intro cards; current app logic must maintain expiry and live presence;
--   friendships: existing two-anon-ID relationship table;
--   blocks: existing directional HMAC block table;
--   reports: metadata only, no `snapshot` column; app sends selected evidence to Telegram;
--   sponsor_slots: existing sponsor config used by the admin app.
-- New private schema:
--   app_private.admin_members: Supabase Auth user-to-admin-role allowlist;
--   app_private.app_settings: safe, non-secret, allowlisted configuration;
--   app_private.admin_audit: privileged action metadata only.
-- No chat_messages, conversation_history, or report evidence table exists.
--
-- Security/operational notes:
-- 1. `app_private` is not granted to anon/authenticated; RLS is enabled as defense in depth.
-- 2. Do not grant service_role or database credentials to frontend code. Go must perform
--    admin authorization from `app_private.admin_members`; user_metadata is not trusted.
-- 3. Ban actions update the existing `public.sessions` ban state and write an audit row.
-- 4. Telegram bot token remains a Belmo runtime secret; no secret belongs in app_settings.
-- 5. A pre-existing `public.rls_auto_enable()` SECURITY DEFINER event-trigger function
--    is callable by anon/authenticated per Supabase advisor. It was not changed by these
--    migrations; review/revoke its EXECUTE grant separately if appropriate. Its body is
--    an event-trigger function that automatically enables RLS on new public tables.
-- 6. Supabase advisors may still show informational RLS-without-policy notices; this is
--    intentional for private app tables and existing tables accessed only by backend.
