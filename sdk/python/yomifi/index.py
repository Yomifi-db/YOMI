import math


def level_of(legs):
    """A story's level: the units each leg holds this week times its price, added up."""
    return sum(l["units"] * l["px"] for l in legs if not l.get("out") and l.get("units") and l.get("px"))


def median3(a, b, c):
    """The middle of mark, mid and oracle, so one print cannot move a story."""
    v = sorted(x for x in (a, b, c) if x and x > 0)
    return v[(len(v) - 1) // 2] if v else float("nan")


def to_lot(amount, lot):
    """Round an amount down to the market's lot, as a string with the lot's decimals."""
    step = float(lot)
    if step <= 0 or amount <= 0:
        return "0"
    dec = len(str(lot).split(".")[1]) if "." in str(lot) else 0
    return f"{math.floor(amount / step + 1e-9) * step:.{dec}f}"


def plan(story, side, margin, lev, against=None):
    """The orders a story ticket sends: margin x leverage split by the live weights, each leg rounded to its lot and
    checked against the market's smallest order. `against` takes the other side with half the margin."""
    sides = [(story, side, 0.5), (against, "short" if side == "long" else "long", 0.5)] if against else [(story, side, 1.0)]
    orders, problems = [], []
    for st, sd, share in sides:
        specs = st.get("specs") or {}
        for l in st["legs"]:
            if l.get("out") or not l.get("w") or not l.get("px"):
                continue
            spec = specs.get(l["s"]) or {}
            usd = margin * share * lev * l["w"]
            amount = to_lot(usd / l["px"], spec.get("lot", "0.0001"))
            real = float(amount) * l["px"]
            if spec and real < spec.get("min", 0):
                problems.append(f"{l['s']} would be ${real:.2f}; the smallest order there is ${spec['min']}")
            orders.append({"symbol": l["s"], "side": sd, "usd": real, "amount": amount, "price": l["px"]})
    notional = sum(o["usd"] for o in orders)
    return {"orders": orders, "notional": notional, "fees": notional * 0.0004, "problems": problems}
