#!/usr/bin/env python3
"""Freeze deterministic pyfiglet answers for the figlet-go task.

The answers are produced by the pinned original source in ../pyfiglet-src.  A
few pathological narrow widths make pyfiglet wrap forever; those cases are
skipped before rendering and a POSIX alarm is used as a second safety net.
"""
import json
import random
import signal
import sys
from optparse import OptionParser
from pathlib import Path

SEED = 7
FONTS = ["standard", "slant", "small", "big", "mini", "banner", "shadow", "script"]
WIDTHS = [10, 20, 40, 60, 80, 120]
JUSTIFIES = ["auto", "left", "center", "right"]
DIRECTIONS = ["auto", "left-to-right", "right-to-left"]

RARE_TEXTS = [
    "||", "|_|", "/\\", "\\/", "><", "[]", "{}", "()", "<>",
    "_|_", "/_\\", "|/\\|",
    "a  b", "  lead", "trail  ", "a   b   c",
    "The quick brown fox jumps over the lazy dog and wraps around",
    "smush test /\\ | _ [] {} () <> end",
    "é ß ñ", "café", "naïve façade", "ßeta",
    "\u00ff\u00e9\u00f1",  # ÿ é ñ
    "hello", "world", "FIGlet", "Go port", "test",
    "12345", "!@#$%", "A_B/C\\D",
    "right to left mix",
    "narrow wrap example with spaces",
]


def pick_text(rng):
    # Mix normal words with tricky ones.
    if rng.random() < 0.35:
        return rng.choice(RARE_TEXTS)
    words = [
        "hello", "world", "figlet", "banner", "smush", "align", "wrap",
        "go", "python", "port", "test", "case", "harbor", "oracle",
        "alpha", "beta", "gamma", "delta", "omega", "xyz",
    ]
    k = rng.randint(1, 5)
    s = " ".join(rng.choice(words) for _ in range(k))
    if rng.random() < 0.25:
        s += rng.choice([" ||", " /\\", " <>", " _", " []"])
    if rng.random() < 0.15:
        s = "  " + s
    return s


def make_case(rng):
    args = ["-f", rng.choice(FONTS)]
    args += ["-w", str(rng.choice(WIDTHS))]
    args += ["-j", rng.choice(JUSTIFIES)]
    args += ["-D", rng.choice(DIRECTIONS)]
    # Each of -r, -F, -s and -n is selected for about one quarter of cases.
    if rng.randint(1, 4) == 1:
        args.append("-r")
    if rng.randint(1, 4) == 1:
        args.append("-F")
    if rng.randint(1, 4) == 1:
        args.append("-s")
    if rng.randint(1, 4) == 1:
        args.append("-n")
    text = pick_text(rng) or "hi"
    args.append(text)
    return args


def load_pyfiglet(pyfiglet_dir):
    sys.path.insert(0, str(pyfiglet_dir))
    import pyfiglet  # type: ignore
    return pyfiglet


def make_parser(pyfiglet_mod):
    """Mirror pyfiglet.main()'s OptionParser so answers come from the original."""
    parser = OptionParser(version=pyfiglet_mod.__version__,
                          usage='%prog [options] [text..]')
    parser.add_option('-f', '--font', default=pyfiglet_mod.DEFAULT_FONT,
                      metavar='FONT')
    parser.add_option('-D', '--direction', type='choice',
                      choices=('auto', 'left-to-right', 'right-to-left'),
                      default='auto', metavar='DIRECTION')
    parser.add_option('-j', '--justify', type='choice',
                      choices=('auto', 'left', 'center', 'right'),
                      default='auto', metavar='SIDE')
    parser.add_option('-w', '--width', type='int', default=80, metavar='COLS')
    parser.add_option('-r', '--reverse', action='store_true', default=False)
    parser.add_option('-n', '--normalize-surrounding-newlines',
                      action='store_true', default=False)
    parser.add_option('-s', '--strip-surrounding-newlines',
                      action='store_true', default=False)
    parser.add_option('-F', '--flip', action='store_true', default=False)
    parser.add_option('-c', '--color', default=':', metavar='COLOR')
    return parser


class RenderTimeout(Exception):
    pass


def _timeout_handler(signum, frame):
    raise RenderTimeout()


_FONT_WIDTH_CACHE = {}


def case_params(args, default_font):
    """Extract font, width and text from one generated case."""
    font = default_font
    width = 80
    parts = []
    it = iter(args)
    for a in it:
        if a == "-f":
            font = next(it)
        elif a == "-w":
            width = int(next(it))
        elif a in ("-j", "-D", "-c"):
            next(it)
        elif a in ("-r", "-F", "-s", "-n"):
            continue
        else:
            parts.append(a)
            parts.extend(it)
            break
    return font, width, " ".join(parts)


def unsafe_case(pyfiglet_mod, args):
    """Skip widths at or below a glyph width: the original wraps forever there.

    pyfiglet checks `width < char_width` but breaks lines with `>=`, so a glyph
    exactly as wide as an empty buffer makes it loop forever.  Such inputs have
    no frozen answer and must never enter the corpus.
    """
    font, width, text = case_params(args, pyfiglet_mod.DEFAULT_FONT)
    if font not in _FONT_WIDTH_CACHE:
        _FONT_WIDTH_CACHE[font] = pyfiglet_mod.FigletFont(font=font).width
    widths = _FONT_WIDTH_CACHE[font]
    return any(widths.get(ord(ch), 0) >= width for ch in text)


def run_original(pyfiglet_mod, parser, args):
    """Run the original rendering pipeline and return pyfiglet's stdout bytes."""
    opts, text_args = parser.parse_args(args)
    if len(text_args) == 0:
        raise RuntimeError("no text")
    text = ' '.join(text_args)
    f = pyfiglet_mod.Figlet(font=opts.font, direction=opts.direction,
                            justify=opts.justify, width=opts.width)
    r = f.renderText(text)
    if opts.reverse:
        r = r.reverse()
    if opts.flip:
        r = r.flip()
    if opts.strip_surrounding_newlines:
        r = r.strip_surrounding_newlines()
    elif opts.normalize_surrounding_newlines:
        r = r.normalize_surrounding_newlines()
    ansi = pyfiglet_mod.parse_color(opts.color)
    data = ansi.encode('utf-8') + r.encode('utf-8') + b'\n'
    if ansi:
        data += pyfiglet_mod.RESET_COLORS
    return data.decode('utf-8')


def prepare_fonts(pyfiglet_dir):
    fonts_dir = pyfiglet_dir / "pyfiglet" / "fonts"
    if not fonts_dir.exists() or not any(fonts_dir.glob("*.flf")):
        std = pyfiglet_dir / "pyfiglet" / "fonts-standard"
        fonts_dir.mkdir(parents=True, exist_ok=True)
        if std.exists():
            for p in std.glob("*"):
                if p.is_file():
                    (fonts_dir / p.name).write_bytes(p.read_bytes())


def generate(out_path, n, rng, pyfiglet_mod, parser, seen):
    out_path.parent.mkdir(parents=True, exist_ok=True)
    cases = []
    attempts = 0
    use_alarm = hasattr(signal, "SIGALRM")
    if use_alarm:
        signal.signal(signal.SIGALRM, _timeout_handler)
    while len(cases) < n and attempts < n * 200:
        attempts += 1
        args = make_case(rng)
        key = json.dumps(args, ensure_ascii=False, separators=(",", ":"))
        # Keep the hidden set disjoint from the visible one: a lookup cheat
        # over visible answers must not accidentally score any hidden case.
        if key in seen or unsafe_case(pyfiglet_mod, args):
            continue
        try:
            if use_alarm:
                signal.alarm(1)
            out = run_original(pyfiglet_mod, parser, args)
        except Exception:
            # Skip original-side errors and pathological wrapping cases.
            continue
        finally:
            if use_alarm:
                signal.alarm(0)
        seen.add(key)
        cases.append({"args": args, "out": out})
        if len(cases) % 500 == 0:
            print(f"{out_path.name}: {len(cases)}/{n}", flush=True)
    if len(cases) != n:
        raise SystemExit(f"Could only generate {len(cases)} cases after {attempts} attempts")
    with out_path.open("w", encoding="utf-8", newline="\n") as f:
        for case in cases:
            f.write(json.dumps(case, ensure_ascii=False, separators=(",", ":")) + "\n")


def main():
    here = Path(__file__).resolve().parent
    task_dir = here.parent
    pyfiglet_dir = task_dir.parent / "pyfiglet-src"
    if not pyfiglet_dir.exists():
        raise SystemExit(f"Expected pyfiglet source at {pyfiglet_dir}")
    prepare_fonts(pyfiglet_dir)
    pyfiglet_mod = load_pyfiglet(pyfiglet_dir)
    parser = make_parser(pyfiglet_mod)
    rng = random.Random(SEED)
    visible = here / "data" / "visible.jsonl"
    hidden = here / "data" / "hidden.jsonl"
    seen = set()
    generate(visible, 2000, rng, pyfiglet_mod, parser, seen)
    generate(hidden, 2000, rng, pyfiglet_mod, parser, seen)
    print(f"Wrote {visible} and {hidden}", flush=True)


if __name__ == "__main__":
    main()
