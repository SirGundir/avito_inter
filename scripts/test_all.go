package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	if err := run("docker", "compose", "-f", "docker-compose.test.yaml", "up", "-d", "--build"); err != nil {
		fatal("failed to start test environment", err)
	}
	defer func() {
		if err := run("docker", "compose", "-f", "docker-compose.test.yaml", "down", "-v"); err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to stop test environment: %v\n", err)
		}
	}()

	if err := run("go", "test", "./tests/unit/...", "-v"); err != nil {
		fatal("unit tests failed", err)
	}

	integrationEnv := os.Environ()
	integrationEnv = append(integrationEnv,
		"TEST_DB_HOST=localhost",
		"TEST_DB_PORT=5433",
		"TEST_DB_USER=postgres",
		"TEST_DB_PASSWORD=postgres",
		"TEST_DB_NAME=room_booking_test",
	)
	if err := runWithEnv(integrationEnv, "go", "test", "./tests/integrations/...", "-v"); err != nil {
		fatal("integration tests failed", err)
	}

	e2eEnv := os.Environ()
	baseURL := "http://localhost:8081"
	if port := os.Getenv("TEST_APP_PORT"); port != "" {
		baseURL = "http://localhost:" + port
	}
	e2eEnv = append(e2eEnv, "E2E_BASE_URL="+baseURL)
	if err := runWithEnv(e2eEnv, "go", "test", "./tests/e2e/...", "-v"); err != nil {
		fatal("e2e tests failed", err)
	}
}

func run(name string, args ...string) error {
	return runWithEnv(os.Environ(), name, args...)
}

func runWithEnv(env []string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Env = env
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func fatal(msg string, err error) {
	fmt.Fprintf(os.Stderr, "%s: %v\n", msg, err)
	os.Exit(1)
}
