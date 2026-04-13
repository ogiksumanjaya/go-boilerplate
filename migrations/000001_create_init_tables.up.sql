CREATE TABLE organizations (
    id         BIGSERIAL    PRIMARY KEY,
    code       VARCHAR(10)  NOT NULL UNIQUE,
    name       VARCHAR(255) NOT NULL,
    address    TEXT,
    phone      VARCHAR(20),
    email      VARCHAR(255),
    logo_url   TEXT,
    is_active  BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE users (
    id                    BIGSERIAL    PRIMARY KEY,
    org_id                BIGINT       NOT NULL REFERENCES organizations(id),
    code                  VARCHAR(10)  NOT NULL UNIQUE,
    name                  VARCHAR(255) NOT NULL,
    email                 VARCHAR(255) NOT NULL UNIQUE,
    password_hash         TEXT         NOT NULL,
    force_password_change BOOLEAN      NOT NULL DEFAULT TRUE,
    role                  VARCHAR(20)    NOT NULL DEFAULT 'employee', -- super_admin, admin, employee
    is_active             BOOLEAN      NOT NULL DEFAULT TRUE,
    last_login_at         TIMESTAMPTZ,
    created_at            TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at            TIMESTAMPTZ
);

CREATE TABLE password_reset_tokens (
    id         BIGSERIAL    PRIMARY KEY,
    user_id    BIGINT       NOT NULL REFERENCES users(id),
    token      VARCHAR(255) NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ  NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE audit_logs (
    id          BIGSERIAL    PRIMARY KEY,
    org_id      BIGINT       NOT NULL REFERENCES organizations(id),
    user_id     BIGINT       NOT NULL REFERENCES users(id),
    action      VARCHAR(100) NOT NULL,
    table_name  VARCHAR(100) NOT NULL,
    record_id   BIGINT,
    old_data    JSONB,
    new_data    JSONB,
    ip_address  VARCHAR(50),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_organizations_code       ON organizations(code);
CREATE INDEX idx_organizations_deleted_at ON organizations(deleted_at) WHERE deleted_at IS NULL;

CREATE INDEX idx_users_code               ON users(code);
CREATE INDEX idx_users_org_id             ON users(org_id);
CREATE INDEX idx_users_email              ON users(email);
CREATE INDEX idx_users_org_role           ON users(org_id, role);
CREATE INDEX idx_users_deleted_at         ON users(deleted_at) WHERE deleted_at IS NULL;

CREATE INDEX idx_pwd_reset_token          ON password_reset_tokens(token);
CREATE INDEX idx_pwd_reset_user           ON password_reset_tokens(user_id);

CREATE INDEX idx_audit_logs_org_id        ON audit_logs(org_id);
CREATE INDEX idx_audit_logs_user_id       ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_table_record  ON audit_logs(table_name, record_id);
CREATE INDEX idx_audit_logs_created_at    ON audit_logs(created_at);

