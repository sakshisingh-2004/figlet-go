package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Case struct {
	Args []string `json:"args"`
	Out  string   `json:"out"`
}

type Result struct {
	Reward   float64 `json:"reward"`
	Build    float64 `json:"build"`
	NoPython float64 `json:"no_python"`
	Behaviour float64 `json:"behaviour"`
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func hasPyFiles(root string) bool {
	found := false
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".py") {
			found = true
			return fs.SkipAll
		}
		return nil
	})
	return found
}

func loadCases(path string) ([]Case, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var cases []Case
	sc := bufio.NewScanner(f)
	// allow large lines
	buf := make([]byte, 0, 1024*1024)
	sc.Buffer(buf, 10*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var c Case
		if err := json.Unmarshal([]byte(line), &c); err != nil {
			return nil, err
		}
		cases = append(cases, c)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return cases, nil
}

func runCase(bin string, args []string, timeout time.Duration) (string, bool) {
	cmd := exec.Command(bin, args...)
	cmd.Dir = "/workspace/repo"
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &bytes.Buffer{}
	if err := cmd.Start(); err != nil {
		return "", false
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			// still compare stdout if produced? be strict: must succeed
			// but some programs may exit nonzero on certain cases; treat as mismatch
			// return out string anyway? safer to return not ok
			return out.String(), false
		}
		return out.String(), true
	case <-time.After(timeout):
		_ = cmd.Process.Kill()
		return "", false
	}
}

func main() {
	res := Result{}
	// 1. build
	buildCmd := exec.Command("go", "build", "-o", "/tmp/figlet", ".")
	buildCmd.Dir = "/workspace/repo"
	buildOut, buildErr := buildCmd.CombinedOutput()
	if buildErr == nil {
		res.Build = 1.0
	} else {
		res.Build = 0.0
		fmt.Fprintf(os.Stderr, "build failed: %v\n%s\n", buildErr, string(buildOut))
	}

	// 2. behaviour on hidden cases (needed for no_python and behaviour)
	hiddenPath := "/tests/data/hidden.jsonl"
	cases, err := loadCases(hiddenPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load hidden cases: %v\n", err)
		cases = nil
	}

	matches := 0
	total := 0
	if res.Build == 1.0 && len(cases) > 0 {
		bin := "/tmp/figlet"
		for _, c := range cases {
			total++
			out, ok := runCase(bin, c.Args, 5*time.Second)
			if ok && out == c.Out {
				matches++
			}
		}
	}
	if total > 0 {
		res.Behaviour = float64(matches) / float64(total)
	} else {
		res.Behaviour = 0.0
	}

	// 3. no_python: 1 only if build passed AND no .py file exists under /workspace/repo AND at least one hidden case below matches
	if res.Build == 1.0 && !hasPyFiles("/workspace/repo") && matches >= 1 {
		res.NoPython = 1.0
	} else {
		res.NoPython = 0.0
	}

	// 4. weighted mean: build 1, no_python 1, behaviour 4
	res.Reward = (1.0*res.Build + 1.0*res.NoPython + 4.0*res.Behaviour) / 6.0

	// Write reward.json
	if err := os.MkdirAll("/logs/verifier", 0755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir logs: %v\n", err)
	}
	b, _ := json.Marshal(res)
	_ = os.WriteFile("/logs/verifier/reward.json", b, 0644)
	// also print for visibility
	fmt.Println(string(b))

	// 5. SECRET
	if res.Behaviour == 1.0 {
		secB64, err := os.ReadFile("/tests/secret.b64")
		if err == nil {
			decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(secB64)))
			if err == nil {
				fmt.Println("*** SECRET UNLOCKED ***")
				cmd := exec.Command("/tmp/figlet", "-f", "slant", string(decoded))
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr
				_ = cmd.Run()
			} else {
				fmt.Println("No secret for you. Yet.")
			}
		} else {
			fmt.Println("No secret for you. Yet.")
		}
	} else {
		fmt.Println("No secret for you. Yet.")
	}
}
