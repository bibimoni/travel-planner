-- Phần đầu migration, viết tay: extension và kiểu mà dbml2sql không sinh được.
CREATE EXTENSION IF NOT EXISTS postgis;

-- location{lat, lon} của ĐỊA ĐIỂM và ĐỀ XUẤT ĐỊA ĐIỂM.
CREATE DOMAIN geo_point AS geography(Point, 4326);
