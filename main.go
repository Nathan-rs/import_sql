package main

import (
	"fmt"
	"log"

	"github.com/AlecAivazis/survey/v2"
)

func main() {
	for {
		choice := ""
		prompt := &survey.Select{
			Message: "O que você deseja fazer?",
			Options: []string{
				"📥 Importar SQL para o container",
				"🐘 Executar SQL dentro do container",
				"🧹 Remover SQL do container",
				"🚪 Sair",
			},
		}

		err := survey.AskOne(prompt, &choice)
		if err != nil {
			log.Fatal(err)
		}

		switch choice {
		case "🚪 Sair":
			fmt.Println("Até a próxima!")
			log.Println("👋 Saindo...")
			return
		}
	}
}
