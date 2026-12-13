// Yomifi SDK for TypeScript and JavaScript. A client for the public read API (no key) and the index maths the site
// runs, so any level, weight or order plan can be checked by hand.
export const DEFAULT_BASE = process.env.YOMIFI_API || "https://yomifi.fun";

export type Leg = { s: string; name: string; px?: number; units?: number; w?: number; ch24?: number | null; ch7?: number | null; out?: boolean };
export type Story = { key: string; name: string; line: string; level: number | null; ch24: number | null; ch7: number | null; resetAt?: number; nextReset?: number; legs: Leg[]; specs?: Record<string, Spec | null> };
export type Spec = { lot: string; tick: string; min: number; maxLev: number };
export type Board = { at: number; base: number; stories: Story[] };
export type Candle = { t: number; T: number; o: number; h: number; l: number; c: number; v: number };
export type Band = { band: number; usd: number | null; binding: string | null; atLeast: boolean };
export type Depth = { key: string; name: string; at: number; long: Band[]; short: Band[] };
export type Read = { text: string | null; model: string | null; ms?: number; tokens?: number | null; at: number; reason?: string };
export type Order = { symbol: string; side: "long" | "short"; usd: number; amount: string; price: number };

export class Yomifi {
  constructor(readonly base = DEFAULT_BASE) {}
  private async get<T>(path: string, q: Record<string, string> = {}): Promise<T> {
    const url = new URL(`/api/${path}`, this.base);
    for (const [k, v] of Object.entries(q)) url.searchParams.set(k, v);
    const r = await fetch(url, { headers: { accept: "application/json" } });
    const j = await r.json().catch(() => ({}));
    if (!r.ok) throw new Error((j as { error?: string }).error || `HTTP ${r.status}`);
    return j as T;
  }
  /** Every story, live: level, 24h, 7d, legs with units and weights. */
  board() { return this.get<Board>("stories"); }
  /** One story with each leg's order specs (lot, tick, minimum order, max leverage). */
  story(key: string) { return this.get<Story>("stories", { op: "story", key }); }
  /** The level over time: 15m (48 h), 1h (7 days) or 4h (since the base). */
  series(key: string, frame: "15m" | "1h" | "4h" = "1h") { return this.get<{ key: string; frame: string; points: [number, number][] }>("stories", { op: "series", key, frame }); }
  /** Candles of the story index at a chart size. */
  candles(key: string, iv: "1m" | "5m" | "15m" | "30m" | "1h" | "4h" | "1d" = "15m") { return this.get<{ key: string; iv: string; candles: Candle[] }>("stories", { op: "candles", key, iv }); }
  /** How much size the story takes within 0.25, 0.5 and 1% on the live books, and the leg that sets the limit. */
  depth(key: string) { return this.get<Depth>("stories", { op: "depth", key }); }
  /** The engine's two sentence read of the day, written by the connected model (its name and time included). */
  read() { return this.get<Read>("read"); }
}

/** A story's level: the units each leg holds this week times its price, added up. */
export const levelOf = (legs: Pick<Leg, "units" | "px" | "out">[]) => legs.reduce((t, l) => t + (l.out || !l.units || !l.px ? 0 : l.units * l.px), 0);

/** The middle of three prices (mark, mid, oracle), so one print cannot move a story. */
export const median3 = (a: number, b: number, c: number) => [a, b, c].filter((x) => x > 0).sort((x, y) => x - y)[1] ?? NaN;

/** Rounds an amount down to the market's lot, as a string with the lot's decimals. */
export function toLot(amount: number, lot: string | number): string {
  const step = Number(lot); if (!(step > 0) || !(amount > 0)) return "0";
  const dec = String(lot).includes(".") ? String(lot).split(".")[1].length : 0;
  return (Math.floor(amount / step + 1e-9) * step).toFixed(dec);
}

/** The orders a story ticket sends: margin times leverage, split by the live weights, each leg rounded to its lot and
 *  checked against the market's smallest order. `against` (optional) takes the other side with half the margin. */
export function plan(story: Story, side: "long" | "short", margin: number, lev: number, against?: Story) {
  const sides: [Story, "long" | "short", number][] = against ? [[story, side, 0.5], [against, side === "long" ? "short" : "long", 0.5]] : [[story, side, 1]];
  const orders: Order[] = [], problems: string[] = [];
  for (const [st, sd, share] of sides) {
    for (const l of st.legs.filter((x) => !x.out && x.w && x.px)) {
      const spec = st.specs?.[l.s];
      const usd = margin * share * lev * (l.w as number), amount = toLot(usd / (l.px as number), spec?.lot ?? "0.0001");
      const real = Number(amount) * (l.px as number);
      if (spec && real < spec.min) problems.push(`${l.s} would be $${real.toFixed(2)}; the smallest order there is $${spec.min}`);
      orders.push({ symbol: l.s, side: sd, usd: real, amount, price: l.px as number });
    }
  }
  const notional = orders.reduce((t, o) => t + o.usd, 0);
  return { orders, notional, fees: notional * 0.0004, problems };
}
