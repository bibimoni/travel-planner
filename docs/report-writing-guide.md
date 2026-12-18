# Report writing guide

The report in `report/` is a capstone thesis. It describes HarmoTrek as it is: a reader opens
it to learn what the system is, how it works and why it was designed that way. Write every
sentence for that reader.

## Tone

- **Describe the system, not the work.** State what a component is and does. Keep the
  history of the project (who wrote it, what was renamed, what changed) out of the text.
- **Say what a thing is.** Define a component by its role, never by what it is not.
- **Keep the text self-contained.** Define a term in one plain sentence. The text never
  refers to itself ("Trong báo cáo, …") or to earlier drafts.
- **Use present tense and active voice.** "Bộ điều phối sinh một tiến trình Pi cho mỗi lượt",
  not "Nhóm đã viết một chương trình để sinh tiến trình Pi".
- **Mention the team only for a design decision the thesis evaluates**, for example a
  comparison of options or a measurement plan.
- **Mark what is unmeasured.** A result that does not exist yet says "chưa có".

| Avoid | Write |
|---|---|
| Bộ điều phối là chương trình do nhóm viết, bao quanh Harness. | Bộ điều phối là một tiến trình Node.js chạy liên tục trong sandbox, nằm giữa Gin API và Pi. |
| Bộ điều phối không phải là Harness. Harness là Pi. | Harness là Pi. |
| Trong báo cáo, Harness là Pi. | Trong HarmoTrek, Harness là Pi. |
| Pi không hỗ trợ AG-UI nên nhóm tự viết lớp chuyển. | Pi không hỗ trợ AG-UI sẵn, nên lớp chuyển dùng kiểu dữ liệu của `@ag-ui/core`. |

## Vocabulary

- **Harness** is Pi, the agent harness that runs the loop between the language model and the
  tools. **Bộ điều phối** (orchestrator) is the Node.js process that claims runs from the Gin
  API, starts one Pi process per run and relays AG-UI events. Use each word for one thing.
  Rationale for Node.js: Mục "Bộ điều phối (Node.js)" in `phan-tich-thiet-ke.tex`.
- **Lần chạy** is one execution of the AI agent (English: run). "Lượt" is not used for it;
  "lần lượt" (respectively) and "số lượt đánh giá" (number of reviews) keep their usual meaning.
- Diagram names are Vietnamese in headings, captions and prose: "lược đồ hoạt động",
  "lược đồ lớp". Captions read "Lược đồ hoạt động: …". Figure labels are Vietnamese; product
  and component names (Gin API, Rust worker, Synapse) keep their names.
- The AI design chapter names behaviour, not API endpoints or variable names.

## Diagrams

- One activity diagram per use case. A use case with several channels is one diagram that
  branches at the first step. Rules: `docs/UML/activity-diagram-rules.md`.
- The diagram follows what the app does. Where the use-case table and the app differ, the app
  wins and the difference goes in the review notes.

## Before committing a report change

1. After a global rename, read each changed sentence: a replaced word can make it
   self-referential ("A là A").
2. Build into a scratch directory (`latexmk -pdf -outdir=<scratch> main.tex`). A
   `latexmk -pvc` watcher can run in `report/` and leave stale generated files that fail
   the in-place build.
3. Read a file before overwriting it, and stage only the files the change touches.
   `report/main.pdf` stays out of the commit.
4. Commit subjects are lowercase conventional commits (`docs(report): …`).
