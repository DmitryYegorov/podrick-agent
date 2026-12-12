package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/Ingenimax/agent-sdk-go/pkg/interfaces"
)

type ListFilesTool struct{}

func NewListFilesTool() *ListFilesTool {
	return &ListFilesTool{}
}

func (t *ListFilesTool) Name() string {
	return "list_files"
}

func (t *ListFilesTool) Description() string {
	return "Показать список файлов в текущей папке. Используй, когда господин просит найти файл по описанию или показать, что есть в папке."
}

func (t *ListFilesTool) Parameters() map[string]interfaces.ParameterSpec {
	return map[string]interfaces.ParameterSpec{
		"path": {
			Type:        "string",
			Description: "Путь к папке (по-умолчанию '.')",
			Required:    false,
		},
	}
}

func (t *ListFilesTool) Execute(ctx context.Context, args string) (string, error) {
	var params struct {
		Path string `json:"path"`
	}

	if args != "" {
		if err := json.Unmarshal([]byte(args), &params); err != nil {
			return "", err
		}
	}

	if params.Path == "" {
		params.Path = "."
	}

	entries, err := os.ReadDir(params.Path)
	if err != nil {
		return fmt.Sprintf("Не удалось прочитать папку %s: %v", params.Path, err), nil
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() {
			files = append(files, e.Name())
		}
	}

	if len(files) == 0 {
		return "В папке нет файлов", nil
	}

	return "Файлы в папке: " + strings.Join(files, ","), nil
}

func (t *ListFilesTool) Run(ctx context.Context, input string) (string, error) {
	args := fmt.Sprintf(`{"params":"%s"}`, input)
	return t.Execute(ctx, args)
}
