ALTER TABLE "templates" DROP CONSTRAINT "fk_template_provider";
ALTER TABLE "templates" DROP COLUMN "active_provider_id";
ALTER TABLE "templates" DROP COLUMN "use_provider_template";
ALTER TABLE "templates" DROP COLUMN "type";

DROP TYPE IF EXISTS "template_type";