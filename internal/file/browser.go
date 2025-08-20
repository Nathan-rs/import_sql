package file

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/AlecAivazis/survey/v2"
)

func SelectFileSQL(dir string) (string, error) {

	fmt.Println()
	atual, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}

	for {

		entries, err := os.ReadDir(atual)
		if err != nil {
			return "", err
		}

		var opcoes []string
		if filepath.Dir(atual) != atual {
			opcoes = append(opcoes, ".. (voltar)")
		}

		for _, e := range entries {
			nome := e.Name()
			if strings.HasPrefix(nome, ".") {
				continue
			}
			if e.IsDir() {
				opcoes = append(opcoes, nome+"/")
			} else if filepath.Ext(nome) == ".sql" {
				opcoes = append(opcoes, nome)
			}
		}

		if len(opcoes) == 0 {
			fmt.Println("📂 Diretório vazio. Use '.. (voltar)' para subir.")
			opcoes = append(opcoes, ".. (voltar)")
		}

		var escolha string
		err = survey.AskOne(&survey.Select{
			Message: fmt.Sprintf("📁 Navegando: %s", atual),
			Options: opcoes,
		}, &escolha)

		if err != nil {
			return "", err
		}

		if escolha == ".. (voltar)" {
			atual = filepath.Dir(atual)
			continue
		}

		escolhido := filepath.Join(atual, strings.TrimSuffix(escolha, "/"))
		info, err := os.Stat(escolhido)

		if err != nil {
			return "", err
		}

		if info.IsDir() {
			atual = escolhido
		} else {
			return escolhido, nil
		}
	}
}
