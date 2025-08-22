package ui

import (
	"fmt"
	"log"

	"github.com/AlecAivazis/survey/v2"
	"github.com/Nathan-rs/import_sql/internal/container"
	"github.com/Nathan-rs/import_sql/internal/file"
	"github.com/Nathan-rs/import_sql/internal/prompt"
)

const (
	menuImportSQL  = "import_sql"
	menuExecuteSQL = "execute_sql"
	menuRemoveSQL  = "remove_sql"
	menuExit       = "exit"
)

var menuOptions = map[string]string{
	"📥 Importar SQL para o container":    menuImportSQL,
	"🐘 Executar SQL dentro do container": menuExecuteSQL,
	"🧹 Remover SQL do container":         menuRemoveSQL,
	"🚪 Sair":                             menuExit,
}

func RunMenu() error {
	fmt.Println()
	for {
		var choiceLabel string

		// Extrai as labels do mapa
		var options []string
		for label := range menuOptions {
			options = append(options, label)
		}

		survey.AskOne(&survey.Select{
			Message: "O que você deseja fazer?",
			Options: options,
		}, &choiceLabel)

		fmt.Println()

		choice := menuOptions[choiceLabel]

		switch choice {
		case menuImportSQL:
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

		case menuExecuteSQL:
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

		case menuRemoveSQL:
			containerName, err := container.GetOrSelectContainer()
			if err != nil {
				log.Println("Erro ao selecionar container:", err)
				continue
			}

			err = container.RemoveSQL(containerName)
			if err != nil {
				log.Println("Erro ao remover arquivo:", err)
			}

		case menuExit:
			fmt.Println("Até a próxima!")
			log.Println("👋 Saindo...")
			return nil

		default:
			log.Println("Opção inválida.")
		}
	}
}
