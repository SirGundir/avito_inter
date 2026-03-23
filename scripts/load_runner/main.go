package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	mode := "default"
	if len(os.Args) > 1 {
		mode = strings.ToLower(strings.TrimSpace(os.Args[1]))
	}

	baseURL := envOr("BASE_URL", envOr("E2E_BASE_URL", "http://localhost:8081"))
	env := append(os.Environ(), "BASE_URL="+baseURL)

	if mode == "rps100" {
		env = append(env,
			"LOAD_PROFILE="+envOr("LOAD_PROFILE", "rps100"),
			"RATE="+envOr("RATE", "100"),
			"MIN_RPS_THRESHOLD="+envOr("MIN_RPS_THRESHOLD", "95"),
			"PRE_ALLOCATED_VUS="+envOr("PRE_ALLOCATED_VUS", "250"),
			"MAX_VUS="+envOr("MAX_VUS", "500"),
			"DURATION="+envOr("DURATION", "6m"),
		)
	}

	cmd := exec.Command("k6", "run", "tests/load/load_test.js")
	cmd.Env = env
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "k6 run failed: %v\n", err)
		os.Exit(1)
	}
}

func envOr(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}
