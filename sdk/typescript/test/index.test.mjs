import test from "node:test";
import assert from "node:assert/strict";
import { levelOf, median3, toLot, plan } from "../dist/index.js";

test("a level is units times price, added up", () => {
  assert.equal(levelOf([{ units: 2, px: 10 }, { units: 4, px: 5 }, { units: 9, px: 1, out: true }]), 40);
});
test("the middle of mark, mid and oracle", () => { assert.equal(median3(101, 99, 100), 100); });
test("orders round down to the lot", () => { assert.equal(toLot(1.23456, "0.01"), "1.23"); assert.equal(toLot(7.9, "1"), "7"); });
test("a plan splits margin x leverage by weight and flags small legs", () => {
  const story = { key: "x", name: "X", line: "", level: 100, ch24: 0, ch7: 0, legs: [{ s: "A", name: "A", px: 10, w: 0.5 }, { s: "B", name: "B", px: 2, w: 0.5 }], specs: { A: { lot: "0.1", tick: "0.01", min: 10, maxLev: 5 }, B: { lot: "1", tick: "0.001", min: 60, maxLev: 5 } } };
  const p = plan(story, "long", 50, 2);
  assert.deepEqual(p.orders.map((o) => o.amount), ["5.0", "25"]);
  assert.equal(p.problems.length, 1);
});
