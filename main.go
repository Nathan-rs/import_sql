package main

import (
	"fmt"
	"io"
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
	// cmd.Stdout = os.Stdout
	cmd.Stdout = io.Discard // suprimir a mensagem que o container mostra, ex: Successfully copied 124MB to db:/tmp/
	cmd.Stderr = os.Stderr

	fmt.Println()
	fmt.Println("📥 Copiando o arquivo para o container...")

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Erro ao copiar arquivo para o container: %v", err)
	}

	fmt.Println()
	fmt.Println("✅ Arquivo copiado com sucesso!")
	fmt.Println()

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

func removerSQL(containerName string) error {
	arquivos, err := listarSQLContainer(containerName)
	if err != nil {
		return err
	}

	var escolhido string
	err = survey.AskOne(&survey.Select{
		Message: "Selecione o arquivo .sql a remover do container:",
		Options: arquivos,
	}, &escolhido)
	if err != nil {
		return err
	}
	fmt.Println()

	caminho := fmt.Sprintf("/tmp/%s", escolhido)
	cmd := exec.Command("docker", "exec", containerName, "rm", "-f", caminho)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("🧹 Removendo %s do container %s...\n", caminho, containerName)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("erro ao remover arquivo: %v", err)
	}

	fmt.Println("✅ Arquivo removido com sucesso.")
	fmt.Println()
	return nil
}

func listarSQLContainer(containerName string) ([]string, error) {
	cmd := exec.Command("docker", "exec", containerName, "sh", "-c", "ls /tmp/*.sql 2>/dev/null")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("erro ao listar arquivos: %v", err)
	}

	linhas := strings.Split(strings.TrimSpace(string(output)), "\n")
	var arquivos []string
	for _, linha := range linhas {
		arquivo := filepath.Base(linha) // só o nome do arquivo, sem o path
		if strings.HasSuffix(arquivo, ".sql") {
			arquivos = append(arquivos, arquivo)
		}
	}

	if len(arquivos) == 0 {
		return nil, fmt.Errorf("nenhum arquivo .sql encontrado em /tmp/")
	}

	return arquivos, nil
}

func executarSQL(containerName, user, password, database string) error {
	// Lista os arquivos .sql no container
	arquivos, err := listarSQLContainer(containerName)
	if err != nil {
		return fmt.Errorf("erro ao listar arquivos: %v", err)
	}

	fmt.Println()

	var escolhido string
	err = survey.AskOne(&survey.Select{
		Message: "🗂️ Selecione o arquivo .sql para executar:",
		Options: arquivos,
	}, &escolhido)
	if err != nil {
		return err
	}

	fmt.Println()
	fmt.Printf("🐘 Executando /tmp/%s no container %s...\n\n", escolhido, containerName)

	// Monta o comando docker exec
	comando := fmt.Sprintf(`mysql -u%s -p%s %s -e "source /tmp/%s"`, user, password, database, escolhido)
	cmd := exec.Command("docker", "exec", "-i", containerName, "sh", "-c", comando)

	// Mostrar saída no terminal
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Executa
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("❌ Erro ao executar SQL: %v", err)
	}

	fmt.Println()
	fmt.Println("✅ Execução concluída.")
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

func obterCredenciaisBanco() (usuario, senha, banco string, err error) {
	// Pergunta o usuário
	err = survey.AskOne(&survey.Input{
		Message: "👤 Usuário do banco:",
		Default: "root",
	}, &usuario)
	if err != nil {
		return
	}

	// Pergunta a senha (modo secreto)
	err = survey.AskOne(&survey.Password{
		Message: "🔑 Senha do banco:",
	}, &senha)
	if err != nil {
		return
	}

	// Pergunta o banco de dados
	err = survey.AskOne(&survey.Input{
		Message: "🗄️ Nome do banco de dados:",
		Default: "meubanco",
	}, &banco)
	if err != nil {
		return
	}

	return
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

		fmt.Println()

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

		case "🐘 Executar SQL dentro do container":
			usuario, senha, banco, err := obterCredenciaisBanco()
			if err != nil {
				log.Println("Erro ao obter credenciais:", err)
				return
			}

			err = executarSQL(cacheContainer, usuario, senha, banco)
			if err != nil {
				log.Println("Erro ao executar SQL:", err)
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
