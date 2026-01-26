// Package main provides the entrypoint for the foundaryctl binary.
package main

import (
	"log"
	"os"

	"github.com/donaldgifford/foundry/cmd/foundryctl/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		log.Fatalf("failed to run server: %s", err)
		os.Exit(1)
	}
}
