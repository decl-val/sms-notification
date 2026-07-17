ALTER TYPE "sms_status" ADD VALUE IF NOT EXISTS 'processing';
ALTER TYPE "sms_status" ADD VALUE IF NOT EXISTS 'retry';
ALTER TYPE "sms_status" ADD VALUE IF NOT EXISTS 'expired';
