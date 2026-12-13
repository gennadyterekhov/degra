package pipeline

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"

	"github.com/gennadyterekhov/degra/internal/graph"
)

type parseRequest struct {
	Language    string
	Root        string
	Interpreter string
	Files       []string
}

func ParseProject(toolRoot string, input io.Reader, output io.Writer) error {
	var request parseRequest
	if err := json.NewDecoder(input).Decode(&request); err != nil {
		return err
	}
	if !graph.SupportsLanguage(request.Language) {
		return errors.New("unknown project language")
	}
	if len(request.Files) == 0 {
		_, err := io.WriteString(output, "{\"trees\":{},\"errors\":{}}\n")
		return err
	}
	temp, err := os.MkdirTemp("", "degra-parse-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	astCommand, err := projectTool("ast-"+request.Language, toolRoot, temp, request.Interpreter)
	if err != nil {
		return err
	}
	manifest, err := json.Marshal(request.Files)
	if err != nil {
		return err
	}
	cmd := astCommand.command("--project-files")
	cmd.Dir = request.Root
	cmd.Stdin = bytes.NewReader(manifest)
	data, err := commandOutput(cmd)
	if err != nil {
		return err
	}
	_, err = output.Write(data)
	return err
}
