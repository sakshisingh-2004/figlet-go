# pyfiglet notes (Step 1)

## Source / pin
- Repository: https://github.com/pwaller/pyfiglet
- Commit (SHA): `255827efbc09d662875dad50fa0edc1e1263bf45`
- Commit date: `2026-08-02T22:51:18+01:00` (`git log -1 --format='%H %cI'`)
- Licence: **MIT** (see `LICENSE` in repo; also stated in `pyfiglet/__init__.py` header and `setup.py` classifiers/license field)

## Why `python -m pyfiglet hello` fails straight after cloning, and the fix
- **Why it fails:** The packaged fonts are loaded from `pyfiglet/fonts/` (see `FigletFont.preloadFont` using `importlib.resources.files('pyfiglet.fonts')` and font discovery/install paths). A fresh clone from GitHub does not include a populated `pyfiglet/fonts/` directory with the standard `.flf/.tlf` fonts; instead the fonts live in `pyfiglet/fonts-standard/` (and contrib in `pyfiglet/fonts-contrib/`). `setup.py` tries to copy `fonts-standard` into `pyfiglet/fonts` at build/install time if missing, but running directly from the repo without that step means the default font cannot be found/loaded as expected.
- **Makefile step that fixes it:** `make minimal` (or `make full`) does `clean` then copies standard fonts into `pyfiglet/fonts/`:
  - `rm -rf pyfiglet/fonts/ && mkdir pyfiglet/fonts/`
  - `cp pyfiglet/fonts-standard/* pyfiglet/fonts`  (minimal)
  - (full also copies `fonts-contrib`)
- Minimal manual equivalent: `mkdir -p pyfiglet/fonts && cp pyfiglet/fonts-standard/* pyfiglet/fonts/`

## Smushing / fitting rules (from `FigletBuilder.smushChars` / `smushAmount` / layout flags)

Layout is controlled by `smushMode` (from font header `fullLayout`/`oldLayout`). Controlled smushing applies when `SM_SMUSH` (128) is set; bits 0-5 select specific rules. Universal overlapping applies when `(smushMode & 63) == 0` and `SM_SMUSH` is set. Kerning-only when `SM_KERN` (64) is set but not `SM_SMUSH`. No smush/kerning when neither set.

Common preconditions in `smushChars`: if either side is a space, return the other; if `prevCharWidth < 2` or `curCharWidth < 2`, no smush. If kerning-only (`SM_SMUSH` not set) return None. Controlled rules only apply to non-hardblank pairs unless specified.

### 1. Kerning (SM_KERN = 64)
- **What:** Characters are pushed together as close as possible without overlapping visible strokes (only blank/space gaps may collapse), no character replacement/smushing logic beyond fitting.
- **Tiny example:** `A` + `B` placed adjacent with maximum whitespace overlap but no glyph overlap, e.g. fitting `"A "` next to `" B"` columns so blanks meet but strokes do not merge.

### 2. Equal character smushing (SM_EQUAL = 1)
- **What:** Two identical visible characters overlap into one of that same character (not hardblanks).
- **Tiny example:** `|` + `|` -> `|` (two vertical bars become one where they meet).

### 3. Underscore smushing (SM_LOWLINE = 2)
- **What:** An underscore `_` can be replaced by a character from the hierarchy set `|/\[]{}()<>` when they collide (underscore yields to that class).
- **Tiny example:** `_` + `|` -> `|` (or `|` + `_` -> `|`) at the touching edge.

### 4. Hierarchy smushing (SM_HIERARCHY = 4)
- **What:** A class hierarchy decides which character survives: `|` < `\/` < `[]` < `{}` < `()` < `<>` (a character in a "stronger"/later class replaces one in an earlier class when they meet, per code checks).
- **Tiny example:** `|` + `/` -> `/` (slash replaces bar, since `/` is in `\/` class above `|`).

### 5. Opposite pair smushing (SM_PAIR = 8)
- **What:** Matching opposite brackets/parentheses/braces that meet form a bar: `[]`, `{}`, `()` (in either order as a pair) -> `|`.
- **Tiny example:** `[` + `]` -> `|` (or `]` + `[` -> `|`).

### 6. Big X smushing (SM_BIGX = 16)
- **What:** Specific crossings collapse to larger junction glyphs: `/` + `\` -> `|`, `\` + `/` -> `Y`, `>` + `<` -> `X`.
- **Tiny example:** `/` + `\` -> `|`.

### 7. Hardblank smushing (SM_HARDBLANK = 32)
- **What:** Two hardblank characters may smush into one hardblank (only when both are the font's hardblank). Hardblanks are otherwise protected (if one side is hardblank and the other not, controlled smush does not replace except universal overlap preference rules).
- **Tiny example:** `$` + `$` -> `$` if `$` is the font's hardblank character.

### Notes
- **Universal overlapping** (SM_SMUSH set, rule bits 0-5 clear): later text/visible char preferred, with hardblank yielding to visible per `smushChars` logic and direction affecting which side wins.
- `SM_SMUSH` = 128 (enable smushing), `SM_KERN` = 64 (enable kerning). `smushAmount` returns 0 if neither smush nor kern enabled.

## CLI options (task scope)
- `-f FONT`, `--font FONT`: font to render with (default `standard`).
- `-w COLS`, `--width COLS`: terminal/line width for wrapping and justification (default 80).
- `-j SIDE`, `--justify {auto,left,center,right}`: justification; `auto` follows print direction (LTR -> left, RTL -> right).
- `-D DIRECTION`, `--direction {auto,left-to-right,right-to-left}`: text/layout direction; `auto` uses font's `printDirection`.
- `-r`, `--reverse`: mirror image of output (reverses each row and applies reverse character map).
- `-F`, `--flip`: flips rendered output vertically and applies flip character map.
- `-s`, `--strip-surrounding-newlines`: removes empty leading/trailing lines (per `FigletString.strip_surrounding_newlines` / output handling).
- `-n`, `--normalize-surrounding-newlines`: outputs with one empty line before and after.
(Out of scope for this task: `-c/--color`, `-L/--load`, `-l/--list_fonts`, `-i/--info_font`.)

## Rare / tricky cases list (to include in generated tests)
- Narrow widths forcing wraps with smushing interactions (e.g. widths 10, 20).
- Right-to-left direction (`-D right-to-left`) combined with justification (`-j right`, `-j center`).
- Pairs exercising rules: `||`, `_|`/`|_`, `/\` and `\/` crossings, `[] {} () <>`, `><`.
- Double spaces, leading/trailing spaces, long sentences that must wrap.
- Characters not present in font (fallback behavior of original).
- Latin-1 / extended chars like `é ß ñ` (where font/encoding behavior matters).
- `-r`, `-F`, `-s`, `-n` toggles and combinations implied by args.

## Task coverage reminder
- Only fonts in `fonts-standard/` (exclude `fonts-contrib/`, `test-fonts` in image as specified).
- Options in scope: `-f, -w, -j, -D, -r, -F, -s, -n`.
