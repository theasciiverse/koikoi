"""Plays Koi-Koi on any system: help and options, a whole game of three rounds
in the smallest window with a break in the middle, and both languages. Fails
when something is not what it should be, or a letter of Japanese is on an
English screen. For the smoke workflow; about a minute.

    python play-check.py PATH/TO/koikoi
    (pip install pyte ptyprocess; on Windows pyte pywinpty)
"""
import json
import os
import sys
import tempfile
import threading
import time
import traceback

from table import JAPANESE, WINDOWS, Table

program = os.path.abspath(sys.argv[1])


def whole_game():
    home = tempfile.mkdtemp()
    state = os.path.join(home, "state", "koikoi")
    game = Table(program, home, 80, 24)
    game.wait("the opening draw", lambda: game.shows("Who Deals First?"))

    game.key("?")
    for page, text in enumerate(("YOUR TURN", "Inoshikacho", "Rain Man", "Ctrl+C"), 1):
        game.wait(f"help page {page}", lambda: game.shows(f"Help {page}/4") and game.shows(text))
        game.english()
        game.key("right")
    game.key("esc")
    game.wait("no help", lambda: not game.shows("Help 4/4"))

    game.key("o")
    game.wait("the options", lambda: game.shows("Options"))
    game.english()
    game.click("◀ 12")
    try:
        game.wait("6 rounds", lambda: game.shows("◀ 6 ▶"), 3)
        mouse = True
    except AssertionError:
        assert WINDOWS, "the mouse does nothing"
        mouse = False
        game.key("left")
        print("no mouse through this pseudo-terminal: keys only")
    game.key("left")
    game.wait("3 rounds", lambda: game.shows("◀ 3 ▶"))
    if mouse:
        game.click("Apply")
    else:
        game.key("down", "down", "right", "enter")
    game.wait("the question", lambda: game.shows("Go ahead?"))
    game.english()
    if mouse:
        game.click("Yes")
    else:
        game.key("left", "enter")
    game.wait("a new game", lambda: game.shows("1/3"))

    steps = breaks = 0
    clicks = 0
    while game.phase() != "game-end":
        game.english()
        if steps in (9, 22):  # a busy machine may still be at the last key
            time.sleep(1)
            game.settle()
        if steps in (9, 22) and game.phase() not in ("cpu", "deal"):  # leave, come back
            before = [line for line in game.lines() if "/3" in line or "Cards left" in line]
            phase = game.phase()
            game.key("q")
            game.wait("the question", lambda: game.shows("Leave the game?"))
            game.english()
            game.key("y")
            game.leaves()
            game = Table(program, home, 80, 24)
            game.wait("the game again", lambda: game.shows("/3"))
            game.settle()
            after = [line for line in game.lines() if "/3" in line or "Cards left" in line]
            assert before == after, f"{before}\n{after}"
            assert game.phase() == (phase if phase != "field" else "hand"), (phase, game.phase())
            breaks += 1
            steps += 1
            continue
        click = mouse and steps % 5 == 4
        did = game.step(click=click)
        clicks += click and did == "hand"
        if did == "cpu":
            time.sleep(0.1)
            continue
        steps += 1
        assert steps < 200, "no end"
    game.settle()
    game.english()
    print("\n".join(game.lines()))
    assert game.shows("Game Over") and game.shows("3/3")
    assert not os.path.exists(os.path.join(state, "game.json")), "a finished game is still saved"
    game.key("l")
    game.wait("the history", lambda: game.shows("Game over ---"))
    game.english()
    game.key("l")
    game.wait("no history", lambda: not game.shows("Game over ---"))
    game.key("right", "enter")
    game.leaves()
    with open(os.path.join(state, "settings.json"), encoding="utf-8") as file:
        assert json.load(file)["rounds"] == 3
    assert sorted(os.listdir(home)) == ["koikoi.cmd"] * WINDOWS + ["koikoi.log", "state"], os.listdir(home)
    return f"three rounds, {steps} steps, {clicks} cards by mouse, {breaks} breaks"


def languages():
    home = tempfile.mkdtemp()
    game = Table(program, home, 80, 24, ["--lang", "ja"])
    game.wait("Japanese", lambda: game.shows("手 札") or game.shows("手札"))
    game.key("o", "down", "down", "down", "left")
    game.wait("English", lambda: game.shows("◀ English ▶"))
    game.key("esc")
    game.wait("no options", lambda: not game.shows("Language"))
    game.english()
    if not WINDOWS:
        with game.lock:
            game.screen.resize(20, 60)
        game.pty.setwinsize(20, 60)
        game.wait("a word about the window", lambda: game.shows("needs a window of 80 x 24"))
        with game.lock:
            game.screen.resize(24, 80)
        game.pty.setwinsize(24, 80)
        game.wait("the table again", lambda: game.shows("Your Hand"))
    game.key("q", "y")
    game.leaves()
    game = Table(program, home, 80, 24)
    game.wait("English, remembered", lambda: game.shows("Who Deals First?"))
    assert not JAPANESE.search("".join(game.lines()))
    game.key("q", "y")
    game.leaves()
    return "Japanese, English, a small window"


failed = []


def run(check):
    try:
        print(f"ok: {check.__name__}: {check()}", flush=True)
    except BaseException:
        failed.append(check.__name__)
        traceback.print_exc()


threads = [threading.Thread(target=run, args=(check,)) for check in (whole_game, languages)]
for thread in threads:
    thread.start()
for thread in threads:
    thread.join()
if failed:
    print("FAILED:", *failed)
os._exit(bool(failed))
