# yomifi (Python)

```bash
pip install ./sdk/python
yomifi board
yomifi plan agents long 100 2
```

```python
from yomifi import Yomifi, plan
y = Yomifi()
s = y.story("agents")
print(s["name"], s["level"])
print(plan(s, "long", 100, 2)["orders"])
```
