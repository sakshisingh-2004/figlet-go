# figlet-go — a complete Harbor task

Port of [`pwaller/pyfiglet`](https://github.com/pwaller/pyfiglet)
(MIT, commit `255827efbc09d662875dad50fa0edc1e1263bf45`) to Go, built as a
graded Harbor task.

The agent only sees `instruction.md` and the container. `solution/`, `tests/`
and `cheat/` stay hidden. The answer sheets were frozen from the original
implementation only; no `"out"` was written by hand.

## Layout

```
figlet-go/
├── instruction.md          # the only file the agent reads
├── task.toml               # author, timeouts, resources, verifier mode
├── .harborignore           # Harbor: keep cheat/screenshots/jobs out of uploads
├── .gitignore              # git: keep cheat/jobs out of the push
├── NOTES.md                # Step 1 evidence: SHA, date, licence, font setup, rules
├── environment/
│   └── Dockerfile          # two stages: source fetch + player's Go room
├── solution/
│   ├── solve.sh            # installs the Go port, removes every .py, builds
│   ├── main.go             # verified byte-for-byte port (stdlib only)
│   ├── maps.go             # generated 256-entry reverse/flip maps
│   └── go.mod
├── tests/
│   ├── gen.py              # seed 7; 2000 visible + 2000 hidden cases
│   ├── data/               # frozen JSONL answer sheets
│   ├── grade.go            # Go grader: build 1, no_python 1, behaviour 4
│   ├── test.sh             # cd /tests && go run grade.go
│   └── secret.b64          # only printed when behaviour == 1.0
├── cheat/
│   └── solve.sh            # replays visible answers (never sees hidden)
└── screenshot/             # real reward captures: oracle, nop, cheat
```

## Expected rewards (verified in real Harbor runs)

| Run | build | no_python | behaviour | reward | job folder |
| --- | --- | --- | --- | --- | --- |
| nothing (`nop`) | 0 | 0 | 0 | **0.0** | `jobs/nop` |
| cheat (visible lookup only) | 1 | 0 | 0 | **0.1667** | `jobs/cheat` |
| oracle | 1 | 1 | 1.0 | **1.0** | `jobs/oracle` |

Hidden cases are disjoint from visible cases, so the lookup cheat scores
`1/6` and never unlocks the secret. `harbor lint` prints the expected
`shared-verifier` warning because this lesson deliberately uses the shared
verifier.

## Regenerating the answer sheets

```powershell
docker run --rm -v "${PWD}:/task" golang:1.23-alpine3.20 `
  sh -c 'apk add --no-cache python3 >/dev/null && python3 /task/figlet-go/tests/gen.py'
```

`gen.py` uses `random.seed(7)`, renders each input through the pinned original
pyfiglet CLI pipeline, skips the original's pathological wrapping cases, and
is byte-identical on every rerun. Do not edit `tests/data/*` by hand.

## Commands

```powershell
harbor lint .\figlet-go
harbor run -p .\figlet-go -a oracle -o .\figlet-go\jobs --job-name oracle
harbor run -p .\figlet-go -a nop    -o .\figlet-go\jobs --job-name nop

# cheat check (put the real solution back afterwards)
Copy-Item .\figlet-go\solution\solve.sh .\figlet-go\solution\solve.real.sh
Copy-Item .\figlet-go\cheat\solve.sh    .\figlet-go\solution\solve.sh -Force
harbor run -p .\figlet-go -a oracle -o .\figlet-go\jobs --job-name cheat
Move-Item -Force .\figlet-go\solution\solve.real.sh .\figlet-go\solution\solve.sh
```

## Two honest lines

- **Smushing rule that broke the port most:** the hierarchy/lowline layer — `_` and `|` must be tested against the whole `/\\[]{}()<>` class *and* in reverse order; getting that symmetry wrong silently changed `_|_` and `|/\` cases under right-to-left rendering.
- **Docker trap I hit:** stage 1 must finish pyfiglet's own Makefile font setup (`cp fonts-standard/* pyfiglet/fonts/`) because the build only sees `environment/`, while stage 2 has no Python and no git to repair a missing `fonts/` directory.

## Secrets

- Task secret, shown by the grader only at `behaviour == 1.0`: **nice port, human**
- Page secret, rendered with the oracle's Go binary: **go touch grass**

GitHub: https://github.com/sakshisingh-2004/figlet-go
