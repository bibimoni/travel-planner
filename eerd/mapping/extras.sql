-- Phần cuối migration, viết tay: ràng buộc DBML không diễn đạt được (chỉ mục một phần).

-- NGƯỜI DÙNG: email duy nhất không phân biệt hoa thường.
CREATE UNIQUE INDEX "users_email_lower_unique" ON "users" (lower("email"));

-- THÀNH VIÊN NHÓM: mỗi người chỉ có một lần tham gia đang hiệu lực trong một nhóm.
CREATE UNIQUE INDEX group_members_one_active_stint
  ON group_members (group_id, user_id) WHERE left_at IS NULL;

-- Mỗi chuyến đi có tối đa một chuyến đi tham khảo đang công khai (theo đăng thành).
CREATE UNIQUE INDEX reference_trips_one_public_per_trip
  ON reference_trips (source_trip_id) WHERE status = 'public';

-- Truy vấn không gian theo vị trí địa điểm.
CREATE INDEX places_location_gist ON places USING gist (location);
