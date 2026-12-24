# AGENTS.md — nrog

Harness-agnostic guide for any AI coding agent working on this repository. Read this file first, then the spec and the current stage plan.

## Project

**nrog** is a terminal roguelike written in Go. MVP: no monsters, no combat — hunger is the main timer, pits are the only damage source besides starvation. Win condition: pick up the amulet on depth 5.

- **Spec (authoritative):** `tz.md` — ТЗ nrog v1.0, written in Russian. When this file and the spec disagree, the spec wins.
- **Current stage plan:** `plan001.md` (stage M0 + protocol contract). Plans are numbered `planNNN.md` at the repo root.
- **Protocol schema:** `docs/protocol.md` (created in M0, kept in sync with `internal/protocol`).

## Hard rules (from the spec, non-negotiable)

1. **П1 — No user-facing strings in Go code.** All texts live in external JSON catalogs and flow through a transformer pipeline behind interfaces. The single exception: English bootstrap strings for the "terminal too small" stub.
2. **П2 — One text channel:** the zone below the map. Word wrap + blocking pager + history. Truncation is forbidden.
3. **П3 — The core (server) has no I/O and no strings.** Deterministic by seed (`math/rand/v2`).
4. **П4 — Internal client-server architecture.** The core is an authoritative server; the console client is detachable and replaceable. Communication is a formal JSON request-response protocol. Localization happens entirely on the client side.

## Architecture invariants

- The server owns: world state, RNG, FOV, explored-map memory, saves. The client owns only display state (scroll, input mode). Resync = full `View`.
- Request-response only: the server never sends anything unprompted (turn-based). This keeps a future network transport trivial.
- Every `Response` carries `proto: 1`. All protocol messages are JSON-serializable.
- Events are semantic: entity IDs and parameters, never localized text. The client maps event → key → language pack → pager. Changing language never touches the server.
- `View` carries **IDs** of features and items (`"pit"`, `"ration"`), never glyphs or names. Glyphs, colors, and key bindings are external client-side JSON (`data/features.json`, `data/items.json`).
- MVP sends a full `View` every turn (~1680 tiles). Delta views are roadmap.
- Transport is an interface; MVP is in-process. `nrog serve` / `nrog connect` are roadmap and must not require client or core changes.
- Saves = JSON of server state + format version. The client never touches saves.

## Repository layout

```
./                         main.go: flags, wires server + client
internal/protocol/         Command/Response/View/Event, proto version
internal/server/           world, turns, FOV, RNG, saves (from M2)
internal/client/console/   render, input, pager, mode automaton
internal/client/headless/  scripted client: tests, replays (from M2)
internal/textengine/       Catalog/Transformer/Pack/Wrapper, pipeline
internal/langpacks/        ru/, en/, xx/ processors (from M1)
lang/ru/, lang/en/         messages.json, nouns.json
data/                      game.json (balance), features.json, items.json (client glyphs)
docs/protocol.md           protocol schema v1
```

## Commands

```bash
go build ./...
go vet ./...
go test -race ./...
go test -cover ./internal/protocol/ ./internal/textengine/
go test ./internal/textengine/ -fuzz FuzzWrap -fuzztime 60s
golangci-lint run
```

- **Lint target: 0 issues.** The project `.golangci.yml` fully replaces the user's global config, so it mirrors the global rules (`linters.default: all` with curated, commented disables). Add new exclusions only with a comment explaining why.
- Coverage target: `server` + `protocol` + `textengine` ≥ 80%.
- Race detector is mandatory for test runs.

## Dependencies

- Go **1.27+**, module `github.com/nikonor/nrog`.
- Allowed: stdlib + `github.com/gdamore/tcell/v2` + `github.com/mattn/go-runewidth` + `github.com/rivo/uniseg`. **No cgo.** Do not add other dependencies without explicit approval.
- Prefer `math/rand/v2`, `log/slog`, `encoding/json` from stdlib.

## Screen contract (M0)

- Logical screen **24×80**: rows 1–15 map viewport (camera follows `@`, level 80×21 → vertical scroll), row 16 status (pinned), rows 17–24 log.
- Terminal taller than 24 rows: extra rows go to the log. Smaller than 24×80: English bootstrap stub (the only П1 exception).
- Explored-but-not-visible tiles render dim. Monochrome is mandatory; color is optional. ASCII glyphs.
- Nothing ever overlaps the map.
- Text zone: Unicode-aware word wrap (grapheme clusters via uniseg, display width via runewidth); a word longer than the width is split per grapheme; never truncate. Blocking `--More--` pager (prompt text from the pack), game paused until a key. History ≥ 1000 entries, PgUp/PgDn, Esc/q; consecutive repeats collapse to `×N` (template from the pack). Menus and prompts use the same zone and pager. Input automaton: `game | pager | menu | prompt | history`.
- Word wrap is an interface (`Wrapper`); the default is universal, CJK rules come later.

## Localization

- Flat dot-keyed JSON catalogs. Fallback: selected language → en → key (with a log warning). Data dir: `--data-dir` flag, XDG.
- Pipeline: interpolation → grammatical markers (case, number, conjugation) → capitalization. Interfaces: `Catalog` / `Transformer` / `Pack` / `Wrapper`.
- Entity grammar lives in the pack (`nouns.json`: name, gender, animacy, explicit case forms). A morphological generator is roadmap. **Scripted processors are excluded.**
- New language = JSON catalog (+ optional Go processor package registered in one line). Pseudo-language `xx` and golden tests per pack.
- The full transformer pipeline (interpolation → grammatical markers → capitalization) lives in `internal/textengine` (`Pack.Render`); language processors are in `internal/langpacks` (ru/en/xx), registered via `init` and activated by blank import. Entity grammar is in `lang/<lang>/nouns.json`, messages in `messages.json`. The pseudo-language `xx` wraps every rendered line in «…» to expose hardcoded literals. Golden tests per pack: `internal/textengine/testdata/golden_*.json` (regenerate with `go test ./internal/textengine/ -run TestGolden -update`). Status stages use `stage.*` keys; event messages use `hunger.*`/`pit.*`/… keys (distinct namespaces).

## Testing strategy

- **Golden tests** for localization (per pack).
- **Fuzz** for word wrap (invariants: no truncation, no split graphemes, width bounds).
- **Replay**: seed + command script → identical `Response` sequence.
- **Full playthrough** by the headless client.
- UI is tested through the headless `Screen` implementation (in-memory cell buffer + scripted keys) — no real terminal needed.

## Code style

- Idiomatic Go, `gofmt` clean. Follow existing patterns in neighboring files.
- Errors: wrap with context (`fmt.Errorf("...: %w", err)`), sentinel errors where the project defines them; no panic in library code.
- Comments only when the *why* cannot be expressed by naming or structure. Do not add narration comments.
- No user-facing strings in Go (rule П1 above) — this includes log messages shown to the player; `slog` diagnostics for developers are fine.
- JSON examples in docs and specs must be pretty-printed multi-line, never one-liners.
- Keep changes surgical; do not refactor unrelated code. Do not add features beyond the current stage plan.

## Performance & platforms

- Turn + render ≤ 16 ms.
- Linux is the primary platform; macOS/Windows are a bonus. No cgo keeps cross-compilation trivial.

## Stage map

| Stage | Content | Done when |
|---|---|---|
| **M0** | UI skeleton: Screen, stub map, wrap, pager, history + protocol contract (`internal/protocol`, `docs/protocol.md`) | Wrap/pager tests green; both tcell and headless render the same `protocol.View`; zero user literals in UI |
| M1 | Textengine, packs ru/en/xx, golden tests | Language switch via flag; zero literals in UI |
| M2 | Protocol + server: generation, FOV, movement, stairs; console + headless clients | Seed replay works; both clients run against one server |
| M3 | Survival: hunger, food, inventory, pits, regen, death/win | Full scripted playthrough; messages correct in ru and en |
| M4 | Saves, `docs/protocol.md` finalization, CI, polish, v0.1 | Mid-game save → identical continuation |

**Current status:** M1 complete (textengine pipeline, packs ru/en/xx, golden tests, event→key→Pack→pager chain). Language switch via `--lang ru|en|xx`; zero user literals in UI (xx demo test green); golden ru/en/xx green; fuzz clean; lint 0 issues; textengine coverage ≥80%. Next: M2 (server: generation, FOV, movement, stairs; console + headless clients against one server, seed replay). Execute the next `planNNN.md` task by task (TDD: failing test → implement → green). Update this section as stages complete.

## Roadmap — consciously deferred (do NOT implement early)

Monsters and combat, hidden pits, speed/energy system, morphological generator, network transport (`serve`/`connect`), delta-View, mod clients (GUI/web). Scripted processors: never.

## Balance (M3, for reference)

All balance lives in `data/game.json` and is tunable without recompilation: level 80×21; hunger 0..2000, start 1000, −1/turn, hungry ≤300, weak ≤100 (regen stops), 0 → damage/turn → death; pit damage 1d6, stuck 2 turns; HP start 16, regen +1/10 turns unless weak; ration +800 hunger; amulet guaranteed on depth 5, pickup = win.