# Activity diagram rules

The rules every activity diagram in this repo (`docs/UML/diagrams/activity.drawio`,
report figures `report/Pictures/activity/*.png`) must follow. Use it to write a diagram
and to review one: a review checks **every node, edge, guard and label** against these
rules and the use-case spec the diagram draws.

Sources. The UML rules (U-*) follow OMG UML 2.5.1, clause 15 "Activities", as
paraphrased by uml-diagrams.org (the OMG PDF is not reachable from our tools):

- <https://www.uml-diagrams.org/activity-diagrams.html> (edges, partitions, connectors)
- <https://www.uml-diagrams.org/activity-diagrams-controls.html> (initial, final, decision, merge, fork, join)
- <https://www.uml-diagrams.org/activity-diagrams-actions.html> (actions)

The house rules (H-*) are this project's conventions on top of UML.

## UML rules

### Nodes

- **U-1 Action.** A round-cornered rectangle with the action's name inside. The name is
  a verb phrase ("Kiểm tra trạng thái chuyến đi"), never a state ("Đã kiểm tra").
- **U-2 Initial node.** A small solid circle. It has no incoming edge and starts the flow.
- **U-3 Activity final.** A solid circle inside a hollow circle. Reaching it stops the whole
  activity. It has no outgoing edge. A diagram may have more than one.
- **U-4 Flow final.** A circle with an X. It ends only the flow that reaches it; use it when
  other flows must keep running. (Our use cases rarely need it.)
- **U-5 Decision.** A diamond with **one** incoming edge and two or more outgoing edges.
  A token leaves on exactly one outgoing edge.
- **U-6 Merge.** A diamond with two or more incoming edges and **one** outgoing edge.
  It joins alternative flows; it never waits for (synchronises) flows.
- **U-7 Fork / join.** A bar. Fork: one in, several out, all run concurrently. Join: several
  in, one out, waits for all. Use them only for real concurrency.
- **U-8 No implicit join or fork.** An action has exactly one incoming and one outgoing edge.
  Several flows arriving at an action go through a merge first (several edges into an
  action would mean "wait for all"); several flows leaving an action go through a decision
  or a fork.
- **U-9 Combined decision/merge.** UML allows one diamond to act as merge and decision.
  We do not use it (see H-6).

### Edges and guards

- **U-10 Control flow.** A line with an open arrowhead from source to target. Every edge
  connects two nodes of the same activity; no edge dangles.
- **U-11 Guard.** A guard is a condition in square brackets, written **on the edge it
  guards**, next to the start of that edge. Only edges leaving a decision carry guards.
- **U-12 Exclusive and complete guards.** The guards on one decision must not overlap, so
  each token can take only one edge, and together they must cover every case that the
  spec allows. `[else]` may guard at most one edge.
- **U-13 Connector.** A small circle with a name. A connector pair with the same name stands
  for one edge broken in two: one connector has exactly one incoming edge, its partner
  exactly one outgoing edge. Use it for a long loop that would cross other edges.

### Partitions (swimlanes)

- **U-14 Partition.** A swimlane groups the nodes of one participant. A node placed in a
  lane is performed or decided by that participant.

### Interruption

- **U-15 Accept event action.** A concave pentagon (rectangle with a notch on the left)
  naming the event, e.g. "Hủy yêu cầu". Inside an interruptible region it needs no
  incoming edge: it is ready while the region is active.
- **U-16 Interruptible region.** A dashed round-cornered rectangle around the nodes that
  an event can cut short. An interrupting edge (drawn as a lightning-bolt arrow) leaves
  the region; when a token takes it, every flow inside the region stops. Use it for
  "the user may cancel while the system is working" instead of a decision.

## House rules

- **H-1 Lanes.** The first lane is the actor (e.g. "Khách du lịch"), the next is
  "Hệ thống HarmoTrek"; AI parts get their own lanes ("Mô hình ngôn ngữ",
  "Bộ giải và bộ kiểm tra") only when they act. The pool's title is the use-case name.
- **H-2 Who decides, who acts.** Each action and each decision sits in the lane of the
  participant who performs or makes it. A choice the user makes (which button or channel,
  continue or cancel, which plan to keep) is a decision in the user's lane. A check the
  system makes is a decision in the system lane. The system never re-asks which channel
  or button the user chose; split the flow where the user chooses. A system decision may
  test data recorded earlier (e.g. the "báo cho nhóm" box the user ticked, or where a
  request came from), with a guard that names the data, never a user action like
  "[Nút bấm]".
- **H-3 Follows the real user workflow.** The diagram draws what the user actually does
  and sees in HarmoTrek: the screens, buttons and dialogs of the web app
  (`workspace/frontend`) and what the Gin API, Harness and worker do in response
  (`workspace/server`, `workspace/harness`). The use-case spec in
  `report/Sections/phu-luc-use-case.tex` names the steps; where the spec and the app
  disagree, the app wins and the review lists the difference. Every user choice, every
  system check and every error, cancel and "nothing found" outcome the app has appears,
  with where it leads (continues, loops back, or ends). Labels name the step, not the
  whole spec sentence.
  Level of detail: draw the use case's outcomes, not plumbing. Leave out failures to load
  a screen and their retry buttons, input length limits, toasts, and how the frontend
  stores state. Where a step is only a frontend mock of a designed feature (e.g. a regex
  standing in for the language model), draw the designed behaviour the use-case spec
  describes and list the mock in the review as a spec-vs-app difference, not a finding.
- **H-4 Vietnamese labels** for actions, guards, lanes and title; same wording as the spec
  where possible.
- **H-5 Guards are edge labels.** A guard is the label of its edge (draw.io edge value),
  not a free text box, so it moves with the edge and cannot drift away from it.
- **H-6 Separate merge and decision.** A merge diamond is never also a decision.
- **H-7 Layout.** Flow runs top to bottom. Edges are orthogonal, do not cross each other,
  do not pass through nodes, and do not overlap other edges. Labels do not overlap nodes,
  edges or other labels, and text fits inside its shape.
- **H-8 Ends.** Every path reaches an activity final node. Use several final nodes when one
  shared final would need long or crossing edges.
- **H-9 Style.** Actions: `rounded=1` (slight rounding); decisions/merges: plain rhombus,
  30x30; pool and lanes: square swimlanes; font size 12; edges end in an open arrowhead.
- **H-10 One diagram per use case.** A use case with several channels (e.g. a button
  dialog and a chat) is one diagram: the user's first step is a decision with one guard
  per channel. Each branch keeps only the steps its channel has (never give a channel a
  choice it lacks). Branches merge only where the work is genuinely the same (e.g. the
  solver run). If the channels then handle the result differently, the system splits
  ONCE right after the shared steps, on the request's recorded origin (guards such as
  "[Yêu cầu từ hộp thoại]" / "[Yêu cầu từ hội thoại AI]"), and each branch draws its own
  outcomes in the right lanes. Do not merge and re-split repeatedly, and do not hide a
  different participant's action inside another lane's label.

## Review procedure

1. List every node (id, kind, lane, label) and every edge (source, target, guard).
2. Check each node against U-1..U-9, U-13..U-16 and H-2, H-4, H-6, H-9, H-10.
3. Check each edge against U-8, U-10..U-12 and H-5.
4. Walk the real workflow (H-3) step by step, including every user choice, error,
   cancel and "nothing found" outcome, and find the nodes and edges that draw it; then
   map each use-case spec step to them and list where spec and app differ.
5. Look at the rendered PNG for H-7 and H-8.
6. Score 100 minus the deductions; a single violation of any rule costs at least 1 point.
   Only a diagram with no violation scores 100/100.
