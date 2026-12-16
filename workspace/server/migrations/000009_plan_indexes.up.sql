BEGIN;

-- Phương án đã giữ của một chuyến đi, theo thứ tự giữ (UC-07-0002 list, UC-07-0004 view).
CREATE INDEX "itinerary_plans_kept_idx" ON "itinerary_plans" ("trip_id", "kept_at") WHERE "kept_by" IS NOT NULL;
-- Mỗi chuyến đi một thứ tự: nhiều bản API cùng giữ phương án vẫn đánh số đúng một lần.
CREATE UNIQUE INDEX "itinerary_plans_kept_seq_unique" ON "itinerary_plans" ("trip_id", "kept_seq") WHERE "kept_seq" IS NOT NULL;
-- Kết quả của một yêu cầu, để ảnh chụp yêu cầu đọc lại được phương án của nó.
CREATE INDEX "itinerary_plans_request_idx" ON "itinerary_plans" ("request_id");
-- Một yêu cầu có tối đa một phương án: chỉ mục một phần thay cho cột UNIQUE để migration sinh từ dbml không đổi.
CREATE UNIQUE INDEX "system_requests_one_plan" ON "system_requests" ("itinerary_id") WHERE "itinerary_id" IS NOT NULL;
-- Vòng thu kết quả: các lần giải còn chờ, và các lần đã quá hạn (quét theo hạn).
CREATE INDEX "itinerary_plans_pending_idx" ON "itinerary_plans" ("solve_deadline_at") WHERE "solve_status" = 'queued';

COMMIT;
