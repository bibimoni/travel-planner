# Pattern for tickets 03-12 (proven on UC-01)

## Diagram
1. Build the page spec from the inventory rows for the family, using
   `scripts/drawio-mcp/gen_usecase_diagrams.py` (`mxfile(spec)`), NOT Mermaid —
   see `mermaid/README.md` for why native import is not enough.
2. Import the **whole** `<mxGraphModel>` (root cells `0` and `1` included, plus
   actor and edge cells) with:
   `mcp__drawio__import-diagram`, `format: xml`, `mode: replace`,
   `target_page: {id: <family page id>}`.
   Importing a partial model silently drops cells and still reports success.
3. The page title must be `UC-xx — <tên> (UC-xx-0001–UC-xx-nnnn)`. Rename with
   `mcp__drawio__rename-page` if the import leaves the old name.
4. Generalization edges carry **no label**; «include»/«extend» carry the
   guillemet label.
5. Sync the document down to `docs/UML/diagrams/usecasedacn.drawio` (the repo
   copy) so the check can read it.

## Requirements
- New FR/US IDs continue from the current maximum (FR-53, US-60 after UC-01).
- Reworded entries keep their ID. Never delete an FR row: an FR dropped by
  accident (FR-04 was) breaks every table that cites it.
- Every new US cited by an FR must also be **defined** as a row in the user
  story longtable, not just mentioned.

## Appendix
- One `\subsubsection` per use case, Name row equal to the title.
- Table form: `table[H]` + `tabularx` with the 12 `\textbf{...}` rows in order,
  then `\FloatBarrier`.
- Family figure: `report/Pictures/UC-xx-<slug>.png`, width `0.877\linewidth`.
- Do not hard-code family or use-case counts in the introduction (ticket 13).

## Verification (the only gate that counts)
```
python3 -m unittest discover -s scripts/uc-check -p "test_*.py"
python3 scripts/uc-check/check_uc_consistency.py UC-0N   # must say 0
```
Do not run latexmk from a subagent.
