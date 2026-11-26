# Port pyfiglet (FIGlet) to Go

## What is in this repository
`/workspace/repo` is a checkout of **pyfiglet** (pinned commit `255827efbc09d662875dad50fa0edc1e1263bf45`, MIT licence), a pure-Python implementation of FIGlet that renders text as large banner letters using `.flf` FIGlet font files. The behaviour to reproduce is the command-line rendering performed by pyfiglet’s `Figlet`/rendering pipeline (including font loading, layout/smushing, width/wrapping, justification, direction, and the output transformations) for the options described below.

## What to build
Write a Go program in `/workspace/repo`.

- Running `go build -o /tmp/figlet .` in `/workspace/repo` must produce a command-line program at `/tmp/figlet`.
- `/tmp/figlet` must accept the same command-line options as pyfiglet for the following subset, followed by the text to render:
  - `-f FONT` (font name)
  - `-w COLS` (output width in columns)
  - `-j auto|left|center|right` (justification)
  - `-D auto|left-to-right|right-to-left` (direction)
  - `-r` (reverse/mirror image of output)
  - `-F` (flip output vertically)
  - `-s` (strip surrounding newlines)
  - `-n` (normalize surrounding newlines)
- For the same arguments, it must print the same output as pyfiglet to standard output, **byte for byte** (including all spaces and newlines). It must not print anything extra to standard output.

## Fonts
- The `.flf` font files may be moved to a different location, but they **must remain inside the repository**.
- The program must work correctly when invoked from **any working directory** (not only `/workspace/repo`), as long as the built binary and repository fonts are available as required by your implementation.

## Hard rules (checked)
1. Use the **Go standard library only** (no external modules in `go.mod`).
2. At the end, **no file whose name ends in `.py` may remain anywhere under `/workspace/repo`**.
3. `go build ./...` must succeed in `/workspace/repo`.

## Not checked
- Speed or memory use.
- The wording/contents of error messages.
- The options `-c` (color), `-L` (load/install font), `-l` (list fonts), and `-i` (font info).

## How you are graded
Hidden automatic test cases are run after you finish. The score is a weighted combination of: a successful build, removal of all `.py` files (together with a working solution), and the share of hidden cases whose output matches the original pyfiglet exactly. Partial credit is possible.
