# nrog protocol v1

Formal request-response contract between the authoritative server (core) and any client.
Fixed before mechanics are written so clients and mods never require opening the core.

## Transport

- Request-response only. The client sends a `Command`, the server replies with exactly one
  `Response`. The server **never** sends anything unprompted (the game is turn-based).
- MVP transport is in-process (`Transport` interface). Network transport (`nrog serve` /
  `nrog connect`) is roadmap and must not require client or core changes.
- Every message is JSON-serializable.

```go
type Transport interface {
	Do(Command) (Response, error)
}
```

## Versioning

Every `Response` carries `proto: 1` (`protocol.Proto`). A client must check the version and
refuse incompatible servers. The schema evolves by bumping this constant.

## Command

Client → server. `kind` selects the action; unused fields are omitted.

| kind      | fields        | meaning                                  |
|-----------|---------------|------------------------------------------|
| `move`    | `dx`, `dy`    | step in one of 8 directions (−1..1)      |
| `wait`    | —             | skip a turn                              |
| `pickup`  | —             | pick up an item on the player's tile     |
| `drop`    | `item`        | drop an inventory item ID                |
| `eat`     | `item`        | eat an inventory item ID                 |
| `descend` | —             | go down stairs (`>` on the tile)         |
| `ascend`  | —             | go up stairs (`<` on the tile)           |
| `quit`    | —             | quit (with save)                         |

```json
{
  "kind": "move",
  "dx": 1,
  "dy": 0
}
```

## Event

Semantic outcomes inside a `Response`. Events carry **IDs and parameters, never localized
text**. The client maps `kind` → message key → language pack → pager. Changing language
never touches the server.

| kind            | fields              | meaning                          |
|-----------------|---------------------|----------------------------------|
| `pit.fall`      | `amount`            | fell into a pit, took damage     |
| `pit.free`      | —                   | got out of a pit                 |
| `hunger.hungry` | —                   | crossed the hungry threshold     |
| `hunger.weak`   | —                   | crossed the weak threshold       |
| `hunger.starve` | `amount`            | starvation damage                |
| `eat`           | `item`              | ate an item                      |
| `pickup`        | `item`              | picked up an item                |
| `drop`          | `item`              | dropped an item                  |
| `descend`       | —                   | went down a level                |
| `ascend`        | —                   | went up a level                  |
| `die`           | —                   | player died                      |
| `win`           | —                   | picked up the amulet, victory    |

`actor` / `target` are entity IDs (e.g. `"player"`); omitted when not applicable.

## Response

Server → client. One per command.

| field    | type    | meaning                          |
|----------|---------|----------------------------------|
| `proto`  | int     | protocol version, always `1`     |
| `turn`   | int     | turn number after the command    |
| `view`   | View    | full world view (see below)      |
| `events` | []Event | outcomes of this command         |

## View

Full snapshot of what the client may render. The client stores **no game state** — only
display state (scroll, input mode). Resync = a full `View`. Delta views are roadmap.

| field       | type       | meaning                                            |
|-------------|------------|----------------------------------------------------|
| `width`     | int        | level width in tiles                               |
| `height`    | int        | level height in tiles                              |
| `tiles`     | []Tile     | row-major, `len == width*height`                   |
| `player`    | Position   | `@` coordinates (`x`, `y`)                         |
| `hp`        | int        | current HP                                         |
| `hp_max`    | int        | maximum HP                                         |
| `hunger`    | string     | hunger stage **key** (see below)                   |
| `depth`     | int        | current dungeon depth                              |
| `turn`      | int        | turn number                                        |
| `inventory` | []string   | item IDs carried                                   |
| `flags`     | []string   | state flags, e.g. `"stuck"`                        |

### Tile

| field      | type     | meaning                                          |
|------------|----------|--------------------------------------------------|
| `feature`  | string   | feature **ID**, never a glyph or name            |
| `visible`  | bool     | currently in FOV                                 |
| `explored` | bool     | seen before (render dim when not visible)        |
| `items`    | []string | item IDs on the tile (omitted when empty)        |

Feature IDs: `wall`, `floor`, `pit`, `stairs_down`, `stairs_up`.
Item IDs: `ration`, `amulet`.

Glyphs, colors, and key bindings are **client-side** external JSON (`data/features.json`,
`data/items.json`), never part of the protocol.

### Hunger stages

`hunger` is a key the client localizes; thresholds live in `data/game.json`:

| key        | condition           |
|------------|---------------------|
| `full`     | counter > 300       |
| `hungry`   | counter ≤ 300       |
| `weak`     | counter ≤ 100       |
| `starving` | counter = 0         |

## Saves

A save is JSON of the **server** state plus a format version. The client never touches
saves. `Session.Save() ([]byte, error)` produces it; `Engine.Load(save []byte)` restores a
session. Mid-game save → identical continuation is the M4 acceptance criterion.

## Example Response

`tiles` is truncated here for readability; a real response carries all `width*height`
(80×21 = 1680) tiles.

```json
{
  "proto": 1,
  "turn": 42,
  "view": {
    "width": 80,
    "height": 21,
    "tiles": [
      { "feature": "floor", "visible": true, "explored": true },
      { "feature": "pit", "visible": false, "explored": true, "items": ["ration"] }
    ],
    "player": { "x": 10, "y": 5 },
    "hp": 16,
    "hp_max": 16,
    "hunger": "full",
    "depth": 1,
    "turn": 42,
    "inventory": ["ration"],
    "flags": []
  },
  "events": [
    { "kind": "pickup", "item": "ration" }
  ]
}
```