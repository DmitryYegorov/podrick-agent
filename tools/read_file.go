package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/Ingenimax/agent-sdk-go/pkg/interfaces"
)

type ReadFileTool struct{}

func NewReadFileTool() *ReadFileTool {
	return &ReadFileTool{}
}

func (t *ReadFileTool) Name() string {
	return "read_file"
}

func (t *ReadFileTool) Description() string {
	return "Прочитать содержимое файла по его имени. Используй, когда господин просит прочитать файл."
}

func (t *ReadFileTool) Parameters() map[string]interfaces.ParameterSpec {
	return map[string]interfaces.ParameterSpec{
		"filename": {
			Type:        "string",
			Description: "Имя файла для чтения. Например, secrets.txt, index.html и так далее",
			Required:    true,
		},
	}
}

func (t *ReadFileTool) Execute(ctx context.Context, args string) (string, error) {
	var params struct {
		Filename string `json:"filename"`
	}

	if err := json.Unmarshal([]byte(args), &params); err != nil {
		return "", err
	}

	content, err := os.ReadFile(params.Filename)
	if err != nil {
		return fmt.Sprintf("Файл '%s' не найдем: %v", params.Filename, err), nil
	}
	return string(content), nil
}

func (t *ReadFileTool) Run(ctx context.Context, input string) (string, error) {
	args := fmt.Sprintf(`{"filename": %q}`, input)
	return t.Execute(ctx, args)
}
