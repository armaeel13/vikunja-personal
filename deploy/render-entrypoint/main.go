// Entrypoint wrapper for deploying Vikunja on Render (and similar PaaS hosts).
// Maps Render's PORT and Neon's DATABASE_URL / DATABASE_URL_UNPOOLED into
// VIKUNJA_* environment variables before exec-ing vikunja web.
package main

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"syscall"
)

const vikunjaBin = "/app/vikunja/vikunja"

func main() {
	if port := strings.TrimSpace(os.Getenv("PORT")); port != "" && os.Getenv("VIKUNJA_SERVICE_INTERFACE") == "" {
		mustSetEnv("VIKUNJA_SERVICE_INTERFACE", ":"+port)
	}

	if os.Getenv("VIKUNJA_SERVICE_PUBLICURL") == "" && os.Getenv("VIKUNJA_CORS_ENABLE") == "" {
		// Prevent Vikunja from refusing to start when CORS is enabled with an empty publicurl;
		// leaving publicurl empty lets the SPA talk to its own origin on any host.
		mustSetEnv("VIKUNJA_CORS_ENABLE", "false")
	}

	if os.Getenv("VIKUNJA_DATABASE_HOST") == "" {
		connStr := strings.TrimSpace(os.Getenv("DATABASE_URL_UNPOOLED"))
		if connStr == "" {
			connStr = strings.TrimSpace(os.Getenv("DATABASE_URL"))
		}
		if connStr != "" {
			if err := applyPostgresURL(connStr); err != nil {
				fmt.Fprintf(os.Stderr, "render-entrypoint: invalid database URL: %v\n", err)
				os.Exit(1)
			}
		}
	}

	args := append([]string{vikunjaBin, "web"}, os.Args[1:]...)
	if err := syscall.Exec(vikunjaBin, args, os.Environ()); err != nil {
		fmt.Fprintf(os.Stderr, "render-entrypoint: exec %s failed: %v\n", vikunjaBin, err)
		os.Exit(1)
	}
}

func applyPostgresURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Host == "" {
		return fmt.Errorf("missing host")
	}

	user := ""
	pass := ""
	if u.User != nil {
		user = u.User.Username()
		pass, _ = u.User.Password()
	}

	dbName := strings.TrimPrefix(u.Path, "/")
	if dbName == "" {
		return fmt.Errorf("missing database name")
	}

	sslMode := u.Query().Get("sslmode")
	if sslMode == "" {
		sslMode = "require"
	}

	mustSetEnv("VIKUNJA_DATABASE_TYPE", "postgres")
	mustSetEnv("VIKUNJA_DATABASE_HOST", u.Host)
	mustSetEnv("VIKUNJA_DATABASE_USER", user)
	mustSetEnv("VIKUNJA_DATABASE_PASSWORD", pass)
	mustSetEnv("VIKUNJA_DATABASE_DATABASE", dbName)
	mustSetEnv("VIKUNJA_DATABASE_SSLMODE", sslMode)
	return nil
}

func mustSetEnv(key, val string) {
	if err := os.Setenv(key, val); err != nil {
		fmt.Fprintf(os.Stderr, "render-entrypoint: setenv %s: %v\n", key, err)
		os.Exit(1)
	}
}
