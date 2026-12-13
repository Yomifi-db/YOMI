# The ticket

```
position = margin × leverage
leg usd   = position × weight_i                      (a pair: half the margin on each side)
amount    = floor(leg usd / price_i / lot_i) × lot_i  (rounded down to the market's lot)
```
Every leg must be at least its market's smallest order (`specs[leg].min`, most are $10). The smallest margin a story
takes at a leverage is `max_i(min_i / (weight_i × share × leverage))`, shown on the ticket before anything is signed.

Leverage goes up to what every leg allows, capped at 5x. Fees are the taker fee on each leg (0.04% at the base tier).
A live ticket sends one market order per leg, in order, and keeps the amounts that filled; closing the story sends
exactly those amounts back, reduce-only, so a leg you also hold outside the story is never closed past what the story
opened.

`plan()` in every SDK returns the same orders and flags any leg under its minimum.
