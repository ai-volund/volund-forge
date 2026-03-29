package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

func runPublish(args []string) error {
	fs := newFlagSet("publish")
	dryRun := fs.Bool("dry-run", false, "validate but don't publish")
	if err := fs.Parse(args); err != nil {
		return err
	}

	spec, err := loadSkillSpec()
	if err != nil {
		return err
	}

	// Read the readme if it exists.
	readmeContent := ""
	if data, err := os.ReadFile("README.md"); err == nil {
		readmeContent = string(data)
	}

	// Run security audit before publishing.
	report := AuditSkill(spec)

	// Print warnings.
	for _, w := range report.Warnings {
		fmt.Printf("  ⚠ %s\n", w)
	}
	// Print errors.
	for _, e := range report.Errors {
		fmt.Printf("  ✗ %s\n", e)
	}

	if report.HasErrors() {
		return fmt.Errorf("security audit failed with %d error(s) — fix issues before publishing", len(report.Errors))
	}

	if len(report.Warnings) > 0 {
		fmt.Printf("\n  %d warning(s) — proceeding with publish\n\n", len(report.Warnings))
	}

	fmt.Printf("Publishing %s@%s to %s...\n", spec.Name, spec.Version, registryURL())

	if *dryRun {
		fmt.Println("(dry run — skipping actual publish)")
		return nil
	}

	token := apiToken()
	if token == "" {
		return fmt.Errorf("FORGE_API_TOKEN is required for publishing — set it in your environment")
	}

	payload := map[string]any{
		"name":        spec.Name,
		"version":     spec.Version,
		"description": spec.Description,
		"author":      spec.Author,
		"type":        spec.Type,
		"tags":        spec.Tags,
		"spec":        spec.Spec,
		"readme":      readmeContent,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	req, err := http.NewRequest("POST", registryURL()+"/v1/forge/skills", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("publish request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == http.StatusConflict {
		return fmt.Errorf("skill %q already exists — use a different name or update the existing skill", spec.Name)
	}
	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("publish failed (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	var result map[string]any
	if err := json.Unmarshal(respBody, &result); err == nil {
		fmt.Printf("✓ Published %s@%s (id: %s)\n", spec.Name, spec.Version, result["id"])
	} else {
		fmt.Printf("✓ Published %s@%s\n", spec.Name, spec.Version)
	}

	return nil
}
