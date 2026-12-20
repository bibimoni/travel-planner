# Use-case contract

Rules for writing HarmoTrek's use cases, their diagrams and their report specifications. Terms are defined in [`CONTEXT.md`](../../CONTEXT.md). This replaces the earlier contract; the decisions it recorded are superseded by the 2026-10-20 revamp.

## 1. What counts as a use case

- **One use case = one user unit of work.** Each has its own trigger, permissions, main flow and observable outcome.
- **Split two unlike paths.** If "Làm A và B" has two paths that are not alike, make two use cases.
- **Merge near-identical paths.** If two operations differ only in target or permission check, keep one use case and state the difference in its flow. Examples: re-inviting people from a previous chuyến đi or searching by e-mail; removing one's own kept phương án or any of them.
- **No use case for system actions.** Sending notifications, reminders, solver runs, LLM extraction and checking are steps inside user flows.
- **No use case for gestures or entry points.** Map gestures, buttons and slash commands are steps inside the flow they start. A planning action reached from the chuyến đi screen or from a slash command in the chat is one use case.
- **Data organisation stays out of use cases.** For example, that a nhóm is created only together with its chuyến đi, and that every nhóm has exactly one hội thoại, belongs in `CONTEXT.md`, not in any flow.

## 2. Actors

| Actor | Kind | Notes |
| --- | --- | --- |
| Khách | primary | Not signed in. |
| Khách du lịch | primary | Signed-in user. |
| Phó nhóm | primary | Specializes Khách du lịch. |
| Trưởng nhóm | primary | Specializes Phó nhóm. |
| ADMIN | primary, abstract | Admin role tied to the account, not to a nhóm. Its two children are disjoint. |
| Business Admin | primary | Specializes ADMIN. Places, place proposals, reference trips. |
| System Admin | primary | Specializes ADMIN. Errors, logs, metrics, traces; grants and revokes admin roles and locks accounts. The first System Admin is seeded at setup. |
| Google | secondary | Identity provider for Google sign-in. |
| Sentry | secondary | Hosted error tracker (sentry.io) used by UC-10-0005. |

- **Group roles are per nhóm.** Generalization on a diagram is a drawing convention. Each specification states that its role applies within the nhóm concerned; for a chuyến đi that is its own nhóm. Admin roles belong to the account.
- **Not actors:** Thành viên and Người được mời (roles in prose), and the system's internal parts (LLM, solver, checker, notification sender).

## 3. Relationships

- **Association:** actor to use case only.
- **«include»:** the base use case always runs the included one. Planning use cases do not include *Gửi yêu cầu đến hệ thống* (UC-05-0007): they work from the chuyến đi screen, and the chat is only another entry point.
- **«extend»:** optional behaviour inserted into a base use case that is complete without it. State the condition in a note on the edge when it is not obvious.
- **Generalization:** between use cases or between actors. The child is a special case of the parent.
- **No "happens next" arrows.** A relationship never means "this happens after that".

## 4. Diagram notation (UML 2.x, draw.io)

Sources: uml-diagrams.org pages on use cases, include, extend and the notation reference.

| Element | Notation | draw.io style |
| --- | --- | --- |
| System boundary | Rectangle; name **HarmoTrek** in its top corner; use cases inside, actors outside | `rounded=0;fillColor=#fff2cc;strokeColor=#d6b656;verticalAlign=top;fontFamily=Arial;fontSize=20;` |
| Use case | Ellipse; ID on the first line, name below | `ellipse;whiteSpace=wrap;html=1;fillColor=#1ba1e2;strokeColor=#006EAF;fontColor=#ffffff;fontFamily=Arial;fontSize=18;` |
| Abstract use case | Same as use case, name in italics | add `fontStyle=2;` |
| Actor | Stick figure, label below | `shape=umlActor;verticalLabelPosition=bottom;verticalAlign=top;html=1;outlineConnect=0;fillColor=none;strokeColor=#344054;fontFamily=Arial;fontSize=18;` |
| Association | Solid line, no arrowhead | `endArrow=none;html=1;strokeColor=#344054;` |
| Generalization | Solid line, hollow triangle at the parent; source = child, target = parent | `endArrow=block;endFill=0;endSize=12;html=1;strokeColor=#344054;` |
| «include» | Dashed line, open arrowhead at the included use case; source = base | `dashed=1;endArrow=open;endFill=0;html=1;strokeColor=#344054;` label `«include»` |
| «extend» | Dashed line, open arrowhead at the base use case; source = extension | `dashed=1;endArrow=open;endFill=0;html=1;strokeColor=#344054;` label `«extend»` |

Every page uses only these styles. No per-family colours, no author notes, no shapes outside a boundary except actors.

**Documented deviations in the old generator (`scripts/drawio-mcp/gen_usecase_diagrams.py`).** The pages now in `usecasedacn.drawio` (2026-10-24) use the table above exactly (`endSize=12`, plain `dashed=1`). The old generator, if it is used again, differs in two values that are equivalent notation:

- Generalization uses `endSize=16` where the table says 12. Both draw the same hollow triangle; only its size differs.
- «include» and «extend» use `dashPattern=5 5`, an explicit dash pattern instead of the default. The line is still dashed, so the notation reads the same.

Anything else in the generator must match the table exactly. Changing either value above means changing this paragraph in the same commit.

## 5. Diagram organisation

- **The overview (UC tổng)** is detailed: it shows every use case of UC-01–UC-10 with its actors, the actor generalizations and every «include»/«extend» stated in the specifications. The page "UC tổng" holds all of it in one boundary, with each use case and each actor drawn once, and is the report figure. The pages "UC tổng (1/2)" (UC-01–UC-05) and "UC tổng (2/2)" (UC-06–UC-10) split the same content in two; the report shows them after the one-page figure. UC-11 has only its family page.
- **Every relation drawn is stated in a specification table.** If no table states a relation, the diagram does not draw it.
- **One page per family.** Each page has exactly one boundary, titled "UC-xx — <tên họ> (UC-xx-0001–UC-xx-nnnn)".
- **A use case on another family's page** may appear only as the target of a relationship. It keeps its own ID.

## 6. Numbering

- **Families:** UC-01 … UC-nn.
- **Use cases:** UC-xx-yyyy, where xx is the family and yyyy the sequence.
- **Same ID everywhere.** IDs are identical in the inventory, diagram and report.
- **Renumbering is allowed** until the inventory is approved; after that, IDs are fixed.

## 7. Specification in the report

- **One table per use case**, in Appendix A (`report/Sections/phu-luc-use-case.tex`). It uses the 10-row template in `.agents/skills/thesis-report-contract/SKILL.md` §7: Use Case ID, Use Case Name, Description, Actor, Pre-Condition, Trigger, Basic Flow, Alternative Flow, Post-Condition, Exception Flow.
- **Language:** Vietnamese, following that skill's writing rules.
- **US and FR codes** are traced in `docs/UML/usecases_inventory.md`, not in the specification table. A use case with no source story is marked so there until the requirements tables are updated.
- **Limits** (a file size, how long a link lasts) are written in the step that applies them. Security and performance requirements stay in the NFR table.
