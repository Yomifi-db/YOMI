<p align="center"><img src="assets/banner.jpg" alt="Yomifi" width="100%"></p>

<h1 align="center"><img src="assets/logo.png" width="44" align="center"> Yomifi</h1>

<p align="center"><b>A narrative index terminal on Solana.</b><br>Twelve market stories, each a basket of perps, priced as one index and traded as one position.</p>

<p align="center">
  <a href="https://github.com/Yomifi-db/YOMI/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/Yomifi-db/YOMI/actions/workflows/ci.yml/badge.svg"></a>
  <a href="CHANGELOG.md"><img alt="Version 0.1.0" src="https://img.shields.io/badge/version-0.1.0-56f317"></a>
  <a href="LICENSE"><img alt="License MIT" src="https://img.shields.io/badge/license-MIT-e70220"></a>
  <img alt="TypeScript" src="https://img.shields.io/badge/TypeScript-SDK-3178c6?logo=typescript&logoColor=white">
  <img alt="Python" src="https://img.shields.io/badge/Python-SDK-3776ab?logo=python&logoColor=white">
  <img alt="Go" src="https://img.shields.io/badge/Go-SDK-00add8?logo=go&logoColor=white">
  <img alt="Rust" src="https://img.shields.io/badge/Rust-SDK-b7410e?logo=rust&logoColor=white">
</p>

<p align="center">
  <a href="https://yomifi.fun">yomifi.fun</a> ·
  <a href="#the-sdks">TypeScript</a> ·
  <a href="#python">Python</a> ·
  <a href="#go">Go</a> ·
  <a href="#rust">Rust</a> ·
  <a href="#curl">curl</a> ·
  <a href="docs/api.md">API</a> ·
  <a href="docs/index-method.md">Index method</a>
</p>

---

## What Yomifi is

Traders rarely have a view on one coin. They have a view on a **story**: AI agents, memes, the chips AI runs on, gold,
Solana itself. Yomifi turns each story into an **index** built from the perps markets that carry it, prices it live, and
lets you trade the whole story from **one ticket**: every leg sized from the live weights, rounded to its market's lot and
signed in your own browser.

| | |
|---|---|
| **Stories** | 12, from AI agents to Hard money ([stories.json](stories.json)) |
| **Base** | every index was **100** on Monday 30 November 2026, 00:00 UTC |
| **Weights** | equal at every **Monday 00:00 UTC** reset; the level carries over |
| **Leg price** | the **middle** of mark, mid and oracle, so one print cannot move a story |
| **Venue** | Solana perps markets; orders go from your browser to the order book, never through Yomifi |

## The tools on the site

| Tool | What you get |
|---|---|
| **Story terminal** | a full terminal per story: candles of the index with studies and drawing tools, the legs ticking live, the ticket, positions |
| **Story against story** | long one story and short another in one ticket; the margin splits between the two sides |
| **Depth** | how big a position the whole story takes before the price moves 0.25, 0.5 or 1%, and the leg that sets the limit |
| **Liquidity** | spot pools for the story coins that live on Solana; open and close a position from your wallet, dry run first |
| **Paper mode** | $10,000 of practice money on live prices, kept in your browser, no wallet |
| **Engine read** | before the site opens, the connected model reads the twelve stories and writes two sentences, its name and time printed |
| **Your own story** | $YOMI holders pick 2 to 8 markets and get a story of their own, priced from the same base, traded the same way |

## How a story is priced

```
level(t) = Σ  units_i(week) × price_i(t)

at each Monday 00:00 UTC:
  units_i(new week) = level(reset) / n / price_i(reset)        # n legs, equal weight, level unchanged
```

Every figure on the site can be rebuilt with the SDKs below: `levelOf(story.legs)` returns the same level the page
shows. The full method, with chain-linking, candles and depth, is in [docs/index-method.md](docs/index-method.md).

## The SDKs

All four read the public API with no key, carry the same index maths and ship a small CLI:
`board`, `story <key>`, `plan <key> <long|short> <margin> <leverage>`, `read`.
Set `YOMIFI_API` to point them at another host.

### TypeScript

```bash
cd sdk/typescript && npm install && npm run build
node dist/cli.js board
node dist/cli.js plan agents long 100 2
```

```ts
import { Yomifi, plan, levelOf } from "@yomifi/sdk";

const y = new Yomifi();
const s = await y.story("agents");
console.log(s.name, s.level, levelOf(s.legs));          // the same level, rebuilt by hand
console.log(plan(s, "long", 100, 2).orders);            // the legs a $100, 2x ticket sends
```

### Python

```bash
pip install ./sdk/python
yomifi board
```

```python
from yomifi import Yomifi, plan, level_of

y = Yomifi()
s = y.story("memes")
print(s["name"], s["level"], level_of(s["legs"]))
print(plan(s, "short", 50, 3)["orders"])
```

### Go

```bash
cd sdk/go && go run ./cmd/yomifi plan perpdex long 100 2
```

```go
c := yomifi.New()
s, _ := c.Story("perpdex")
orders, notional, _ := yomifi.Plan(s, "long", 100, 2)
fmt.Println(*s.Level, yomifi.LevelOf(s.Legs), len(orders), notional)
```

### Rust

```bash
cd sdk/rust && cargo run -- board
```

```rust
let c = yomifi::Client::new();
let s = c.story("chips")?;
let (orders, notional, _) = yomifi::plan(&s, "long", 100.0, 2.0);
println!("{:?} {} {}", s.level, yomifi::level_of(&s.legs), notional);
```

### curl

```bash
curl -s https://yomifi.fun/api/stories | jq '.stories[] | {name, level, ch24}'
curl -s "https://yomifi.fun/api/stories?op=depth&key=memes" | jq '.long'
curl -s https://yomifi.fun/api/read | jq -r .text
```

More in [examples/](examples): a curl tour, every level rebuilt by hand in Python, a pair plan in TypeScript and a
board watcher in Go. The full reference is in [docs/api.md](docs/api.md).

## The ticket, in numbers

A $100 margin at 2x on a five leg story is a $200 position split by the live weights; each leg is rounded **down** to
its market's lot and checked against the market's smallest order (most are $10), so the smallest margin a story takes
is shown before anything is signed. A pair puts half the margin on each side. Fees are the taker fee on each leg
(0.04% at the base tier). Details: [docs/ticket.md](docs/ticket.md).

## Safety

- Yomifi never holds a key that can move funds. Your USDC sits in your own trading account on Solana.
- Orders are signed in your browser: a web key kept only there, your wallet with a trading key that **can never
  withdraw**, or your wallet signing each order.
- Liquidity transactions are built and dry run on Solana before your wallet sees them.
- The SDKs only read. Nothing in this repository signs or sends an order.

## $YOMI

$YOMI is the token of Yomifi. Holding it unlocks **your own story**: two to eight markets of your choice, priced from
the same base and traded as one ticket like the twelve. The site checks a signed sign in and the wallet's $YOMI on chain
whenever a story of yours loads; nothing about you is stored. A story of your own needs 500,000 $YOMI in that wallet.

| | |
|---|---|
| **Contract (Solana)** | `9oTrpGqfjFjecEDnSUTZ1RdqZWMi1dmMiEUQFDnGpump` |
| **Site** | [yomifi.fun](https://yomifi.fun), the same contract on [yomifi.fun/yomi](https://yomifi.fun/yomi) and in the footer |
| **X** | [@Yomifiperps](https://x.com/Yomifiperps) |

This is the only $YOMI contract. Any other address with the same ticker is not ours.

## Contributing

Issues and pull requests are welcome: see [CONTRIBUTING.md](CONTRIBUTING.md), and for anything that could touch a
user's funds, [SECURITY.md](SECURITY.md). Every release is listed in [CHANGELOG.md](CHANGELOG.md).

## License

MIT, see [LICENSE](LICENSE).
