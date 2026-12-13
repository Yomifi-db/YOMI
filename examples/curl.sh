#!/usr/bin/env bash
# Yomifi from the shell. Needs curl and jq. YOMIFI_API overrides the host.
set -euo pipefail
API="${YOMIFI_API:-https://yomifi.fun}"

echo "# every story, live"
curl -s "$API/api/stories" | jq -r '.stories[] | "\(.name)\t\(.level|.*100|round/100)\t\(.ch24|.*100|round/100)% 24h"'

echo; echo "# inside AI agents"
curl -s "$API/api/stories?op=story&key=agents" | jq -r '.legs[] | "\(.s)\t\((.w // 0)*1000|round/10)%\t\(.px)"'

echo; echo "# the level, rebuilt by hand: units x price, added up"
curl -s "$API/api/stories?op=story&key=agents" | jq '[.legs[] | select(.out != true) | .units * .px] | add'

echo; echo "# how deep Memes runs"
curl -s "$API/api/stories?op=depth&key=memes" | jq -r '.long[] | "within \(.band)%: $\(.usd|round) held back by \(.binding)"'

echo; echo "# the engine's read"
curl -s "$API/api/read" | jq -r '"\(.text)\n  written by \(.model) in \(.ms/1000) s"'
