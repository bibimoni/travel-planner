# Mermaid sources for the family diagrams — what actually works

## The finding (2026-10-20)

`mcp__drawio__import-mermaid` with `mode: "native"` **does not produce UML use-case
notation**. It converts Mermaid *flowchart* syntax into plain mxGraph cells:

| Mermaid construct | What the import makes | What the contract needs |
| --- | --- | --- |
| `A(["label<br/>name"])` | oval with an **empty value** (the `<br/>` label is lost) | oval, ID on line 1, name on line 2 |
| `B["Actor"]` | rectangle | `shape=umlActor` stick figure |
| `subgraph HarmoTrek` | a plain container | boundary titled `HarmoTrek`, white fill, `#333333` stroke |
| `-.->` | dashed edge, no label unless set | dashed open arrowhead + `«include»`/`«extend»` |
| `--->` | arrow, wrong head | hollow triangle (`endArrow=block;endFill=0`) |

So Mermaid is usable as a **readable statement of structure** (which use cases, which
actors, which relationships), but the page must then be normalised to the contract
before it is fit for the report.

## Two viable paths, in order of preference

1. **Generate the page from the inventory** (`scripts/drawio-mcp/gen_usecase_diagrams.py`).
   The inventory already names every use case, its actors and its relations; the
   generator emits contract-correct styles, two-line labels, stick actors, the
   `HarmoTrek` boundary and correctly-directed relationships. This is what the UC-01
   page now uses and what the checker passes against.
2. **Mermaid skeleton + normalisation pass.** Import the Mermaid, then rewrite every
   cell's style, restore labels, convert actor rectangles to `shape=umlActor`, and set
   the boundary title. More moving parts for the same result.

## Rule for tickets 03-12

Do not accept an import as done because `import-mermaid` returned success. The only
acceptance test is:

```
python3 scripts/uc-check/check_uc_consistency.py UC-0N
```

It must report zero problems for the **diagram** half of that family (report rows are
the ticket's separate job). If it reports empty labels, rectangle actors, a wrong
boundary title or missing relationships, the import was not enough — normalise the
page.

## Layout gotcha

Importing a bare `<mxGraphModel>` with `mode: "replace"` keeps only vertices whose
parent is a cell inside that model. Always include the root cells `<mxCell id="0"/>`
and `<mxCell id="1" parent="0"/>` plus the actor and edge cells, or the import
silently drops them and reports success.
