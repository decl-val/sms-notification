CREATE TYPE "provider_type" AS ENUM ('SMS', 'PUSH');

ALTER TABLE "providers" ADD COLUMN "type" provider_type NOT NULL DEFAULT 'SMS';