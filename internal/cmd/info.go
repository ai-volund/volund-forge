package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func runInfo(args []string) error {
	if err := requireArgs(args, 1, "info <name>"); err != nil {
		return err
	}

	name := args[0]

	resp, err := http.Get(registryURL() + "/v1/forge/skills/" + name)
	if err != nil {
		return fmt.Errorf("info request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("skill %q not found", name)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("info failed (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var sk map[string]any
	if err := json.Unmarshal(body, &sk); err != nil {
		return fmt.Errorf("parse response: %w", err)
	}

	name, _ = sk["name"].(string)
	version, _ := sk["version"].(string)
	desc, _ := sk["description"].(string)
	author, _ := sk["author"].(string)
	skillType, _ := sk["type"].(string)
	downloads, _ := sk["downloads"].(float64)
	published, _ := sk["published"].(bool)
	createdAt, _ := sk["created_at"].(string)
	updatedAt, _ := sk["updated_at"].(string)
	readme, _ := sk["readme"].(string)

	fmt.Printf("%s@%s\n", name, version)
	fmt.Printf("  Type:       %s\n", skillType)
	fmt.Printf("  Author:     %s\n", author)
	fmt.Printf("  Downloads:  %.0f\n", downloads)
	fmt.Printf("  Published:  %v\n", published)
	fmt.Printf("  Created:    %s\n", createdAt)
	fmt.Printf("  Updated:    %s\n", updatedAt)

	if desc != "" {
		fmt.Printf("\n  %s\n", desc)
	}

	if tags, ok := sk["tags"].([]any); ok && len(tags) > 0 {
		tagStrs := make([]string, len(tags))
		for i, t := range tags {
			tagStrs[i], _ = t.(string)
		}
		fmt.Printf("\n  Tags: %s\n", strings.Join(tagStrs, ", "))
	}

	if readme != "" {
		fmt.Printf("\n--- README ---\n%s\n", readme)
	}

	return nil
}
