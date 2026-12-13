# API

Base: `https://yomifi.fun` (set `YOMIFI_API` in the SDKs to use another host). Every read is a public `GET`, JSON, no key.

| Request | Returns |
|---|---|
| `/api/stories` | `{ at, base, stories: Story[] }`, every story live |
| `/api/stories?op=story&key=agents` | one `Story` with `specs` per leg: `{ lot, tick, min, maxLev }` |
| `/api/stories?op=series&key=agents&frame=1h` | `{ points: [t, level][] }`; frame `15m` (48 h), `1h` (7 days), `4h` (since the base) |
| `/api/stories?op=candles&key=agents&iv=15m` | `{ candles: { t, T, o, h, l, c, v }[] }`; iv `1m 5m 15m 30m 1h 4h 1d` |
| `/api/stories?op=depth&key=agents` | `{ long: Band[], short: Band[], legs }`, Band = `{ band, usd, binding, atLeast }` |
| `/api/stories?op=race` | `{ series: { [key]: [t, level][] } }`, every story since the base, 4 h steps |
| `/api/read` | `{ text, model, ms, tokens, at }`, the engine's read written by the connected model, or `{ text: null, reason }` |

`Story`: `{ key, name, line, level, ch24, ch7, resetAt, nextReset, legs: Leg[] }`
`Leg`: `{ s, name, px, units, w, ch24, ch7 }`, or `{ s, name, out: true }` for a leg that joins at the next reset.

Times are milliseconds since 1970 UTC. Reads are cached for a few seconds to a few minutes for everyone; be gentle.
