from yomifi import level_of, median3, to_lot, plan


def test_level():
    assert level_of([{"units": 2, "px": 10}, {"units": 4, "px": 5}, {"units": 9, "px": 1, "out": True}]) == 40


def test_median():
    assert median3(101, 99, 100) == 100


def test_lot():
    assert to_lot(1.23456, "0.01") == "1.23"
    assert to_lot(7.9, "1") == "7"


def test_plan():
    story = {"legs": [{"s": "A", "px": 10, "w": 0.5}, {"s": "B", "px": 2, "w": 0.5}],
             "specs": {"A": {"lot": "0.1", "min": 10}, "B": {"lot": "1", "min": 60}}}
    p = plan(story, "long", 50, 2)
    assert [o["amount"] for o in p["orders"]] == ["5.0", "25"]
    assert len(p["problems"]) == 1
