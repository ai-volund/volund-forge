package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func runTest(args []string) error {
	fs := newFlagSet("test")
	verbose := fs.Bool("v", false, "verbose output")
	if err := fs.Parse(args); err != nil {
		return err
	}

	spec, err := loadSkillSpec()
	if err != nil {
		return err
	}

	fmt.Printf("Validating skill %q...\n\n", spec.Name)

	var errors []string
	var warnings []string

	// Required fields.
	if spec.Name == "" {
		errors = append(errors, "name is required")
	}
	if spec.Type == "" {
		errors = append(errors, "type is required (prompt, mcp, or cli)")
	} else if spec.Type != "prompt" && spec.Type != "mcp" && spec.Type != "cli" {
		errors = append(errors, fmt.Sprintf("unknown type %q — must be prompt, mcp, or cli", spec.Type))
	}

	// Recommended fields.
	if spec.Version == "" {
		warnings = append(warnings, "version not set (will default to 0.0.1)")
	}
	if spec.Description == "" {
		warnings = append(warnings, "description is empty — add one for discoverability")
	}
	if spec.Author == "" {
		warnings = append(warnings, "author is empty")
	}
	if len(spec.Tags) == 0 {
		warnings = append(warnings, "no tags — adding tags improves search results")
	}

	// Type-specific validation.
	switch spec.Type {
	case "prompt":
		errors, warnings = validatePromptSkill(spec, errors, warnings, *verbose)
	case "mcp":
		errors, warnings = validateMCPSkill(spec, errors, warnings)
	case "cli":
		errors, warnings = validateCLISkill(spec, errors, warnings)
	}

	// Report.
	for _, w := range warnings {
		fmt.Printf("  ⚠ %s\n", w)
	}
	for _, e := range errors {
		fmt.Printf("  ✗ %s\n", e)
	}

	if len(errors) == 0 {
		fmt.Printf("\n✓ Skill %q is valid", spec.Name)
		if len(warnings) > 0 {
			fmt.Printf(" (%d warning(s))", len(warnings))
		}
		fmt.Println()
		return nil
	}

	return fmt.Errorf("validation failed with %d error(s)", len(errors))
}

func validatePromptSkill(spec *skillSpec, errors, warnings []string, verbose bool) ([]string, []string) {
	var ps promptSpec
	if spec.Spec != nil {
		_ = json.Unmarshal(spec.Spec, &ps)
	}
	if ps.PromptFile == "" {
		ps.PromptFile = "prompt.md"
	}

	data, err := os.ReadFile(ps.PromptFile)
	if err != nil {
		errors = append(errors, fmt.Sprintf("cannot read prompt file %q: %v", ps.PromptFile, err))
	} else {
		content := strings.TrimSpace(string(data))
		if content == "" {
			errors = append(errors, "prompt file is empty")
		} else if verbose {
			fmt.Printf("  ✓ prompt file %s (%d bytes)\n", ps.PromptFile, len(data))
		}
	}

	return errors, warnings
}

func validateMCPSkill(spec *skillSpec, errors, warnings []string) ([]string, []string) {
	var ms struct {
		Command string   `json:"command"`
		Args    []string `json:"args"`
	}
	if spec.Spec != nil {
		_ = json.Unmarshal(spec.Spec, &ms)
	}
	if ms.Command == "" {
		errors = append(errors, "MCP skill spec must include a command")
	}
	return errors, warnings
}

func validateCLISkill(spec *skillSpec, errors, warnings []string) ([]string, []string) {
	var cs struct {
		Binary          string   `json:"binary"`
		AllowedCommands []string `json:"allowed_commands"`
	}
	if spec.Spec != nil {
		_ = json.Unmarshal(spec.Spec, &cs)
	}
	if cs.Binary == "" {
		errors = append(errors, "CLI skill spec must include a binary")
	}
	if len(cs.AllowedCommands) == 0 {
		errors = append(errors, "CLI skill spec must include at least one allowed_command")
	}
	return errors, warnings
}
