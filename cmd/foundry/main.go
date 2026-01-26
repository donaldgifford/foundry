// Package main provides the entrypoint for the omni binary.
package main

import (
	"log"
	"os"

	"github.com/donaldgifford/foundry/cmd/foundry/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		log.Fatalf("failed to run foundary: %s", err)
		os.Exit(1)
	}
}
