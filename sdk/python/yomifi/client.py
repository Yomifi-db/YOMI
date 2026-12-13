import json
import os
import urllib.parse
import urllib.request

DEFAULT_BASE = os.environ.get("YOMIFI_API", "https://yomifi.fun")


class Yomifi:
    """Every read is a GET on the public API; nothing here signs or sends an order."""

    def __init__(self, base: str = DEFAULT_BASE, timeout: float = 20.0):
        self.base = base.rstrip("/")
        self.timeout = timeout

    def _get(self, path: str, **q):
        url = f"{self.base}/api/{path}" + ("?" + urllib.parse.urlencode(q) if q else "")
        req = urllib.request.Request(url, headers={"accept": "application/json", "user-agent": "yomifi-python/0.1"})
        try:
            with urllib.request.urlopen(req, timeout=self.timeout) as r:
                return json.loads(r.read().decode())
        except urllib.error.HTTPError as e:
            body = json.loads(e.read().decode() or "{}")
            raise RuntimeError(body.get("error") or f"HTTP {e.code}") from None

    def board(self):
        """Every story, live: level, 24h, 7d, legs with units and weights."""
        return self._get("stories")

    def story(self, key: str):
        """One story with each leg's order specs (lot, tick, minimum order, max leverage)."""
        return self._get("stories", op="story", key=key)

    def series(self, key: str, frame: str = "1h"):
        """The level over time: 15m (48 h), 1h (7 days) or 4h (since the base)."""
        return self._get("stories", op="series", key=key, frame=frame)

    def candles(self, key: str, iv: str = "15m"):
        """Candles of the story index at a chart size (1m to 1d)."""
        return self._get("stories", op="candles", key=key, iv=iv)

    def depth(self, key: str):
        """How much size the story takes within 0.25, 0.5 and 1% on the live books."""
        return self._get("stories", op="depth", key=key)

    def read(self):
        """The engine's two sentence read of the day, written by the connected model."""
        return self._get("read")
