# Ánh xạ EERD → quan hệ (PostgreSQL)

| Tệp | Vai trò |
|---|---|
| `schema.dbml` | Lược đồ quan hệ, nguồn duy nhất. Sửa ở đây. |
| `prelude.sql` | Viết tay: `postgis`, domain `geo_point`. |
| `extras.sql` | Viết tay: chỉ mục một phần mà DBML không diễn đạt được. |
| `build.sh` | Sinh `workspace/server/migrations/000001_init_schema.{up,down}.sql` bằng `dbml2sql` (@dbml/cli 11.1.0). Migration viết tay từ `000002_…` trở đi nằm cùng thư mục, không do script sinh. |
| `mermaid.py` | Sinh `mermaid/all.mmd` (toàn bộ 72 bảng, 118 khóa ngoại) và `mermaid/trang-N.mmd` (mỗi trang EERD một tệp, chỉ vẽ khóa ngoại đi ra). Đã đẩy lên Drive thành các trang `Quan hệ 1`–`Quan hệ 8`. |
| `drawio.py` | Sinh `drawio/all.drawio`: toàn bộ lược đồ có bố cục (mỗi trang EERD một vùng màu, bảng kiểu Mermaid "kiểu \| tên \| khóa", khóa ngoại khác vùng nét đứt). Là nội dung trang `Quan hệ 0. Toàn bộ` trên Drive. |
| `schema_model.py` | Bộ đọc `schema.dbml` dùng chung cho `mermaid.py` và `drawio.py`. |
| `smoke.sql` | Kiểm thử khói: chèn một chuyến đi mẫu, kiểm tra 12 ràng buộc từ chối dữ liệu sai, rồi ROLLBACK. |

```sh
eerd/mapping/build.sh                                         # sinh lại workspace/server/migrations/000001_*
python3 eerd/mapping/mermaid.py                               # sinh lại sơ đồ Mermaid
python3 eerd/mapping/drawio.py                                # sinh lại sơ đồ toàn bộ (draw.io)
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f workspace/server/migrations/000001_init_schema.up.sql
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f eerd/mapping/smoke.sql
```

Cơ sở dữ liệu cần extension PostGIS. Tên tệp migration theo quy ước `golang-migrate` (ở `workspace/server/migrations/`) (`NNNNNN_name.up.sql` / `.down.sql`), chạy được bằng `psql`.

Ghi chép quá trình ánh xạ nằm ở `.scratch/eerd-mapping/record.md` (chỉ có trên máy cục bộ, không đưa lên git).
