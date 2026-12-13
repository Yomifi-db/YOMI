# Changelog

Dates are UTC. The project follows [Semantic Versioning](https://semver.org).

## v0.1.0, 13 December 2026

First public release.

- Twelve stories in `stories.json`, from AI agents and memes to gold, power and new chains.
- The index method (`docs/index-method.md`): every story starts at 100 on Monday 30 November 2026 00:00 UTC, equal
  weights reset every Monday 00:00 UTC with the level carried over, each leg priced at the middle of mark, mid and
  oracle. Candles and depth are built the same way.
- SDKs in TypeScript, Python, Go and Rust: a client for the public API, the level rebuilt from units and prices,
  `median3`, lot rounding and the per-leg order plan of a story ticket, plus a CLI (`board`, `story`, `plan`, `read`).
- Examples: a curl tour, every level rebuilt by hand in Python, a pair plan in TypeScript and a board watcher in Go.
- API reference (`docs/api.md`) and the ticket maths (`docs/ticket.md`).
- CI runs the tests of all four SDKs on every push.
