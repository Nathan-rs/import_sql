# 🐳  Gerenciador de arquivos SQL em Containers Docker 🐘

Um programa em **Go** para facilitar o gerenciamento de arquivos `.sql` dentro de containers Docker com bancos MySQL(MariaBD).
Importe, execute e remova scripts SQL usando uma interface interativa no terminal! 🎉

---

## 🚀 Funcionalidades

- 🔍 Listar containers Docker ativos para seleção
- 📂 Navegar no sistema de arquivos local para escolher arquivos `.sql`
- 📥 Importar arquivos `.sql` para o container (diretório `/tmp`)
- 🐘 Executar scripts SQL dentro do container no MySQL(MariaBD)
- 🧹 Remover arquivos `.sql` do container
- 🎛 Interface interativa via terminal usando a biblioteca [survey](https://github.com/AlecAivazis/survey)

---

## 🛠 Pré-requisitos

- Docker instalado e containers MySQL(MariaDB) rodando
- Go instalado para compilar o programa (opcional, se usar Docker)
- Acesso ao comando `docker` com permissões adequadas
- Dependência Go: `github.com/AlecAivazis/survey/v2` (se rodar localmente)

---

## ⚡ Como usar

### 1. Baixe as dependências do projeto

Esse comando baixa as dependências do projeto definidas em go.mod.

```bash
go mod download
```

### 2. Rode o programa

Esse comando executa o script main.go.

```bash
go run ./cmd
```