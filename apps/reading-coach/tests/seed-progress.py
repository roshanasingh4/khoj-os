#!/usr/bin/env python3
"""A month of made-up practice for the screenshots (numbers only, as the server keeps them), for the given profiles.
  python3 -I seed-progress.py <state dir> <profile>..."""
import datetime
import json
import os
import random
import sys

state, profiles = sys.argv[1], sys.argv[2:]
rnd = random.Random(7)
today = datetime.date.today()
recs = []
wcpm = 34.0
for back in range(30, 0, -1):
    if rnd.random() < 0.35:
        continue
    d = (today - datetime.timedelta(days=back)).isoformat()
    for _ in range(rnd.choice([1, 1, 2])):
        wcpm += rnd.uniform(-1.5, 2.6)
        words = rnd.choice([24, 31, 40, 52])
        acc = min(1, max(0.7, rnd.gauss(0.9, 0.05)))
        correct = round(words * acc)
        secs = round(correct / wcpm * 60, 1)
        recs.append({"date": d, "lang": "en", "level": rnd.choice(["sentences", "paragraph", "story"]), "words": words,
                     "read": words, "correct": correct, "seconds": secs, "wcpm": round(wcpm, 1), "accuracy": round(acc, 3)})
os.makedirs(state, exist_ok=True)
for p in profiles:
    with open(os.path.join(state, p + ".json"), "w") as f:
        json.dump({"schema": 1, "records": recs}, f)
print(f"{len(recs)} readings for {', '.join(profiles)}")
