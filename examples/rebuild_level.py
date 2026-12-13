"""Rebuild every story's level by hand from its legs and compare it with the level the API reports.

    PYTHONPATH=sdk/python python examples/rebuild_level.py
"""
from yomifi import Yomifi, level_of

y = Yomifi()
for s in y.board()["stories"]:
    full = y.story(s["key"])
    if full.get("level") is None:
        print(f"{full['name']:<14} no level yet")
        continue
    mine = level_of(full["legs"])
    print(f"{full['name']:<14} api {full['level']:9.3f}   rebuilt {mine:9.3f}   diff {mine - full['level']:+.4f}")
