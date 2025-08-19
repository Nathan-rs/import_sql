# 🐳 Gerenciador de arquivos SQL em Containers Docker 🐘

Um programa em **Go** para facilitar o gerenciamento de arquivos `.sql` dentro de containers Docker com bancos MySQL.  
Importe, execute e remova scripts SQL usando uma interface interativa no terminal! 🎉

---

## 🚀 Funcionalidades

- 🔍 Listar containers Docker ativos para seleção
- 📂 Navegar no sistema de arquivos local para escolher arquivos `.sql`
- 📥 Importar arquivos `.sql` para o container (diretório `/tmp`)
- 🐘 Executar scripts SQL dentro do container no MySQL
- 🧹 Remover arquivos `.sql` do container
- 🎛 Interface interativa via terminal usando a biblioteca [survey](https://github.com/AlecAivazis/survey)

---

## 🛠 Pré-requisitos

- Docker instalado e containers MySQL(MariaDB) rodando
- Go instalado para compilar o programa
- Acesso ao comando `docker` com permissões adequadas
- Dependência Go: `github.com/AlecAivazis/survey/v2`

---

## ⚡ Como usar

### 1. Executar o programa

```bash
go run main.go
```

### 2. Compile o programa

```bash
go build -o main
```
