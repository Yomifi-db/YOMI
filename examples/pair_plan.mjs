// The orders a pair sends: long the day's leader, short the day's laggard, $100 margin at 2x.
//   cd sdk/typescript && npm install && npm run build && cd ../.. && node examples/pair_plan.mjs
import { Yomifi, plan } from "../sdk/typescript/dist/index.js";

const y = new Yomifi();
const board = await y.board();
const ranked = board.stories.filter((s) => s.ch24 != null).sort((a, b) => b.ch24 - a.ch24);
const [lead, lag] = await Promise.all([y.story(ranked[0].key), y.story(ranked[ranked.length - 1].key)]);
const p = plan(lead, "long", 100, 2, lag);

console.log(`long ${lead.name} (${lead.ch24.toFixed(2)}% 24h) against ${lag.name} (${lag.ch24.toFixed(2)}% 24h)`);
for (const o of p.orders) console.log(`  ${o.side.padEnd(5)} ${o.amount.padStart(14)} ${o.symbol.padEnd(9)} $${o.usd.toFixed(2)}`);
console.log(`  position $${p.notional.toFixed(2)}, taker fees about $${p.fees.toFixed(2)}`);
for (const problem of p.problems) console.log(`  ${problem}`);
