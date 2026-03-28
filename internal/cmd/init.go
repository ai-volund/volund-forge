package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func runInit(args []string) error {
	if err := requireArgs(args, 1, "init <name>"); err != nil {
		return err
	}

	name := args[0]
	dir := filepath.Join(".", name)

	if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("directory %q already exists", dir)
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}

	files := map[string]string{
		"skill.json":  skillJSON(name),
		"README.md":   readme(name),
		"Dockerfile":  dockerfile(),
		".gitignore":  gitignore(),
		"prompt.md":   promptTemplate(name),
	}

	for filename, content := range files {
		path := filepath.Join(dir, filename)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", filename, err)
		}
	}

	fmt.Printf("✓ Created skill project %q in ./%s\n", name, name)
	fmt.Println("\nNext steps:")
	fmt.Println("  cd", name)
	fmt.Println("  forge dev      — start local MCP dev server")
	fmt.Println("  forge test     — validate skill spec")
	fmt.Println("  forge publish  — publish to the Forge registry")
	return nil
}

func skillJSON(name string) string {
	return fmt.Sprintf(`{
  "name": %q,
  "version": "0.1.0",
  "description": "",
  "author": "",
  "type": "prompt",
  "tags": [],
  "spec": {
    "prompt_file": "prompt.md"
  }
}
`, name)
}

func readme(name string) string {
	title := strings.ReplaceAll(name, "-", " ")
	return fmt.Sprintf("# %s\n\nA Volund skill.\n\n## Usage\n\n```bash\nforge dev      # start local dev server\nforge test     # validate skill\nforge publish  # publish to registry\n```\n", title)
}

func dockerfile() string {
	return `FROM debian:bookworm-slim

WORKDIR /skill
COPY . .

# For MCP skills, add your server binary/runtime here.
# For prompt skills, this Dockerfile is optional.

ENTRYPOINT ["/bin/sh"]
`
}

func gitignore() string {
	return `# Build artifacts
/bin/
/dist/

# OS
.DS_Store
`
}

func promptTemplate(name string) string {
	return fmt.Sprintf(`# %s

You are a helpful assistant with the %s skill.

## Instructions

Describe what this skill does and how the agent should behave when using it.
`, name, name)
}
