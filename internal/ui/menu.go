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
	menuExecuteSQL = "execute_sql"
	menuChangeCont = "change_container"
	menuExit       = "exit"
)

var menuOptions = map[string]string{
	"🐘 Executar arquivo SQL": menuExecuteSQL,
	"🔄 Trocar container":     menuChangeCont,
	"🚪 Sair":                 menuExit,
}

func RunMenu() error {
	fmt.Println()

	for {
		var choiceLabel string

		var options []string
		for label := range menuOptions {
			options = append(options, label)
		}

		survey.AskOne(&survey.Select{
			Message: "O que você deseja fazer?",
			Options: options,
		}, &choiceLabel)

		fmt.Println()

		switch menuOptions[choiceLabel] {

		case menuExecuteSQL:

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

			user, pass, db, err := prompt.CredentialDatabase()
			if err != nil {
				log.Println("Erro ao obter credenciais:", err)
				continue
			}

			err = container.ExecuteSQLStream(containerName, user, pass, db, filePath)
			if err != nil {
				log.Println("Erro na execução:", err)
			}

		case menuChangeCont:
			container.ResetContainerCache()
			fmt.Println("🔄 Container resetado.")

		case menuExit:
			fmt.Println("Até a próxima!")
			return nil

		default:
			log.Println("Opção inválida.")
		}
	}
}
