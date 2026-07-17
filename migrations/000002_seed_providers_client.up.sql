INSERT INTO "providers" 
  ("id", "name", "active", "otp_template", "created_at", "updated_at")
VALUES
  (1, 'provider1', true, 'otp', now(), now()),
  (2, 'provider2', false, 'verify', now(), now())
ON CONFLICT ("id") DO UPDATE SET "updated_at" = EXCLUDED.updated_at;

INSERT INTO "clients" ("name", "balance", "api_key", "is_active", "is_vip", "is_express", "created_at", "updated_at")
VALUES
    ('vip_client', 60, 'XgKD7VSvd7UAMmNf2LcsXz13mcE0dFS7UYlE87ld39TcmsQCabMo377jhL4YCPzk', true, true, false, now(), now()),
    ('express_client', 80, 'n59e0xosxQDnJUto4FJDbXFThgsqh8CXprE9E4qATsniqhlqs98fPRtxK70Ax9bd', true, false, true, now(), now()),
    ('vip_express_client', 90, 'FqoBfPO4Ngrx7mCWAicKzt1SsyH3hkeHY2ghKkVI0VPZzaMX85SpXV66SbCilFgH', true, true, true, now(), now()),
    ('activity_client', 600, 'hyDqdTZp5DGeMOLYQL7C8CeUDQ4XmAoiPnaXwf0bbBfKA4pRm7TvupeicM5cjhGy', true, false, false, now(), now())
ON CONFLICT ("name") DO UPDATE SET "updated_at" = EXCLUDED.updated_at, "is_vip" = EXCLUDED.is_vip, "is_express" = EXCLUDED.is_express;

