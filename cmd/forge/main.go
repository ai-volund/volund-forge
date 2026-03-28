// Command forge is the Volund Forge CLI for skill authors.
// It provides commands to create, develop, test, and publish skills
// to the Volund skill registry.
//
// Usage:
//
//	forge init <name>              — scaffold a new skill project
//	forge dev                      — start local MCP dev server
//	forge test                     — run skill tests
//	forge publish                  — publish skill to the registry
//	forge search <query>           — search the skill registry
//	forge info <name>              — show skill details
package main

import (
	"fmt"
	"os"

	"github.com/ai-volund/volund-forge/internal/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "forge: %v\n", err)
		os.Exit(1)
	}
}
