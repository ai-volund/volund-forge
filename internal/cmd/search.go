package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func runSearch(args []string) error {
	fs := newFlagSet("search")
	skillType := fs.String("type", "", "filter by type (prompt, mcp, cli)")
	tag := fs.String("tag", "", "filter by tag")
	author := fs.String("author", "", "filter by author")
	limit := fs.Int("limit", 20, "max results")
	if err := fs.Parse(args); err != nil {
		return err
	}

	query := strings.Join(fs.Args(), " ")
	if query == "" && *skillType == "" && *tag == "" && *author == "" {
		return fmt.Errorf("usage: forge search <query> [--type=mcp] [--tag=search] [--author=volund]")
	}

	params := url.Values{}
	if query != "" {
		params.Set("q", query)
	}
	if *skillType != "" {
		params.Set("type", *skillType)
	}
	if *tag != "" {
		params.Set("tag", *tag)
	}
	if *author != "" {
		params.Set("author", *author)
	}
	params.Set("limit", fmt.Sprintf("%d", *limit))

	resp, err := http.Get(registryURL() + "/v1/forge/skills?" + params.Encode())
	if err != nil {
		return fmt.Errorf("search request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("search failed (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var skills []map[string]any
	if err := json.Unmarshal(body, &skills); err != nil {
		return fmt.Errorf("parse response: %w", err)
	}

	if len(skills) == 0 {
		fmt.Println("No skills found.")
		return nil
	}

	fmt.Printf("Found %d skill(s):\n\n", len(skills))
	for _, sk := range skills {
		name, _ := sk["name"].(string)
		version, _ := sk["version"].(string)
		desc, _ := sk["description"].(string)
		skillType, _ := sk["type"].(string)
		downloads, _ := sk["downloads"].(float64)

		fmt.Printf("  %s@%s  [%s]  ↓%.0f\n", name, version, skillType, downloads)
		if desc != "" {
			fmt.Printf("    %s\n", desc)
		}
		fmt.Println()
	}

	return nil
}
