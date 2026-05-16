CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username    TEXT NOT NULL UNIQUE,
    password    TEXT NOT NULL,
    role        TEXT NOT NULL CHECK (role IN ('admin', 'manager', 'viewer')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE items (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    quantity    INTEGER NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    price       NUMERIC(12, 2) NOT NULL DEFAULT 0 CHECK (price >= 0),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE item_history (
    id          BIGSERIAL PRIMARY KEY,
    item_id     UUID NOT NULL,
    action      TEXT NOT NULL CHECK (action IN ('INSERT', 'UPDATE', 'DELETE')),
    actor_id    UUID,
    actor_name  TEXT,
    changes     JSONB NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX item_history_item_id_idx ON item_history (item_id);
CREATE INDEX item_history_created_at_idx ON item_history (created_at);
CREATE INDEX item_history_actor_idx ON item_history (actor_id);
CREATE INDEX item_history_action_idx ON item_history (action);

CREATE OR REPLACE FUNCTION items_audit() RETURNS TRIGGER AS $$
DECLARE
    v_actor_id   UUID;
    v_actor_name TEXT;
    v_changes    JSONB;
    v_old        JSONB;
    v_new        JSONB;
    v_key        TEXT;
BEGIN
    BEGIN
        v_actor_id := NULLIF(current_setting('app.actor_id', true), '')::UUID;
    EXCEPTION WHEN OTHERS THEN
        v_actor_id := NULL;
    END;
    v_actor_name := NULLIF(current_setting('app.actor_name', true), '');

    IF TG_OP = 'INSERT' THEN
        v_changes := to_jsonb(NEW) - 'created_at' - 'updated_at';
        INSERT INTO item_history (item_id, action, actor_id, actor_name, changes)
        VALUES (NEW.id, 'INSERT', v_actor_id, v_actor_name, v_changes);
        RETURN NEW;
    ELSIF TG_OP = 'UPDATE' THEN
        v_old := to_jsonb(OLD);
        v_new := to_jsonb(NEW);
        v_changes := '{}'::JSONB;
        FOR v_key IN SELECT jsonb_object_keys(v_new) LOOP
            IF v_key IN ('updated_at') THEN
                CONTINUE;
            END IF;
            IF v_old -> v_key IS DISTINCT FROM v_new -> v_key THEN
                v_changes := v_changes || jsonb_build_object(
                    v_key,
                    jsonb_build_object('old', v_old -> v_key, 'new', v_new -> v_key)
                );
            END IF;
        END LOOP;
        IF v_changes <> '{}'::JSONB THEN
            INSERT INTO item_history (item_id, action, actor_id, actor_name, changes)
            VALUES (NEW.id, 'UPDATE', v_actor_id, v_actor_name, v_changes);
        END IF;
        NEW.updated_at := now();
        RETURN NEW;
    ELSIF TG_OP = 'DELETE' THEN
        v_changes := to_jsonb(OLD) - 'created_at' - 'updated_at';
        INSERT INTO item_history (item_id, action, actor_id, actor_name, changes)
        VALUES (OLD.id, 'DELETE', v_actor_id, v_actor_name, v_changes);
        RETURN OLD;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER items_audit_trg
    BEFORE INSERT OR UPDATE OR DELETE ON items
    FOR EACH ROW EXECUTE FUNCTION items_audit();

INSERT INTO users (username, password, role) VALUES
    ('admin',   crypt('admin',   gen_salt('bf', 10)), 'admin'),
    ('manager', crypt('manager', gen_salt('bf', 10)), 'manager'),
    ('viewer',  crypt('viewer',  gen_salt('bf', 10)), 'viewer');
