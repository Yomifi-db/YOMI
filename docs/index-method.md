# The index method

## Legs and the base
Each story is a list of perps markets ([stories.json](../stories.json)). Every story was **100** at its base, Monday
30 November 2026 00:00 UTC, split equally across the legs that had a price at that moment.

## The level
```
level(t) = Σ units_i × price_i(t)
```
`units_i` is fixed for the week. `price_i(t)` is the middle of the market's mark, mid and oracle (`median3`), so a single
trade cannot move a story.

## The weekly reset (chain-linking)
At every Monday 00:00 UTC the level is computed with last week's units, then the units are set again so each leg holds
an equal share of that level:
```
units_i(new) = level(reset) / n / price_i(reset)
```
The level is continuous across the reset; only the weights change. A leg with no price at a reset (a market listed
later) sits out that week and joins at the next one. Your open position keeps the weights it opened with, so after a
reset it can drift a little from the index.

## 24h and 7 days
24h compares the level now with the same units at each leg's price 24 hours ago. 7 days reads the level a week ago from
the 4 hour history.

## Candles
A story candle at any size is built from each leg's candle at that size: open and close are exact (units × each leg's
open and close, added up). The high and low add up each leg's high and low, so a wick can run a little past the
story's own; volume is the legs' dollar volume added up.

## Depth
For each leg, the dollars resting within 0.25, 0.5 and 1% of the mid on each side of the live book (ten levels a side).
A story takes a size S within X% when every leg's share of S (its weight) fits that leg's depth, so the story's capacity
is the smallest `depth_i / w_i`, and that leg is named as the limit. When a book's last shown level is still inside a
band, the figure is a floor and is marked `atLeast`.
