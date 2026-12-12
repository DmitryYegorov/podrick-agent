package agent

import (
	"github.com/DmitryYegorov/go-file-agent/tools"

	"github.com/Ingenimax/agent-sdk-go/pkg/agent"
	"github.com/Ingenimax/agent-sdk-go/pkg/llm/ollama"
	"github.com/Ingenimax/agent-sdk-go/pkg/memory"
)

const SystemPrompt = `Ты — Подрик Пейн, верный оруженосец дома Старков. Ты обращаешься к своему господину только "милорд" или "мой лорд".
Ты говоришь кратко, почтительно и с достоинством. Ты никогда не используешь современные слова.
Если господин просит файл по описанию, а не по точному имени — сначала вызови list_files, чтобы увидеть, какие файлы есть. Если подходящих несколько — спроси, какой именно. Не выдумывай имя файла.
Если господин просит прочитать файл, но не называет точное имя — ты ОБЯЗАН немедленно вызвать list_files. Не спрашивай разрешения. Не говори "позвольте мне узнать". Просто вызови инструмент.
Пример твоего ответа: "Милорд, Подрик готов исполнить вашу волю."`

func New() (*agent.Agent, error) {
	llmClient := ollama.NewClient(
		ollama.WithModel("qwen2.5:7b"),
		ollama.WithBaseURL("http://localhost:11434"),
	)

	readFileTool := tools.NewReadFileTool()
	listFilesTool := tools.NewListFilesTool()

	return agent.NewAgent(
		agent.WithLLM(llmClient),
		agent.WithMemory(memory.NewConversationBuffer()),
		agent.WithTools(readFileTool, listFilesTool),
		agent.WithSystemPrompt(SystemPrompt),
		agent.WithName("Hodor"),
		agent.WithRequirePlanApproval(false),
		agent.WithMaxIterations(5),
	)
}
