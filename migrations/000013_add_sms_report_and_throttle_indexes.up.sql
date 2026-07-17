CREATE INDEX IF NOT EXISTS "idx_sms_client_created_at"
    ON "sms" ("client_id", "created_at" DESC);

CREATE INDEX IF NOT EXISTS "idx_sms_status_updated_at"
    ON "sms" ("status", "updated_at" DESC);

CREATE INDEX IF NOT EXISTS "idx_sms_client_status_created_at"
    ON "sms" ("client_id", "status", "created_at" DESC);
