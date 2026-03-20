package container

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"
)

func ExecuteSQLStream(containerName, user, password, database, filePath string) error {

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(ctx,
		"docker", "exec", "-i", containerName,
		"mysql", "--force", "-u"+user, "-p"+password, database,
	)

	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("erro ao abrir arquivo: %v", err)
	}
	defer file.Close()

	cmd.Stdin = file
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Println()
	fmt.Printf("🐘 Executando %s no container %s...\n", filePath, containerName)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("erro ao executar SQL: %v", err)
	}

	fmt.Println("✅ Execução concluída.")
	fmt.Println()

	return nil
}
