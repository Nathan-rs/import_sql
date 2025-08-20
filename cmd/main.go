package main

import (
	"log"

	"github.com/Nathan-rs/import_sql/internal/ui"
)

func main() {

	if err := ui.RunMenu(); err != nil {
		log.Fatalf("Erro na aplicação: %v", err)
	}
}
