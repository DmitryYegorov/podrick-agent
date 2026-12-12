package main

import (
	"log"

	"github.com/DmitryYegorov/podrick-agent/agent"
	"github.com/DmitryYegorov/podrick-agent/chat"
)

func main() {
	a, err := agent.New()
	if err != nil {
		log.Fatalf("Не удалось создать агента: %v", err)
	}

	chat.Run(a)
}
