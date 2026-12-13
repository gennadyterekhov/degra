package pipeline

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/gennadyterekhov/degra/internal/graph"
)

type projectViolation struct {
	graph.Edge
	Line      int    `json:"line,omitempty"`
	FromLayer string `json:"fromLayer"`
	ToLayer   string `json:"toLayer"`
}

type projectRequest struct {
	Language   string
	Layers     []string
	Trees      graph.Document
	References []graph.Reference
}

func RunProject(toolRoot string, input io.Reader, output io.Writer) error {
	var request projectRequest
	if err := json.NewDecoder(input).Decode(&request); err != nil {
		return err
	}
	if !graph.SupportsLanguage(request.Language) {
		return errors.New("unknown project language")
	}
	temp, err := os.MkdirTemp("", "degra-project-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)

	edges, references, err := graph.ResolveProjectReferences(request.Language, request.Trees, request.References)
	if err != nil {
		return err
	}
	graphJSON, err := json.Marshal(edges)
	if err != nil {
		return err
	}

	configPath := filepath.Join(temp, "layers.json")
	if err := writeProjectJSON(configPath, map[string][]string{"layers": request.Layers}); err != nil {
		return err
	}
	referencesPath := filepath.Join(temp, "references.json")
	if err := writeProjectJSON(referencesPath, references); err != nil {
		return err
	}
	checker, err := projectTool("degra-checker", toolRoot, temp, "")
	if err != nil {
		return err
	}
	cmd := checker.command("--config", configPath, "--references", referencesPath)
	cmd.Stdin = bytes.NewReader(graphJSON)
	data, err := commandOutput(cmd)
	var status *exec.ExitError
	if err != nil && (!errors.As(err, &status) || status.ExitCode() != 1) {
		return err
	}
	var issues []checkerIssue
	if err := json.Unmarshal(data, &issues); err != nil {
		return fmt.Errorf("degra-checker: %w", err)
	}
	result, err := projectResult(edges, references, issues)
	if err != nil {
		return err
	}
	return json.NewEncoder(output).Encode(result)
}

type checkerIssue struct {
	Index     int
	FromLayer string
	ToLayer   string
}

type projectResponse struct {
	Edges            []graph.Edge       `json:"edges"`
	Violations       []string           `json:"violations"`
	ViolationDetails []projectViolation `json:"violationDetails"`
}

func projectResult(edges []graph.Edge, references []graph.Reference, issues []checkerIssue) (projectResponse, error) {
	result := projectResponse{
		Edges:            edges,
		Violations:       make([]string, 0, len(issues)),
		ViolationDetails: make([]projectViolation, 0, len(issues)),
	}
	for _, issue := range issues {
		if issue.Index < 0 || issue.Index >= len(references) {
			return projectResponse{}, errors.New("degra-checker returned an invalid reference index")
		}
		ref := references[issue.Index]
		result.ViolationDetails = append(result.ViolationDetails, projectViolation{
			Edge: ref.Edge, Line: ref.Line, FromLayer: issue.FromLayer, ToLayer: issue.ToLayer,
		})
		location := ref.From
		if ref.Line > 0 {
			location += ":" + strconv.Itoa(ref.Line)
		}
		result.Violations = append(result.Violations, fmt.Sprintf("%s -> %s: cannot import package from lower layer (%s -> %s)",
			location, ref.Specifier, issue.FromLayer, issue.ToLayer))
	}
	return result, nil
}

func writeProjectJSON(path string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}
