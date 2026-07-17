ALTER TABLE "templates" ADD COLUMN "use_provider_template" BOOLEAN DEFAULT NULL;
CREATE TABLE IF NOT EXISTS "provider_templates" (
    "id" BIGSERIAL PRIMARY KEY,
    "provider_id" BIGINT NOT NULL,
    "template_id" BIGINT NOT NULL,
    "code" VARCHAR(20) NOT NULL,
    "created_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT "fk_pt_provider" FOREIGN KEY ("provider_id") REFERENCES "providers"("id"),
    CONSTRAINT "fk_pt_template" FOREIGN KEY ("template_id") REFERENCES "templates"("id"),
    UNIQUE ("provider_id", "template_id", "code")
);
