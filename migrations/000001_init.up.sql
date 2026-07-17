CREATE TYPE "sms_status" AS ENUM ('pending', 'sent', 'success', 'fail');

CREATE TABLE IF NOT EXISTS "providers" (
    "id" BIGSERIAL PRIMARY KEY,
    "name" VARCHAR(50) DEFAULT NULL,
    "active" BOOLEAN DEFAULT NULL,
    "otp_template" TEXT,
    "created_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS "templates" (
    "id" BIGSERIAL PRIMARY KEY,
    "code" VARCHAR(100) DEFAULT NULL UNIQUE,
    "content" TEXT,
    "params" TEXT,
    "created_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS "clients" (
    "id" BIGSERIAL PRIMARY KEY,
    "balance" BIGINT NOT NULL,
    "name" VARCHAR(255) NOT NULL UNIQUE,
    "api_key" VARCHAR(255) NOT NULL UNIQUE,
    "is_active" BOOLEAN DEFAULT NULL,
    "is_vip" BOOLEAN DEFAULT FALSE,
    "is_express" BOOLEAN DEFAULT FALSE,
    "created_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS "sms" (
    "id" BIGSERIAL PRIMARY KEY,
    "mobile" VARCHAR(20) DEFAULT NULL,
    "client_id" BIGINT DEFAULT NULL,
    "template_id" BIGINT DEFAULT NULL,
    "content" TEXT,
    "status" sms_status DEFAULT NULL,
    "provider_id" BIGINT DEFAULT NULL,
    "created_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "expires_at" TIMESTAMP NULL DEFAULT NULL,
    CONSTRAINT "fk_sms_provider" FOREIGN KEY ("provider_id") REFERENCES "providers"("id"),
    CONSTRAINT "fk_sms_client" FOREIGN KEY ("client_id") REFERENCES "clients"("id"),
    CONSTRAINT "fk_sms_template" FOREIGN KEY ("template_id") REFERENCES "templates"("id")
);