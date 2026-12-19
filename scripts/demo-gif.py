#!/usr/bin/env python3
# Adapted from throwline's scripts/demo-gif.py (Apache-2.0); see NOTICE.
"""Render docs/demo.gif from examples/demo/transcript.txt.

A maintainer tool, not run in CI. It needs Python 3 and Pillow (pip install Pillow), and a
monospaced font: Menlo on macOS, DejaVu Sans Mono on Linux, or one named with --font.

    python3 scripts/demo-gif.py                      # writes docs/demo.gif
    python3 scripts/demo-gif.py --frames FILE        # also writes the text of every frame to FILE

It reads only the transcript. Every line it draws is a slice of a transcript line: the scenes
below name the first and last transcript line of each block they show, a command is typed out one
piece at a time, a tab is shown as spaces to the next 8-column stop, and a line longer than the
window wraps as it would in a terminal. The window has no title text. After rendering, the script
checks that every row of every frame occurs in the transcript, and stops with an error if one does
not.

Run it after the transcript changes:
    bash examples/demo/run.sh > examples/demo/transcript.txt && python3 scripts/demo-gif.py
"""

import argparse
import os
import re
import sys

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
TRANSCRIPT = os.path.join(ROOT, "examples", "demo", "transcript.txt")
OUT = os.path.join(ROOT, "docs", "demo.gif")

WIDTH, HEIGHT = 800, 450
FONT_SIZE = 13
LINE_HEIGHT = 17
PAD_X, PAD_TOP, BAR = 14, 10, 26

BG = (24, 26, 33)
BAR_BG = (44, 47, 56)
TEXT = (214, 218, 226)
DIM = (140, 148, 162)
PROMPT = (126, 211, 138)
RESULT = (240, 200, 110)
BAD = (237, 120, 110)
HEAD = (255, 255, 255)
DOTS = [(237, 106, 94), (245, 191, 79), (98, 197, 84)]

# Each scene clears the screen and shows blocks of transcript lines, from a first line to a last
# line (both exact transcript lines; the first match after the previous block is used). A blank
# row separates the blocks of a scene.
SCENES = [
    [
        ("Step 1: one slip, by hand (live)",
         "The message does not say what is wrong or what to write, and it is on stdout."),
    ],
    [
        ("Step 2: the case and its slips (live)", 'version: ["greet", "--version"]'),
    ],
    [
        ("Step 3: score greet 1.0 (live)", "(exit 0)"),
        ("$ slipcatch report before", "```"),
    ],
    [
        ("Step 4: better messages in greet 1.1, scored again (live)", "(exit 0)"),
    ],
    [
        ("Step 5: compare the two runs (live)", "(exit 0)"),
    ],
    [
        ("$ slipcatch compare after before --fail-on 5", "(exit 1)"),
    ],
    [
        ("What happened",
         "  drops by more than the threshold, so CI can stop a release that makes messages worse."),
    ],
]

TYPE_STEP = 6  # characters typed per frame
TYPE_MS = 30
PROMPT_MS = 150  # the prompt before a command is typed
ENTER_MS = 200  # the typed command before its output
OUTPUT_MS = 350  # output lines appear at once; this is the pause after them
RESULT_MS = 1500  # the pause after a result line (see is_result)
END_MS = 1300  # the pause at the end of a scene, unless it ends with a result line


def find_font(path):
    candidates = [path] if path else [
        "/System/Library/Fonts/Menlo.ttc",
        "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
    ]
    for c in candidates:
        if c and os.path.exists(c):
            return ImageFont.truetype(c, FONT_SIZE)
    sys.exit("demo-gif: name a monospaced font with --font; none of the default fonts was found")


def blocks_for(lines, scene, start):
    out = []
    for first, last in scene:
        try:
            i = lines.index(first, start)
            j = lines.index(last, i)
        except ValueError:
            sys.exit("demo-gif: update SCENES; a block's first or last line is not in the transcript:\n"
                     f"  {first!r}\n  {last!r}")
        out.append(lines[i:j + 1])
        start = j + 1
    return out, start


def wrap(line, cols):
    if line == "":
        return [""]
    return [line[k:k + cols] for k in range(0, len(line), cols)]


# A result line gets a longer pause: run's last line, compare's last line, and greet's errors.
RUN_SUMMARY = re.compile(r"^slipcatch: [0-9]+ slips on ")


def is_result(line):
    return (RUN_SUMMARY.match(line) is not None or line.startswith("slipcatch: compared ")
            or line.startswith("slipcatch: FAILED") or line.startswith("greet: ")
            or line == "Error: invalid input")


def colour(line):
    if line.startswith("$ "):
        return PROMPT
    if line.startswith("slipcatch: FAILED") or line == "Error: invalid input" or "DROPPED" in line:
        return BAD
    if line.startswith("slipcatch: ") or (line.startswith("greet ") and " points" in line):
        return RESULT
    if line.startswith("Step ") or line == "What happened" or line.startswith("### "):
        return HEAD
    if line.startswith("(") or line.startswith("```"):
        return DIM
    return TEXT


class Screen:
    def __init__(self, font):
        self.font = font
        self.cols = int((WIDTH - 2 * PAD_X) // font.getlength("M"))
        self.rows_max = (HEIGHT - BAR - PAD_TOP * 2) // LINE_HEIGHT
        self.lines = []  # (text, colour) per transcript line on screen, not yet wrapped
        self.frames = []  # (image, duration ms, rows drawn)
        self.held = []  # the last frame of each scene

    def rows(self):
        rows = []
        for text, col in self.lines:
            for part in wrap(text, self.cols):
                rows.append((part, col))
        return rows[-self.rows_max:]

    def frame(self, ms, cursor=False):
        img = Image.new("RGB", (WIDTH, HEIGHT), BG)
        d = ImageDraw.Draw(img)
        d.rectangle([0, 0, WIDTH, BAR], fill=BAR_BG)
        for k, c in enumerate(DOTS):
            x = 14 + k * 20
            d.ellipse([x, 8, x + 11, 19], fill=c)
        rows = self.rows()
        y = BAR + PAD_TOP
        for text, col in rows:
            d.text((PAD_X, y), text, font=self.font, fill=col)
            y += LINE_HEIGHT
        if cursor and rows:
            last = rows[-1][0]
            x = PAD_X + self.font.getlength(last)
            d.rectangle([x + 1, y - LINE_HEIGHT + 2, x + 8, y - 2], fill=TEXT)
        self.frames.append((img, ms, [t for t, _ in rows]))


def render(lines, font):
    s = Screen(font)
    s.frame(500)
    start = 0
    for scene in SCENES:
        s.lines = []
        last_ms = 0
        blocks, start = blocks_for(lines, scene, start)
        for n, block in enumerate(blocks):
            if n > 0:
                s.lines.append(("", TEXT))
            pending = []
            for line in block:
                if line.startswith("$ "):
                    if pending:
                        s.lines += pending
                        pending = []
                        s.frame(OUTPUT_MS)
                    s.lines.append(("$ ", PROMPT))
                    s.frame(PROMPT_MS, cursor=True)
                    for k in range(2 + TYPE_STEP, len(line) + TYPE_STEP, TYPE_STEP):
                        s.lines[-1] = (line[:k], PROMPT)
                        s.frame(TYPE_MS, cursor=True)
                    s.frame(ENTER_MS)
                    last_ms = ENTER_MS
                else:
                    pending.append((line, colour(line)))
                    if is_result(line):
                        s.lines += pending
                        pending = []
                        s.frame(RESULT_MS)
                        last_ms = RESULT_MS
            if pending:
                s.lines += pending
                s.frame(OUTPUT_MS)
                last_ms = OUTPUT_MS
        if last_ms != RESULT_MS:
            s.frame(END_MS)
        s.held.append(s.frames[-1][0])
    return s


def check(frames, lines):
    bad = []
    for n, (_, _, rows) in enumerate(frames):
        for r in rows:
            if r and not any(r in line for line in lines):
                bad.append((n, r))
    return bad


def main():
    ap = argparse.ArgumentParser(description="Render docs/demo.gif from examples/demo/transcript.txt.")
    ap.add_argument("--out", default=OUT, help="the GIF to write (default docs/demo.gif)")
    ap.add_argument("--font", help="a monospaced TrueType font file")
    ap.add_argument("--frames", help="also write the text of every frame to this file")
    args = ap.parse_args()

    with open(TRANSCRIPT, encoding="utf-8") as f:
        # Tabs are shown as a terminal shows them, with stops every 8 columns.
        lines = [line.expandtabs(8) for line in f.read().split("\n")]
    s = render(lines, find_font(args.font))

    bad = check(s.frames, lines)
    if bad:
        for n, r in bad[:20]:
            print(f"demo-gif: frame {n} draws text that is not in the transcript: {r!r}", file=sys.stderr)
        sys.exit("demo-gif: FAILED: fix the renderer; the GIF was not written")

    if args.frames:
        with open(args.frames, "w", encoding="utf-8") as f:
            for n, (_, ms, rows) in enumerate(s.frames):
                f.write(f"--- frame {n} ({ms} ms)\n")
                for r in rows:
                    f.write(r + "\n")

    # One palette for every frame, taken from the last frame of each scene, so colours do not shift.
    held = s.held
    sheet = Image.new("RGB", (WIDTH, HEIGHT * len(held)))
    for k, im in enumerate(held):
        sheet.paste(im, (0, HEIGHT * k))
    palette = sheet.quantize(colors=48, dither=Image.Dither.NONE)
    images = [im.quantize(palette=palette, dither=Image.Dither.NONE) for im, _, _ in s.frames]
    images[0].save(args.out, save_all=True, append_images=images[1:],
                   duration=[ms for _, ms, _ in s.frames], loop=0, optimize=True, disposal=1)
    total = sum(ms for _, ms, _ in s.frames) / 1000
    size = os.path.getsize(args.out)
    print(f"demo-gif: wrote {os.path.relpath(args.out, ROOT)}: {len(images)} frames, "
          f"{total:.1f} s, {size // 1024} KiB; every row of every frame occurs in the transcript")


if __name__ == "__main__":
    main()
