#!/usr/bin/env node
// yomifi board | yomifi story <key> | yomifi plan <key> <long|short> <margin> <leverage> | yomifi read
import { Yomifi, plan } from "./index.js";

const [cmd = "board", ...args] = process.argv.slice(2);
const y = new Yomifi();
const pct = (v: number | null | undefined) => (v == null ? "  —   " : `${v >= 0 ? "+" : ""}${v.toFixed(2)}%`.padStart(7));
try {
  if (cmd === "board") {
    const b = await y.board();
    for (const s of b.stories) console.log(`${s.name.padEnd(14)} ${s.level?.toFixed(2).padStart(7)} ${pct(s.ch24)} 24h ${pct(s.ch7)} 7d  ${s.legs.map((l) => l.s).join(" ")}`);
  } else if (cmd === "story") {
    const s = await y.story(args[0] || "agents");
    console.log(`${s.name}  ${s.level?.toFixed(3)}  ${pct(s.ch24)} 24h`);
    for (const l of s.legs) console.log(`  ${l.s.padEnd(9)} ${l.out ? "joins Monday" : `${((l.w || 0) * 100).toFixed(1).padStart(5)}%  ${l.units?.toPrecision(6).padStart(12)} x ${l.px}`}`);
  } else if (cmd === "plan") {
    const [key = "agents", side = "long", margin = "100", lev = "2"] = args;
    const p = plan(await y.story(key), side as "long" | "short", Number(margin), Number(lev));
    for (const o of p.orders) console.log(`  ${o.side === "long" ? "buy " : "sell"} ${o.amount.padStart(12)} ${o.symbol.padEnd(9)} $${o.usd.toFixed(2)}`);
    console.log(`  position $${p.notional.toFixed(2)}, taker fees $${p.fees.toFixed(2)}${p.problems.length ? `\n  ${p.problems.join("\n  ")}` : ""}`);
  } else if (cmd === "read") {
    const r = await y.read();
    console.log(r.text ? `${r.text}\n  written by ${r.model} in ${((r.ms || 0) / 1000).toFixed(1)} s` : `no model answered (${r.reason})`);
  } else { console.log("yomifi board | story <key> | plan <key> <long|short> <margin> <leverage> | read"); }
} catch (e) { console.error((e as Error).message); process.exit(1); }
