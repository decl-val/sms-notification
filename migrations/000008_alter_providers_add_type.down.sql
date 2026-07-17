DROP TYPE provider_type;

ALTER TABLE "providers" ADD COLUMN "type" provider_type NOT NULL DEFAULT 'SMS';