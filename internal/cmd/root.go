// Package cmd implements the Forge CLI commands.
package cmd

import (
	"flag"
	"fmt"
	"os"
)

// Execute parses args and runs the appropriate subcommand.
func Execute() error {
	if len(os.Args) < 2 {
		printUsage()
		return nil
	}

	switch os.Args[1] {
	case "init":
		return runInit(os.Args[2:])
	case "dev":
		return runDev(os.Args[2:])
	case "test":
		return runTest(os.Args[2:])
	case "publish":
		return runPublish(os.Args[2:])
	case "search":
		return runSearch(os.Args[2:])
	case "info":
		return runInfo(os.Args[2:])
	case "version":
		fmt.Println("forge v0.1.0")
		return nil
	case "help", "-h", "--help":
		printUsage()
		return nil
	default:
		return fmt.Errorf("unknown command %q — run 'forge help' for usage", os.Args[1])
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `Volund Forge — Skill Development CLI

Usage:
  forge <command> [arguments]

Commands:
  init <name>       Scaffold a new skill project
  dev               Start local MCP dev server for testing
  test              Run skill validation and tests
  publish           Publish skill to the Forge registry
  search <query>    Search the skill registry
  info <name>       Show details for a published skill
  version           Print version

Environment:
  FORGE_REGISTRY_URL   Registry API URL (default: http://localhost:8080)
  FORGE_API_TOKEN      API token for authenticated operations

`)
}

func registryURL() string {
	if u := os.Getenv("FORGE_REGISTRY_URL"); u != "" {
		return u
	}
	return "http://localhost:8080"
}

func apiToken() string {
	return os.Getenv("FORGE_API_TOKEN")
}

func requireArgs(args []string, n int, usage string) error {
	if len(args) < n {
		return fmt.Errorf("usage: forge %s", usage)
	}
	return nil
}

// newFlagSet creates a flag set with the given name that exits on error.
func newFlagSet(name string) *flag.FlagSet {
	return flag.NewFlagSet(name, flag.ExitOnError)
}
