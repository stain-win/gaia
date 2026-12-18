// Fixture app for the core-value test. It reads one secret from a plain
// environment variable and prints a short hash of it, never the value.
package main

import (
	"crypto/sha256"
	"fmt"
	"os"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL is not set")
		os.Exit(1)
	}
	sum := sha256.Sum256([]byte(url))
	fmt.Printf("fixture-app: database_url sha256 %x\n", sum[:6])
}
