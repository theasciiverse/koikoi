#!/usr/bin/env python3
"""Records the catalog preview, asciiverse/koikoi.cast (hub/RECORDING.md): the
draw for the first deal and one round at 100x30, played by asciiverse/table.py:
a winning hand, koi-koi, and a better one.

    python3 asciiverse/record-preview.py out/koikoi [out.cast]

Plays four tables at a time until a take is right. Needs pyte and ptyprocess.
"""
import concurrent.futures
import json
import os
import re
import sys
import tempfile
import time

import pyte

from table import JAPANESE, Table

SHORTEST, LONGEST = 25, 58
program = os.path.abspath(sys.argv[1])
here = os.path.dirname(os.path.abspath(__file__))
target = sys.argv[2] if len(sys.argv) > 2 else os.path.join(here, "koikoi.cast")


def lean(texts):
    """The same output without colors set again to what they already are."""
    style = shown = None
    rest = ""
    for text in texts:
        text = (rest + text).replace("\x1b(B", "")
        whole = re.sub(r"\x1b[^a-zA-Z]*$", "", text)  # a sequence cut in two waits
        rest, text = text[len(whole):], whole
        out = []
        for part in re.split(r"(\x1b\[[0-9;]*m)", text):
            if re.fullmatch(r"\x1b\[0?m", part):
                style = part
            elif re.fullmatch(r"\x1b\[[0-9;]*m", part):
                style = (style or "") + part
            elif part:
                if style != shown:
                    out.append(style or "")
                    shown = style
                out.append(part)
        yield "".join(out)


def take(number):
    """A round; None unless the player says koi-koi, makes more and wins."""
    table = Table(program, tempfile.mkdtemp())
    try:
        table.wait("the opening draw", lambda: table.shows("Who Deals First?"))
        time.sleep(1.8)
        table.key("enter")
        table.wait("the dealer", lambda: table.shows("go on"))
        time.sleep(1.6)
        table.key("enter")
        said, still = 0, 0.0
        while (phase := table.phase()) not in ("round-end", "game-end"):
            now = time.time() - table.started
            if now > LONGEST - 4:
                return None
            if phase == "cpu-koikoi":
                return None
            if phase == "koikoi":
                table.settle()
                still = now + 1.0
                time.sleep(2.2)
                if said:
                    table.key("right")
                    time.sleep(0.9)
                said += 1
                table.key("enter")
                table.wait("the next phase", lambda: table.phase() != "koikoi")
            elif phase in ("hand", "field", "field-draw"):
                time.sleep(0.5)
                table.step(pause=0.28)
            else:
                time.sleep(0.05)
        time.sleep(3)
        end = time.time() - table.started
        won = next((line for line in table.lines() if "You win the round" in line), "")
        points = int((re.findall(r"round: (\d+)", won) or [0])[0])
        good = said >= 2 and points >= 10 and SHORTEST <= end <= LONGEST
        print(f"take {number}: {end:.0f} s, koi-koi {said}, {points} points", flush=True)
        return (points, end, still, list(table.output)) if good else None
    finally:
        table.stop()


best = None
with concurrent.futures.ThreadPoolExecutor(4) as pool:
    for batch in range(12):
        takes = [t for t in pool.map(take, range(batch * 4 + 1, batch * 4 + 5)) if t]
        if takes:
            best = max(takes, key=lambda t: t[0])
            break
if not best:
    sys.exit("none of the takes was right")
points, end, still, recorded = best

header = {"version": 3, "term": {"cols": 100, "rows": 30, "type": "xterm-256color"},
          "timestamp": int(time.time()), "idle_time_limit": 2.0,
          "command": "koikoi", "title": "Koi-Koi",
          "env": {"TERM": "xterm-256color", "COLORTERM": "truecolor", "LANG": "C.UTF-8"}}
with open(target, "w", encoding="utf-8") as file:
    file.write(json.dumps(header) + "\n")
    before = 0.0
    full, small = pyte.Screen(100, 30), pyte.Screen(100, 30)
    feeds = pyte.Stream(full), pyte.Stream(small)
    output = [(at, text) for at, text in recorded if at <= end]
    for (at, _), text in zip(output, lean(text for _, text in output)):
        file.write(json.dumps([round(at - before, 3), "o", text], ensure_ascii=False) + "\n")
        before = at
        feeds[1].feed(text)
    file.write(json.dumps([round(end - before, 3), "o", "\x1b[?25l"]) + "\n")  # a last look
    for _, text in output:
        feeds[0].feed(text)
assert full.buffer == small.buffer, "the lean output looks different"
assert not JAPANESE.search("".join(full.display))
print(f"{target}: {os.path.getsize(target) / 1e6:.2f} MB, {end:.0f} s, {points} points; "
      f"still of the first koi-koi at {still:.1f}")
