CREATE TABLE roles (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now (),
    CONSTRAINT roles_name_unique UNIQUE (name)
);

CREATE TABLE permissions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now (),
    CONSTRAINT permissions_name_unique UNIQUE (name)
);

CREATE TABLE role_permissions (
    role_id BIGINT NOT NULL CONSTRAINT role_permissions_role_id_fk REFERENCES roles (id) ON DELETE CASCADE,
    permission_id BIGINT NOT NULL CONSTRAINT role_permissions_permission_id_fk REFERENCES permissions (id) ON DELETE CASCADE,
    CONSTRAINT role_permissions_pk PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE user_roles (
    user_id BIGINT NOT NULL CONSTRAINT user_roles_user_id_fk REFERENCES users (id) ON DELETE CASCADE,
    role_id BIGINT NOT NULL CONSTRAINT user_roles_role_id_fk REFERENCES roles (id) ON DELETE RESTRICT,
    CONSTRAINT user_roles_pk PRIMARY KEY (user_id, role_id)
);

CREATE INDEX role_permissions_permission_id_idx ON role_permissions (permission_id);

CREATE INDEX user_roles_role_id_idx ON user_roles (role_id);