package pipeline

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
)

type toolCommand []string

func (tool toolCommand) command(args ...string) *exec.Cmd {
	return exec.Command(tool[0], append(slices.Clone(tool[1:]), args...)...)
}

func projectTool(name, root, temp, interpreter string) (toolCommand, error) {
	if directory := os.Getenv("IMPORT_LAYERS_TOOLS"); directory != "" {
		command, err := exec.LookPath(filepath.Join(directory, name))
		return toolCommand{command}, err
	}
	if command, err := exec.LookPath(name); err == nil {
		return toolCommand{command}, nil
	}
	if root == "" {
		return nil, fmt.Errorf("%s not found on PATH", name)
	}
	scripts := map[string][2]string{
		"ast-js":  {"node", "ast-js.js"},
		"ast-php": {"php", "ast-php.php"},
		"ast-py":  {"python3", "ast-py.py"},
	}
	if script, ok := scripts[name]; ok {
		if interpreter == "" {
			interpreter = script[0]
		}
		return toolCommand{interpreter, filepath.Join(root, name, script[1])}, nil
	}
	binary := filepath.Join(temp, name)
	packagePath := "."
	if name == "degra-checker" {
		packagePath = "./cmd"
	}
	_, err := commandOutput(exec.Command("go", "-C", filepath.Join(root, name), "build", "-o", binary, packagePath))
	return toolCommand{binary}, err
}

func commandOutput(cmd *exec.Cmd) ([]byte, error) {
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if err != nil {
		return stdout.Bytes(), fmt.Errorf("%s: %s%w", filepath.Base(cmd.Path), stderr.String(), err)
	}
	return stdout.Bytes(), nil
}
