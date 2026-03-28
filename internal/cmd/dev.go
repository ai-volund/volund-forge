package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

func runDev(args []string) error {
	fs := newFlagSet("dev")
	port := fs.Int("port", 3000, "port for MCP dev server")
	if err := fs.Parse(args); err != nil {
		return err
	}

	spec, err := loadSkillSpec()
	if err != nil {
		return err
	}

	fmt.Printf("Starting dev server for %q (type: %s) on :%d\n", spec.Name, spec.Type, *port)

	switch spec.Type {
	case "prompt":
		return runPromptDev(spec, *port)
	case "mcp":
		return runMCPDev(spec, *port)
	case "cli":
		return runCLIDev(spec, *port)
	default:
		return fmt.Errorf("unsupported skill type %q", spec.Type)
	}
}

type skillSpec struct {
	Name        string          `json:"name"`
	Version     string          `json:"version"`
	Description string          `json:"description"`
	Author      string          `json:"author"`
	Type        string          `json:"type"`
	Tags        []string        `json:"tags"`
	Spec        json.RawMessage `json:"spec"`
}

type promptSpec struct {
	PromptFile string `json:"prompt_file"`
}

func loadSkillSpec() (*skillSpec, error) {
	f, err := os.Open("skill.json")
	if err != nil {
		return nil, fmt.Errorf("open skill.json: %w (are you in a skill project directory?)", err)
	}
	defer f.Close()

	var s skillSpec
	if err := json.NewDecoder(f).Decode(&s); err != nil {
		return nil, fmt.Errorf("parse skill.json: %w", err)
	}
	return &s, nil
}

// runPromptDev starts a simple MCP server that exposes the prompt as a tool.
func runPromptDev(spec *skillSpec, port int) error {
	var ps promptSpec
	if err := json.Unmarshal(spec.Spec, &ps); err != nil {
		return fmt.Errorf("parse prompt spec: %w", err)
	}
	if ps.PromptFile == "" {
		ps.PromptFile = "prompt.md"
	}

	promptContent, err := os.ReadFile(ps.PromptFile)
	if err != nil {
		return fmt.Errorf("read prompt file: %w", err)
	}

	fmt.Printf("Loaded prompt from %s (%d bytes)\n", ps.PromptFile, len(promptContent))
	fmt.Printf("MCP dev server listening on :%d (stdio mode)\n", port)
	fmt.Println("Press Ctrl+C to stop")
	fmt.Println()

	// Run as stdio MCP server — read JSON-RPC from stdin, write to stdout.
	return serveMCPStdio(spec.Name, string(promptContent))
}

func runMCPDev(spec *skillSpec, _ int) error {
	fmt.Println("MCP skill dev mode — forwarding stdio to your MCP server process")
	fmt.Println("TODO: launch the MCP server binary from spec and proxy stdio")
	return nil
}

func runCLIDev(spec *skillSpec, _ int) error {
	fmt.Println("CLI skill dev mode — wrapping CLI binary via mcp-cli-adapter")
	fmt.Println("TODO: launch mcp-cli-adapter with config from spec")
	return nil
}

// serveMCPStdio runs a minimal MCP JSON-RPC server over stdio that exposes
// a single tool (the skill's prompt).
func serveMCPStdio(name, prompt string) error {
	dec := json.NewDecoder(os.Stdin)
	for {
		var req map[string]any
		if err := dec.Decode(&req); err != nil {
			if err == io.EOF {
				return nil
			}
			return fmt.Errorf("read request: %w", err)
		}

		method, _ := req["method"].(string)
		id := req["id"]

		var result any
		switch method {
		case "initialize":
			result = map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities":   map[string]any{"tools": map[string]any{"listChanged": false}},
				"serverInfo":     map[string]any{"name": name, "version": "dev"},
			}
		case "tools/list":
			toolName := strings.ReplaceAll(name, "-", "_")
			result = map[string]any{
				"tools": []map[string]any{
					{
						"name":        toolName,
						"description": fmt.Sprintf("Invoke the %s skill", name),
						"inputSchema": map[string]any{
							"type":       "object",
							"properties": map[string]any{"input": map[string]any{"type": "string", "description": "User input"}},
						},
					},
				},
			}
		case "tools/call":
			result = map[string]any{
				"content": []map[string]any{
					{"type": "text", "text": prompt},
				},
			}
		case "notifications/initialized":
			continue // no response needed
		default:
			writeJSONRPC(id, nil, map[string]any{"code": -32601, "message": "method not found"})
			continue
		}

		writeJSONRPC(id, result, nil)
	}
}

func writeJSONRPC(id any, result any, rpcErr map[string]any) {
	resp := map[string]any{"jsonrpc": "2.0", "id": id}
	if rpcErr != nil {
		resp["error"] = rpcErr
	} else {
		resp["result"] = result
	}
	data, _ := json.Marshal(resp)
	fmt.Fprintf(os.Stdout, "%s\n", data)
}
