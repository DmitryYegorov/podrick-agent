package chat

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/Ingenimax/agent-sdk-go/pkg/agent"
	"github.com/Ingenimax/agent-sdk-go/pkg/memory"
	"github.com/Ingenimax/agent-sdk-go/pkg/multitenancy"
)

func Run(a *agent.Agent) {
	fmt.Println("🏰 Подрик, верный оруженосец, ждёт ваших приказов.")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Вы: ")
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}
		if strings.ToLower(input) == "выход" {
			fmt.Println("Ходор: Милорд, Ходор будет ждать вашего возвращения.")
			break
		}

		ctx := context.Background()
		ctx = multitenancy.WithOrgID(ctx, "default-org")
		ctx = memory.WithConversationID(ctx, "hodor-session-1")

		response, err := a.Run(ctx, input)
		if err != nil {
			fmt.Printf("Ходор: Милорд, Ходор столкнулся с препятствием: %v\n", err)
			continue
		}

		fmt.Println("Ходор:", strings.TrimSpace(response))
		fmt.Println()

	}
}
