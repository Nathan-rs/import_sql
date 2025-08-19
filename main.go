package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/AlecAivazis/survey/v2"
)

var cacheContainer string

func getOrSelectContainer() (string, error) {
	if cacheContainer != "" {
		return cacheContainer, nil
	}

	container, err := selecionarContainer()
	if err != nil {
		return "", err
	}

	cacheContainer = container
	return cacheContainer, nil
}

func importSQL(containerName string) error {
	path, err := selecionarArquivoSQL(".") // ou "$HOME" ou qualquer diretório inicial
	if err != nil {
		log.Println("Erro ao selecionar arquivo:", err)
		return err
	}

	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("arquivo não encontrado: %s", path)
	}

	cmd := exec.Command("docker", "cp", path, fmt.Sprintf("%s:/tmp/", containerName))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Println("📥 Copiando o arquivo para o container...")

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Erro ao copiar arquivo para o container: %v", err)
	}

	fmt.Println("✅ Arquivo copiado com sucesso!")

	return nil
}

func selecionarArquivoSQL(diretorioInicial string) (string, error) {
	pastaAtual, err := filepath.Abs(diretorioInicial)
	if err != nil {
		return "", err
	}

	for {
		entradas, err := os.ReadDir(pastaAtual)
		if err != nil {
			return "", err
		}

		var opcoes []string

		// Adiciona opção de voltar para o diretório pai
		if filepath.Dir(pastaAtual) != pastaAtual {
			opcoes = append(opcoes, ".. (voltar)")
		}

		// Adiciona pastas e arquivos .sql
		for _, entrada := range entradas {
			nome := entrada.Name()
			// caminhoCompleto := filepath.Join(pastaAtual, nome)

			//Ignora arquivos e pastas ocultas
			if strings.HasPrefix(nome, ".") {
				continue
			}

			if entrada.IsDir() {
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
		prompt := &survey.Select{
			Message: fmt.Sprintf("📁 Navegando: %s", pastaAtual),
			Options: opcoes,
		}

		err = survey.AskOne(prompt, &escolha)
		if err != nil {
			return "", err
		}

		// Lógica de navegação
		if escolha == ".. (voltar)" {
			pastaAtual = filepath.Dir(pastaAtual)
			continue
		}

		caminhoEscolhido := filepath.Join(pastaAtual, strings.TrimSuffix(escolha, "/"))

		info, err := os.Stat(caminhoEscolhido)
		if err != nil {
			return "", err
		}

		if info.IsDir() {
			pastaAtual = caminhoEscolhido
		} else {
			return caminhoEscolhido, nil // arquivo .sql selecionado
		}
	}
}

func removerSQL(container string) error {
	if container == "" {
		return fmt.Errorf("nome do container está vazio")
	}

	var nomeArquivo string
	err := survey.AskOne(&survey.Input{
		Message: "Digite o nome do arquivo SQL a remover do container (/tmp):",
		Help:    "Exemplo: meu_arquivo.sql",
	}, &nomeArquivo)
	if err != nil {
		return err
	}

	if nomeArquivo == "" {
		return fmt.Errorf("nenhum nome de arquivo informado")
	}

	// Comando Docker para remover o arquivo dentro do container
	cmd := exec.Command("docker", "exec", container, "rm", "-f", fmt.Sprintf("/tmp/%s", nomeArquivo))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("🧹 Removendo /tmp/%s do container %s...\n", nomeArquivo, container)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("erro ao remover o arquivo: %v", err)
	}

	fmt.Println("✅ Arquivo removido com sucesso.")
	return nil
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
			container, err := getOrSelectContainer()
			if err != nil {
				log.Println("Erro ao selecionar container:", err)
				continue
			}

			err = importSQL(container)
			if err != nil {
				log.Println("Erro ao importar SQL:", err)
				continue
			}

		case "🧹 Remover SQL do container":
			removerSQL(cacheContainer)

		case "🚪 Sair":
			fmt.Println("Até a próxima!")
			log.Println("👋 Saindo...")
			return
		}
	}
}
