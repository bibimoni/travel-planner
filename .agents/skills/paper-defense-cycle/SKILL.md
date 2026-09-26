---
name: paper-defense-cycle
description: Điều phối vòng viết paper Q1 cho repo này (paper/ + reviews/): student viết paper/main.tex và hiện thực thuật toán, supervisor chấm nghiêm (gate REVISE / PASS_TO_DEFENSE), 3 judges defense (hỏi → defender trả lời → verdict), lặp đến khi cả 3 judges PASS. Dùng khi chạy hoặc tiếp tục chu trình sinh viên–giảng viên–hội đồng mô phỏng từ goal gốc (session 01a03ed5, goal e1ba7843).
metadata:
  language: vi+en
  project: travel-planner SPIP paper
---

# Paper defense cycle (orchestrator)

Vòng lặp gốc (goal `e1ba7843`, session `01a03ed5-a3c1-7b71-9488-de345a2533e9`): viết LaTeX paper về method từ proposal, supervisor chấm hướng Q1, 3 judges strict hỏi–chấm, student cải thiện và restart cycle tới khi mọi judge hài lòng. Student được phép spawn companion để implement algorithm / lấy data.

## Roles (skill riêng, dispatch bằng agent/subagent)

| Role | Skill | File sở hữu |
|---|---|---|
| Student (writer + implementer) | `paper-student` | `paper/`, `spip/`, `experiments/`, `data/` |
| Supervisor (grader) | `paper-supervisor` | viết vào `reviews/` (read-only với production) |
| Defender (trả lời judges) | `paper-defender` | `reviews/defense_r{N}_answers.md` |
| Judges ×3 (Theory / Empirical / Data) | không có skill riêng — prompt trực tiếp | `reviews/defense_r{N}_judge{i}_questions.md`, `..._verdict.md` |

Mỗi agent một role, một artifact, một prompt context file (xem `agents/` trong session artifacts cũ để tham chiếu cấu trúc prompt). Orchestrator (phiên chính) không tự viết paper — chỉ dispatch, commit, gate.

## Chu trình

1. **Write:** student viết/sửa `paper/main.tex` (dựa trên `SPEC_CORE.md`, `THESIS_PROPOSAL.md`) + implement `spip/` + chạy `experiments/run_all.py` để sinh `paper/generated/*.tex` (số liệu phải do máy sinh, không gõ tay).
2. **Supervise:** supervisor chấm strict Q1-aspirational → `reviews/supervisor_round{N}.md` với grade /10 và gate `REVISE` hoặc `PASS_TO_DEFENSE`. REVISE → student trả lời/sửa (`reviews/student_response_round{N}.md`), lặp bước 2.
3. **Defense:** khi PASS_TO_DEFENSE → đóng băng production (commit camera-ready, ghi SHA vào mọi file defense). 3 judges độc lập, mỗi judge một phạm vi: **Judge 1 Theory** (proofs, complexity, exactness), **Judge 2 Empirical** (methodology, statistics, baselines), **Judge 3 Data** (provenance, licensing, reproducibility). Mỗi judge viết questions file.
4. **Answer:** defender trả lời tập thể vào `reviews/defense_r{N}_answers.md` (repo frozen — chỉ probe read-only / `/tmp`).
5. **Verdict:** mỗi judge chấm riêng answers của mình → verdict file với quyết định PASS / FAIL. Judge không re-litigate phần supervisor đã resolved trừ khi còn mathematical residue.
6. **Restart:** bất kỳ judge FAIL → student + supervisor revise (`reviews/supervisor_defense_r{N}_revision.md`, `..._rereview.md`, `..._regate.md`), rồi defense round N+1 (questions/answers/verdicts mới, `defense_r2_*`...). Lặp đến khi **cả 3 judges PASS**.

## Quy ước file

- `reviews/` mọi file đánh số round: `supervisor_round{N}.md`, `defense_r{N}_judge{i}_{questions|verdict}.md`, `defense_r{N}_answers.md`, `defense_r{N}_revision_response.md`, `defense_r{N}_camera_ready_response.md`.
- Header mỗi file review: **Artifact** (commit SHA cụ thể), **Scope/Mode**, verdict/gate. Không review "working tree" mơ hồ — luôn pin commit.
- Commit mỗi lần chuyển pha (skeleton, round fix, camera-ready). Không amend lịch sử đã được review pin vào.

## Quy tắc cứng

- Tuân thủ `thesis-report-contract` (đặc biệt mục 2 honesty contract: phân biệt derived / machine-verified / planned; con số phải truy về code+CSV).
- Mọi claim định lượng trong paper phải có artifact máy-kiểm-chứng được (script/test/CSV committed), không "prose-only".
- Subagent không chạy `latexmk` (đua aux file) — build ở phiên chính cuối mỗi pha.
- Không dừng ở một round "đủ tốt": điều kiện kết thúc duy nhất là 3/3 judges PASS.
