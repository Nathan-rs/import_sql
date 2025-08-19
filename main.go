package main

import (
	"fmt"
	"log"
	"os/exec"
	"strings"

	"github.com/AlecAivazis/survey/v2"
)

func importSQL() {
	var path string
	survey.AskOne(&survey.Input{Message: "Digite o caminho do arquivo SQL: "}, &path)

	// cmd := exec.Command("docker", "cp", path)
}

func selecionarContainer() (string, error) {
	cmd := exec.Command("docker", "ps", "--format", "{{.Names}} ({{.Image}})")
	output, err := cmd.Output()

	if err != nil {
		return "", fmt.Errorf("erro ao listar containers: %v", err)
	}

	linhas := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(linhas) == 0 || (len(linhas) == 1 && linhas[0] == "") {
		return "", fmt.Errorf("Nenhum container em execução")
	}

	// Menu de seleção
	var escolha string
	prompt := &survey.Select{
		Message: "Escolha o container do banco de dados:",
		Options: linhas,
	}

	err = survey.AskOne(prompt, &escolha)

	if err != nil {
		return "", err
	}

	nome := strings.Split(escolha, " ")[0]

	return nome, nil
}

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
		case "📥 Importar SQL para o container":
			container, err := selecionarContainer()
			if err != nil {
				log.Println("Erro ao selecionar container:", err)
				continue
			}
			fmt.Println("Container selecionado:", container)
		case "🚪 Sair":
			fmt.Println("Até a próxima!")
			log.Println("👋 Saindo...")
			return
		}
	}
}
