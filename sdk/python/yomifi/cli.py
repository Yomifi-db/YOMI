import sys

from .client import Yomifi
from .index import plan


def pct(v):
    return "   —   " if v is None else f"{v:+.2f}%".rjust(7)


def main(argv=None):
    args = list(sys.argv[1:] if argv is None else argv)
    cmd = args.pop(0) if args else "board"
    y = Yomifi()
    if cmd == "board":
        for s in y.board()["stories"]:
            print(f"{s['name']:<14} {s['level']:>7.2f} {pct(s['ch24'])} 24h {pct(s['ch7'])} 7d  {' '.join(l['s'] for l in s['legs'])}")
    elif cmd == "story":
        s = y.story(args[0] if args else "agents")
        print(f"{s['name']}  {s['level']:.3f}  {pct(s['ch24'])} 24h")
        for l in s["legs"]:
            print(f"  {l['s']:<9} " + ("joins Monday" if l.get("out") else f"{l['w'] * 100:5.1f}%  {l['units']:>14.6g} x {l['px']}"))
    elif cmd == "plan":
        key, side, margin, lev = (args + ["agents", "long", "100", "2"][len(args):])[:4]
        p = plan(y.story(key), side, float(margin), float(lev))
        for o in p["orders"]:
            print(f"  {'buy ' if o['side'] == 'long' else 'sell'} {o['amount']:>12} {o['symbol']:<9} ${o['usd']:.2f}")
        print(f"  position ${p['notional']:.2f}, taker fees ${p['fees']:.2f}")
        for x in p["problems"]:
            print("  " + x)
    elif cmd == "read":
        r = y.read()
        print(f"{r['text']}\n  written by {r['model']} in {r.get('ms', 0) / 1000:.1f} s" if r.get("text") else f"no model answered ({r.get('reason')})")
    else:
        print("yomifi board | story <key> | plan <key> <long|short> <margin> <leverage> | read")


if __name__ == "__main__":
    main()
