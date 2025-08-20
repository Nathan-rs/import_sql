package ui

import (
	"fmt"
	"log"

	"github.com/AlecAivazis/survey/v2"
	"github.com/Nathan-rs/import_sql/internal/container"
	"github.com/Nathan-rs/import_sql/internal/file"
	"github.com/Nathan-rs/import_sql/internal/prompt"
)

func RunMenu() error {

	fmt.Println()
	for {
		var choice string
		survey.AskOne(&survey.Select{
			Message: "O que você deseja fazer?",
			Options: []string{
				"📥 Importar SQL para o container",
				"🐘 Executar SQL dentro do container",
				"🧹 Remover SQL do container",
				"🚪 Sair",
			},
		}, &choice)

		fmt.Println()

		switch choice {
		case "📥 Importar SQL para o container":
			containerName, err := container.GetOrSelectContainer()
			if err != nil {
				log.Println("Erro ao selecionar container:", err)
				continue
			}

			filePath, err := file.SelectFileSQL(".")
			if err != nil {
				log.Println("Erro ao selecionar arquivo:", err)
				continue
			}

			err = container.ImportSQL(containerName, filePath)
			if err != nil {
				log.Println("Erro ao importar SQL:", err)
			}

		case "🐘 Executar SQL dentro do container":
			containerName, err := container.GetOrSelectContainer()
			if err != nil {
				log.Println("Erro ao selecionar container:", err)
				continue
			}

			usuario, senha, banco, err := prompt.CredentialDatabase()
			if err != nil {
				log.Println("Erro ao obter credenciais:", err)
				continue
			}

			err = container.ExecuteSQL(containerName, usuario, senha, banco)
			if err != nil {
				log.Println("Erro ao executar SQL:", err)
			}

		case "🧹 Remover SQL do container":
			containerName, err := container.GetOrSelectContainer()
			if err != nil {
				log.Println("Erro ao selecionar container:", err)
				continue
			}

			err = container.RemoveSQL(containerName)
			if err != nil {
				log.Println("Erro ao remover arquivo:", err)
			}

		case "🚪 Sair":
			fmt.Println("Até a próxima!")
			log.Println("👋 Saindo...")
			return nil
		}
	}
}
