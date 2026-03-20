package container

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/AlecAivazis/survey/v2"
)

var cacheContainer string

func GetOrSelectContainer() (string, error) {
	if cacheContainer != "" {
		return cacheContainer, nil
	}
	container, err := selectContainer()
	if err != nil {
		return "", err
	}
	cacheContainer = container
	return cacheContainer, nil
}

func selectContainer() (string, error) {
	cmd := exec.Command("docker", "ps", "--format", "{{.Names}} ({{.Image}})")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("erro ao listar containers: %v", err)
	}

	linhas := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(linhas) == 0 || (len(linhas) == 1 && linhas[0] == "") {
		return "", fmt.Errorf("nenhum container em execução")
	}

	var escolha string
	prompt := &survey.Select{
		Message: "Escola o container do banco de dados: ",
		Options: linhas,
	}
	err = survey.AskOne(prompt, &escolha)
	if err != nil {
		return "", err
	}

	return strings.Split(escolha, " ")[0], nil
}

func ResetContainerCache() {
	cacheContainer = ""
}
