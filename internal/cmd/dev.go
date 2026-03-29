package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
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

// mcpRuntimeSpec mirrors the MCP skill runtime config from skill.json.
type mcpRuntimeSpec struct {
	Command   string   `json:"command"`
	Args      []string `json:"args"`
	Image     string   `json:"image"`
	Transport string   `json:"transport"`
}

// cliRuntimeSpec mirrors the CLI skill spec from skill.json.
type cliRuntimeSpec struct {
	Binary          string   `json:"binary"`
	AllowedCommands []string `json:"allowed_commands"`
}

// runMCPDev launches the MCP server binary from the skill spec and proxies
// stdio between the terminal and the server process. This lets developers
// test their MCP server interactively by typing JSON-RPC requests.
func runMCPDev(spec *skillSpec, _ int) error {
	var rs mcpRuntimeSpec
	if spec.Spec != nil {
		_ = json.Unmarshal(spec.Spec, &rs)
	}

	command := rs.Command
	if command == "" && rs.Image != "" {
		command = rs.Image
	}
	if command == "" {
		return fmt.Errorf("MCP skill spec must include a 'command' or 'image' field")
	}

	fmt.Printf("Launching MCP server: %s %s\n", command, strings.Join(rs.Args, " "))
	fmt.Println("Proxying stdio — type JSON-RPC requests or press Ctrl+C to stop")
	fmt.Println()

	return runSubprocess(command, rs.Args...)
}

// runCLIDev launches the mcp-cli-adapter wrapping the specified CLI binary.
// The adapter translates allowed CLI commands into MCP tools.
func runCLIDev(spec *skillSpec, _ int) error {
	var cs cliRuntimeSpec
	if spec.Spec != nil {
		_ = json.Unmarshal(spec.Spec, &cs)
	}

	if cs.Binary == "" {
		return fmt.Errorf("CLI skill spec must include a 'binary' field")
	}
	if len(cs.AllowedCommands) == 0 {
		return fmt.Errorf("CLI skill spec must include at least one 'allowed_commands' entry")
	}

	cmds := strings.Join(cs.AllowedCommands, ",")
	fmt.Printf("Launching mcp-cli-adapter for %q with commands: %s\n", cs.Binary, cmds)
	fmt.Println("Proxying stdio — type JSON-RPC requests or press Ctrl+C to stop")
	fmt.Println()

	return runSubprocess("mcp-cli-adapter",
		"--binary="+cs.Binary,
		"--commands="+cmds,
	)
}

// runSubprocess executes a command, wiring its stdin/stdout/stderr to the
// terminal, and waits for it to exit. Handles Ctrl+C gracefully.
func runSubprocess(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Forward signals to the child process.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", name, err)
	}

	// Forward signals in background.
	go func() {
		for sig := range sigCh {
			if cmd.Process != nil {
				_ = cmd.Process.Signal(sig)
			}
		}
	}()

	err := cmd.Wait()
	signal.Stop(sigCh)
	close(sigCh)

	if err != nil {
		// Exit code 130 = killed by SIGINT (normal Ctrl+C).
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 130 {
			return nil
		}
		return fmt.Errorf("%s exited with error: %w", name, err)
	}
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
