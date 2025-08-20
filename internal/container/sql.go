package container

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/AlecAivazis/survey/v2"
)

func ImportSQL(containerName, filePath string) error {

	if _, err := os.Stat(filePath); err != nil {
		return fmt.Errorf("arquivo não encontrado: %s", filePath)
	}

	cmd := exec.Command("docker", "cp", filePath, fmt.Sprintf("%s:/tmp/", containerName))
	cmd.Stdout = io.Discard
	cmd.Stderr = os.Stderr

	fmt.Println()
	fmt.Println("📥 Copiando o arquivo para o container...")

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("erro ao copiar arquivo para o container: %v", err)
	}
	fmt.Println()
	fmt.Println("✅ Arquivo copiado com sucesso!")
	fmt.Println()
	return nil
}

func RemoveSQL(containerName string) error {

	files, err := ListSQLFiles(containerName)
	if err != nil {
		return err
	}

	var selected string
	err = survey.AskOne(&survey.Select{
		Message: "Selecione o arquivo .sql a remover do container:",
		Options: files,
	}, &selected)

	if err != nil {
		return err
	}

	caminho := fmt.Sprintf("/tmp/%s", selected)
	cmd := exec.Command("docker", "exec", containerName, "rm", "-f", caminho)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Println()
	fmt.Printf("🧹 Removendo %s do container %s...\n", caminho, containerName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("erro ao remover arquivo: %v", err)
	}

	fmt.Println()
	fmt.Println("✅ Arquivo removido com sucesso.")
	fmt.Println()

	return nil
}

func ListSQLFiles(containerName string) ([]string, error) {

	cmd := exec.Command("docker", "exec", containerName, "sh", "-c", "ls /tmp/*.sql 2>/dev/null")
	output, err := cmd.Output()

	fmt.Println()

	if err != nil {
		return nil, fmt.Errorf("erro ao listar arquivos: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")

	var files []string
	for _, line := range lines {
		name := filepath.Base(line)
		if strings.HasSuffix(name, ".sql") {
			files = append(files, name)
		}
	}

	fmt.Println()

	if len(files) == 0 {
		return nil, fmt.Errorf("nenhum arquivo .sql encontrado em /tmp/")
	}

	return files, nil
}

func ExecuteSQL(containerName, user, password, database string) error {

	files, err := ListSQLFiles(containerName)
	if err != nil {
		return err
	}

	fmt.Println()
	var selected string
	err = survey.AskOne(&survey.Select{
		Message: "🗂️ Selecione o arquivo .sql para executar:",
		Options: files,
	}, &selected)

	if err != nil {
		return err
	}

	cmd := exec.Command("docker", "exec", "-i", containerName, "sh", "-c",
		fmt.Sprintf(`mysql -u%s -p%s %s -e "source /tmp/%s"`, user, password, database, selected),
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Println()
	fmt.Printf("🐘 Executando /tmp/%s no container %s...\n", selected, containerName)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("erro ao executar SQL: %v", err)
	}

	fmt.Println()
	fmt.Println("✅ Execução concluída.")
	fmt.Println()
	return nil
}
