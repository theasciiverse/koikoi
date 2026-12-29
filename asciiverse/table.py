"""Koi-Koi in a pseudo-terminal on any system, and a player that reads the
cards from the screen, for play-check.py and record-preview.py.
Needs pyte and ptyprocess (on Windows pywinpty).
"""
import os
import re
import signal
import subprocess
import sys
import threading
import time

import pyte

WINDOWS = sys.platform == "win32"
KEYS = {"up": "\x1b[A", "down": "\x1b[B", "right": "\x1b[C", "left": "\x1b[D",
        "enter": "\r", "esc": "\x1b", "space": " "}
CARD = re.compile(r"\[([A-Z][a-z]{2} [A-Z][a-z]+):([BARC])\]")
JAPANESE = re.compile("[\u3000-\u30ff\u3400-\u9fff\uff00-\uffef]")
WORTH = {"B": 20, "A": 10, "R": 6, "C": 1}
# cards of the hands worth most
WANTED = {"Aug Pampas:B": 8, "Mar Cherry:B": 8, "Sep Mum:A": 14, "Jul Clover:A": 5,
          "Oct Maple:A": 5, "Jun Peony:A": 5}


class Table:
    def __init__(self, program, home, cols=100, rows=30, args=()):
        self.log = os.path.join(home, "koikoi.log")
        open(self.log, "w").close()
        self.screen = pyte.Screen(cols, rows)
        self.stream = pyte.Stream(self.screen)
        self.lock = threading.Lock()
        self.output = []  # (seconds since the start, text)
        self.started = time.time()
        env = {k: v for k, v in os.environ.items()
               if not k.startswith(("VTE_", "TERM_PROGRAM", "KITTY_", "WT_", "TMUX"))}
        env.update(HOME=home, USERPROFILE=home, XDG_STATE_HOME=os.path.join(home, "state"),
                   LOG_LEVEL="debug", TERM="xterm-256color", COLORTERM="truecolor",
                   LANG="C.UTF-8", USER="player", LOGNAME="player")
        command = [program, *args]
        if WINDOWS:
            from winpty import PtyProcess
            script = os.path.join(home, "koikoi.cmd")
            with open(script, "w") as file:
                file.write(f"@{subprocess.list2cmdline(command)} 2>\"{self.log}\"\n@exit %errorlevel%\n")
            self.pty = PtyProcess.spawn(["cmd.exe", "/c", script], dimensions=(rows, cols), env=env)
        else:
            from ptyprocess import PtyProcessUnicode
            self.pty = PtyProcessUnicode.spawn(
                ["/bin/sh", "-c", 'log=$1; shift; exec "$@" 2>"$log"', "sh", self.log, *command],
                dimensions=(rows, cols), env=env)
        threading.Thread(target=self.read, daemon=True).start()

    def read(self):
        while True:
            try:
                text = self.pty.read(65536)
            except Exception:
                return
            for query, answer in (("\x1b[6n", "\x1b[1;1R"), ("\x1b[c", "\x1b[?62;22c")):
                if query in text:
                    self.pty.write(answer)
            self.output.append((time.time() - self.started, text))
            with self.lock:
                self.stream.feed(text)

    def key(self, *names, pause=0.05):
        for name in names:
            self.pty.write(KEYS.get(name, name))
            time.sleep(pause)

    def click(self, text, row_has=""):
        """Clicks the middle of a text on the screen."""
        for y, line in enumerate(self.lines()):
            if text in line and row_has in line:
                x = line.index(text) + len(text) // 2
                self.pty.write(f"\x1b[<0;{x + 1};{y + 1}M")
                time.sleep(0.05)
                self.pty.write(f"\x1b[<0;{x + 1};{y + 1}m")
                time.sleep(0.05)
                return
        raise AssertionError(f"no {text!r} to click\n" + "\n".join(self.lines()))

    def lines(self):
        with self.lock:
            return list(self.screen.display)

    def shows(self, text):
        return any(text in line for line in self.lines())

    def english(self):
        """Fails when there is Japanese on the screen."""
        for line in self.lines():
            assert not JAPANESE.search(line.replace("日本語", "")), "\n".join(self.lines())

    def events(self, message):
        """The entries of the session log with this message, as dictionaries."""
        with open(self.log, encoding="utf-8", errors="replace") as file:
            return [dict(re.findall(r'(\w+)=("(?:[^"\\]|\\.)*"|\S+)', line)) for line in file
                    if line.endswith("\n") and f"msg={message}" in line]

    def wait(self, what, true, seconds=20):
        until = time.time() + seconds
        while not (result := true()):
            assert time.time() < until, f"no {what}\n" + "\n".join(self.lines())
            time.sleep(0.05)
        return result

    def phase(self):
        found = self.events("phase")
        return found[-1]["phase"] if found else ""

    def settle(self):
        """Waits until nothing has been drawn for a moment (the opening draw
        never stops by itself)."""
        until = time.time() + 1
        while time.time() < until and (
                not self.output or time.time() - self.started - self.output[-1][0] < 0.12):
            time.sleep(0.03)

    def leaves(self):
        self.wait("end of the program", lambda: not self.pty.isalive())
        if not WINDOWS:
            assert self.pty.exitstatus == 0, self.pty.exitstatus

    def stop(self):
        if self.pty.isalive():
            if WINDOWS:
                self.pty.terminate(force=True)
            else:
                self.pty.kill(signal.SIGKILL)
                self.pty.wait()

    # ---- the player ----

    def cards(self):
        """The cards on the table and in the hand, read from the screen."""
        lines = self.lines()
        table = next(i for i, line in enumerate(lines) if " Table " in line)
        hand = next(i for i, line in enumerate(lines) if " Your Hand " in line)
        return ([c for line in lines[table:hand] for c in CARD.findall(line)],
                [m.groups() for line in lines[hand:] if (m := CARD.search(line))])

    @staticmethod
    def worth(card):
        return WORTH[card[1]] + WANTED.get(":".join(card), 0)

    def play_hand(self, pause=0.1):
        self.settle()
        table, hand = self.cards()

        def gain(card):
            matches = sorted((self.worth(c) for c in table if c[0] == card[0]), reverse=True)
            if not matches:
                return -self.worth(card)
            return 100 + self.worth(card) + (sum(matches) if len(matches) == 3 else matches[0])
        best = max(range(len(hand)), key=lambda i: gain(hand[i]))
        self.key(*["down"] * best, pause=pause)
        time.sleep(pause)
        self.key("enter")

    def choose(self, pause=0.1):
        """Of the two cards that match, the better one."""
        self.settle()
        table, _ = self.cards()
        with self.lock:
            lit = []
            for y, line in enumerate(self.screen.display):
                for m in CARD.finditer(line):
                    cell = self.screen.buffer[y][m.start()]
                    if cell.reverse or cell.fg not in ("default",):
                        lit.append((y, m.start(), m.groups()))
        months = [c[2][0] for c in lit]
        pair = [c[2] for c in lit if months.count(c[2][0]) == 2][:2]
        if len(pair) == 2 and self.worth(pair[1]) > self.worth(pair[0]):
            self.key("right", pause=pause)
        time.sleep(pause)
        self.key("enter")

    def step(self, pause=0.05, click=False):
        """Does what the game is waiting for; says what that was."""
        phase, steps = self.phase(), len(self.events("phase"))
        hand = len(self.cards()[1]) if phase == "hand" else 0
        if phase == "hand" and click:
            self.settle()
            label = "[" + ":".join(self.cards()[1][-1]) + "]"
            lines = self.lines()
            top = next(i for i, line in enumerate(lines) if " Your Hand " in line)
            row = max(i for i, line in enumerate(lines) if i > top and label in line)
            self.click(label, lines[row])
        elif phase == "hand":
            self.play_hand(pause)
        elif phase in ("field", "field-draw"):
            self.choose(pause)
        elif phase in ("koikoi", "cpu-koikoi", "round-end", "deal", "game-end"):
            self.settle()
            time.sleep(pause)
            self.key("enter")
        if phase != "cpu":
            self.wait(f"an answer in {phase}", lambda: len(self.events("phase")) > steps
                      or phase == "hand" and len(self.cards()[1]) < hand
                      or phase == "deal" and self.shows("go on"))
        return phase
