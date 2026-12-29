# GCSL autocomplete

The editor's Auto hints switch controls automatic suggestions and remembers
the preference locally. Ctrl+Space works even when the switch is off.
Enter keeps the normal newline behavior and dismisses any pending suggestion.
After two letters and a 300 ms pause, typing can show a single inline word
ending. Automatic hints never open the menu, replace typed text or insert
parameters and blocks. Tab accepts the hint and Esc dismisses it.

Ctrl+Space explicitly opens the menu. The selected block appears inline as ghost
text. The arrow keys update the preview. Tab commits the block and Esc clears
it without changing the document. Character builds, missing equipment and
simulation setup are grouped separately. Setup skips existing directives and
only adds hurt if explicitly requested.
The preview always runs locally, including when the main executor uses a server.

## Upstream updates

All Go additions live in new files. No changes to ordinary Run, ReadyCheck,
character implementations, parser or evaluator are required.

- pkg/simulation/autocomplete.go is the only bridge into unexported simulation
  phases. When updating upstream, verify initialize, queuePhase, the evaluator
  handshake and the queue boundary in skipUntilCanQueue.
- pkg/autocomplete/session.go owns editor-only cores and availability checks.
  Review the queue validity, stamina, swap and airborne rules against
  pkg/core/player/exec.go after changes to the player. Never call ReadyCheck
  for hypothetical actions because it emits failure events.
- cmd/wasm/autocomplete.go registers autocompleteBatch independently of main.
  Regenerate public/main.wasm after merging Go changes. The binary is tracked
  by this project. Resolve binary conflicts by rebuilding from merged source.
- The shared Editor receives only an optional completion source. The Ace adapter
  installs it on one editor instance. KQMSim wires it in UI.tsx. All model,
  worker and scheduling code is under src/autocomplete in KQMSim.

Run from repository root with the toolchain from go.mod and Node 24+.

    go test ./pkg/autocomplete
    node ui/packages/kqmsim/scripts/build-wasm.mjs
    node --test ui/packages/kqmsim/scripts/test-autocomplete.mjs
    cd ui
    pnpm --filter @gcsim/kqmsim typecheck
    pnpm --filter @gcsim/kqmsim build

Use the native host GOOS and GOARCH for go test. The build script sets
js/wasm for the binary. The Node suite checks the actual shipped WASM.

## Live name index

cmd/wasm/autocomplete_catalog.go exposes autocompleteCatalog() in the same
WASM as the simulator. The editor worker requests it once at startup. The
source of truth is the parser's shortcut maps, grouped by canonical key.
Weapon compatibility comes from catalog.CharacterMap and catalog.WeaponMap.
The UI uses the installed game translations for lookup and captions. Only
recognized GCSL tokens are inserted. A name can be replaced between quotes
without touching level, refinement, artifact count or the next statement.

After an upstream catalog update, regenerate upstream data as usual and
rebuild main.wasm. Neither the predictor nor a manual list needs updating
for new names. The shipped-WASM tests verify index coverage and aliases.

## Session protocol

The predictor loads model.json on demand. It contains aliases, frequent builds,
options, team membership and action sequences learned from 6,058 distinct
configs in the KQM catalog (db.kqm.gg). It can be replaced independently with
JSON matching the Model type. No training database is needed at runtime.

One dedicated worker instantiates the same main.wasm URL as the main app.
Send a JSON string with head (completed code before the cursor) and candidates
(deduplicated one-action commands). A trailing combo comma is provisionally
closed. Results contain Allowed, Frame for seed 1 and Mode.

- reset builds a preview per seed (1 and 37) and runs to the first cursor visit.
- advance evaluates only appended literal actions, combo tails and simple waits
  or delays. The cores retain animations, tasks, pending particles and RNG.
- cached validates new candidates at the existing frame. UI cache hits avoid
  even the worker round trip. Both seeds must admit each suggestion.

Editing a previous instruction, changing declarations, crossing a block boundary
or requiring an evaluator environment triggers a reset. The worker holds at
most one request and one pending edit. An exception invalidates the session.
If the cursor is unreachable or the preview exceeds its budget, action proposals
are suppressed. Configuration completions do not depend on simulation.

This is a queue-time filter. It does not execute speculative branches, predict
future particles during a swap, or guarantee all future loop iterations. An
animation may finish normally before an action executes. Each rotation segment
contains up to four actions from a matching example, with at most one swap.
All actions are checked against the same current frame. The preview stops at
the first unavailable step and avoids repeating skill or burst for the same
actor. A single step can remain when no eligible continuation exists.
Explicit repetitions already written in GCSL
are executed by the interpreter. The preview reserves wait(97011301) as a
cursor marker and caps the timeline at 18,000 frames. The normal simulator
has neither restriction.
