BEGIN;

-- Đề xuất có từ trước không ghi lịch trình gốc nên không áp dụng được nữa.
UPDATE "adjustments" SET "status" = 'expired' WHERE "status" = 'pending';

ALTER TABLE "adjustments"
  ADD COLUMN "proposed_by" uuid REFERENCES "travelers" ("user_id") DEFERRABLE INITIALLY IMMEDIATE,
  ADD COLUMN "base_plan_id" uuid REFERENCES "itinerary_plans" ("itinerary_id") DEFERRABLE INITIALLY IMMEDIATE,
  ADD COLUMN "day_no" int,
  ADD COLUMN "note" text,
  ADD COLUMN "changes" jsonb NOT NULL DEFAULT '[]',
  ADD COLUMN "posted_at" timestamptz,
  ADD CONSTRAINT "adjustments_pending_complete"
    CHECK (status <> 'pending' OR (proposed_by IS NOT NULL AND base_plan_id IS NOT NULL AND day_no IS NOT NULL));

COMMENT ON COLUMN "adjustments"."proposed_by" IS 'người gửi';
COMMENT ON COLUMN "adjustments"."base_plan_id" IS 'lịch trình đang có hiệu lực khi gửi; plan_id là bản sao đã sửa của nó';
COMMENT ON COLUMN "adjustments"."day_no" IS 'ngày có chặng thay đổi';
COMMENT ON COLUMN "adjustments"."note" IS 'ghi chú riêng; chỉ người gửi và Trưởng nhóm đọc được';
COMMENT ON COLUMN "adjustments"."posted_at" IS 'lúc tin nhắn tóm tắt tới được hội thoại; trống thì người gửi đăng lại';

CREATE INDEX "adjustments_trip_idx" ON "adjustments" ("trip_id", "created_at");
-- Mọi lần đọc phương án đều hỏi nó có phải bản sao của một đề xuất không. Đề xuất cũ không có bản sao: nhiều dòng
-- có thể cùng trỏ tới một phương án đã giữ.
CREATE UNIQUE INDEX "adjustments_plan_unique" ON "adjustments" ("plan_id") WHERE "base_plan_id" IS NOT NULL;

COMMIT;
