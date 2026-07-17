ALTER TABLE "clients"
ADD CONSTRAINT "clients_balance_non_negative" CHECK ("balance" >= 0);
