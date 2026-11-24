# Cập nhật CONTEXT.md

Status: resolved
Blocked by: —

Theo mục "CONTEXT.md" trong `../spec.md`: hai vai trò quản trị (System Admin, Business Admin), bỏ Siêu quản trị viên, và ghi chú thành viên nhóm tính theo từng lần tham gia. Giữ đúng văn phong và định dạng glossary hiện có (thuật ngữ tiếng Việt là chuẩn, tiếng Anh chỉ chú thích).

## Done khi
- CONTEXT.md không còn nhắc Siêu quản trị viên, Quản trị viên hay Quản trị hệ thống theo mô hình ba vai trò.

## Comments

CONTEXT.md: "People and roles" now has two admin roles, System Admin (seeded or created by another System Admin; grants/revokes admin roles, locks accounts, monitors; no business data) and Business Admin (places, proposals, reference trips). Siêu quản trị viên, Quản trị viên and Quản trị hệ thống removed; "reviewed by a Quản trị viên" became Business Admin.
Added a per-stint membership note under Nhóm. grep finds no remaining old role names.
