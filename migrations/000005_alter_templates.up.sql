CREATE TYPE "template_type" AS ENUM ('OTP', 'SMS');

ALTER TABLE "templates" ADD COLUMN "active_provider_id" BIGINT NOT NULL;
ALTER TABLE "templates" ADD CONSTRAINT "fk_template_provider" FOREIGN KEY ("active_provider_id") REFERENCES "providers"("id");
ALTER TABLE "templates" ADD COLUMN "use_provider_template" BOOLEAN DEFAULT NULL;
ALTER TABLE "templates" ADD COLUMN "type" template_type DEFAULT NULL;