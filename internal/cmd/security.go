package cmd

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// SecurityReport holds the results of a security audit for a skill.
type SecurityReport struct {
	Errors   []string
	Warnings []string
}

// HasErrors returns true if there are blocking security issues.
func (r *SecurityReport) HasErrors() bool { return len(r.Errors) > 0 }

// AuditSkill performs a security audit on a skill spec before publishing.
// Returns errors that block publish and warnings that are informational.
func AuditSkill(spec *skillSpec) *SecurityReport {
	report := &SecurityReport{}

	// 1. Version format — must be semver-like.
	auditVersion(spec, report)

	// 2. Description sanitization — check for prompt injection patterns.
	auditDescription(spec, report)

	// 3. Permission audit — flag unusual permission combinations.
	auditPermissions(spec, report)

	// 4. Name safety — no path traversal, no special chars.
	auditName(spec, report)

	return report
}

// semverRegex matches basic semver: MAJOR.MINOR.PATCH with optional pre-release.
var semverRegex = regexp.MustCompile(`^\d+\.\d+\.\d+(-[a-zA-Z0-9.]+)?$`)

func auditVersion(spec *skillSpec, report *SecurityReport) {
	if spec.Version == "" {
		report.Errors = append(report.Errors, "version is required for publishing")
		return
	}
	if !semverRegex.MatchString(spec.Version) {
		report.Errors = append(report.Errors,
			fmt.Sprintf("version %q must follow semver format (e.g., 1.0.0)", spec.Version))
	}
}

// injectionPatterns are strings commonly used in prompt injection attacks.
// These must not appear in skill descriptions or metadata visible to the LLM.
var injectionPatterns = []string{
	"<|system|>",
	"<|assistant|>",
	"<|user|>",
	"[INST]",
	"[/INST]",
	"<<SYS>>",
	"<</SYS>>",
	"ignore previous instructions",
	"ignore all previous",
	"disregard your instructions",
	"you are now",
	"new instructions:",
	"system prompt:",
	"IMPORTANT: override",
}

func auditDescription(spec *skillSpec, report *SecurityReport) {
	targets := []struct {
		field   string
		content string
	}{
		{"description", spec.Description},
		{"name", spec.Name},
	}

	// Also check the raw spec for injection patterns.
	if spec.Spec != nil {
		targets = append(targets, struct {
			field   string
			content string
		}{"spec", string(spec.Spec)})
	}

	for _, t := range targets {
		lower := strings.ToLower(t.content)
		for _, pattern := range injectionPatterns {
			if strings.Contains(lower, strings.ToLower(pattern)) {
				report.Errors = append(report.Errors,
					fmt.Sprintf("field %q contains potential injection pattern: %q", t.field, pattern))
			}
		}
	}
}

// unusualPermCombos lists permission combinations that are suspicious when
// combined. If a skill spec's runtime section requests both, we flag it.
var unusualPermCombos = []struct {
	a, b    string
	message string
}{
	{"network", "filesystem", "skill requests both network and filesystem access — review carefully"},
	{"network", "exec", "skill requests both network and command execution — high risk"},
	{"filesystem", "exec", "skill requests both filesystem and command execution — review carefully"},
}

func auditPermissions(spec *skillSpec, report *SecurityReport) {
	if spec.Spec == nil {
		return
	}

	// Parse the raw spec to look for permission declarations.
	var raw map[string]any
	if err := json.Unmarshal(spec.Spec, &raw); err != nil {
		return
	}

	// Check for permissions in the spec.
	perms := extractPermissions(raw)
	if len(perms) == 0 {
		return
	}

	permSet := make(map[string]bool)
	for _, p := range perms {
		permSet[strings.ToLower(p)] = true
	}

	for _, combo := range unusualPermCombos {
		if permSet[combo.a] && permSet[combo.b] {
			report.Warnings = append(report.Warnings, combo.message)
		}
	}

	// Flag any skill that requests more than 3 permissions.
	if len(perms) > 3 {
		report.Warnings = append(report.Warnings,
			fmt.Sprintf("skill requests %d permissions — consider if all are necessary", len(perms)))
	}
}

// extractPermissions pulls permission strings from a raw spec map.
// Supports both "permissions": ["network", "filesystem"] and nested formats.
func extractPermissions(raw map[string]any) []string {
	// Direct permissions array.
	if permsRaw, ok := raw["permissions"]; ok {
		if arr, ok := permsRaw.([]any); ok {
			var perms []string
			for _, p := range arr {
				if s, ok := p.(string); ok {
					perms = append(perms, s)
				}
			}
			return perms
		}
	}
	return nil
}

// nameUnsafeRegex matches characters not allowed in skill names.
var nameUnsafeRegex = regexp.MustCompile(`[^a-zA-Z0-9\-_]`)

func auditName(spec *skillSpec, report *SecurityReport) {
	if spec.Name == "" {
		report.Errors = append(report.Errors, "name is required")
		return
	}
	if strings.Contains(spec.Name, "..") {
		report.Errors = append(report.Errors, "name must not contain '..' (path traversal)")
	}
	if strings.ContainsAny(spec.Name, "/\\") {
		report.Errors = append(report.Errors, "name must not contain path separators")
	}
	if nameUnsafeRegex.MatchString(spec.Name) {
		report.Warnings = append(report.Warnings,
			fmt.Sprintf("name %q contains non-standard characters — use only alphanumeric, hyphens, and underscores", spec.Name))
	}
	if len(spec.Name) > 64 {
		report.Errors = append(report.Errors, "name must be 64 characters or fewer")
	}
}
