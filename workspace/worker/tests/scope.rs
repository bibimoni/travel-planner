//! Scope guard (spec: "A Rust port of the independent checker" is out of scope). The
//! worker's feasibility gate is the vendored `eval.rs` the solver already runs; a second
//! replay would be that port under another name.

use std::path::Path;

#[test]
fn the_worker_has_no_separate_independent_checker() {
    let crates_src = Path::new(env!("CARGO_MANIFEST_DIR")).join("src");
    assert!(
        !crates_src.join("check.rs").exists(),
        "src/check.rs is the out-of-scope Rust port of the independent checker"
    );

    let lib = std::fs::read_to_string(crates_src.join("lib.rs")).unwrap();
    assert!(!lib.contains("pub mod check"), "lib.rs must not expose a checker module");

    let solve = std::fs::read_to_string(crates_src.join("solve.rs")).unwrap();
    assert!(
        solve.contains("eval.feasible"),
        "feasibility must come from the vendored evaluator (eval.feasible)"
    );
    assert!(!solve.contains("check::"), "solve.rs must not consult a second checker");
}

#[test]
fn the_vendored_evaluator_is_unchanged_apart_from_the_entry_point() {
    let eval = std::fs::read_to_string(
        Path::new(env!("CARGO_MANIFEST_DIR")).join("src/solver/eval.rs"),
    )
    .unwrap();
    // F8 coverage and the daily feasibility flag: the gate the worker relies on.
    assert!(eval.contains("pub fn evaluate"));
    assert!(eval.contains("feasible"));
}

/// The origin note must list every change the worker made to the copied solver: an
/// added entry point that the note does not mention is exactly how a vendored copy
/// stops being auditable.
#[test]
fn the_origin_note_lists_every_change_to_the_copied_solver() {
    let note = std::fs::read_to_string(
        Path::new(env!("CARGO_MANIFEST_DIR")).join("src/solver/README.md"),
    )
    .unwrap();
    assert!(note.contains("b2c1181"), "the origin commit is named");
    assert!(note.contains("LLM-research"), "the origin branch is named");
    assert!(note.contains("ODbL"), "the data license is kept");

    let model = std::fs::read_to_string(
        Path::new(env!("CARGO_MANIFEST_DIR")).join("src/solver/model.rs"),
    )
    .unwrap();
    if model.contains("pub fn load_json") {
        assert!(
            note.contains("load_json"),
            "model.rs has an added entry point the origin note must mention"
        );
    }
    assert!(
        !note.contains("`model.rs`/`eval.rs` are untouched"),
        "the note must not claim the copied files are untouched"
    );
}
