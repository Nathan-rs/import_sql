# Contexto do Projeto: import_sql

## Descrição

Este projeto é uma aplicação em Go que facilita a importação, execução e remoção de arquivos `.sql` em containers Docker que executam bancos de dados MySQL ou MariaDB. A interface é interativa e funciona diretamente no terminal, utilizando a biblioteca `survey`.

---

## Funcionalidades Principais

- Listar containers Docker ativos para seleção.
- Navegar pelo sistema de arquivos local para escolher arquivos `.sql`.
- Importar arquivos `.sql` para o container (diretório `/tmp/`).
- Executar scripts SQL dentro do container no banco de dados.
- Remover arquivos `.sql` do container.
- Interface interativa via terminal.

---

## Estrutura dos Arquivos

- `main.go`: Código principal da aplicação, responsável pela lógica de seleção de container, navegação de arquivos, importação, execução e remoção de scripts SQL.
- `docker-compose.yml`: Define o serviço do app usando a imagem `golang:1.25`, monta o diretório do projeto e executa o programa Go.
- `go.mod`: Gerencia as dependências do projeto, incluindo a biblioteca `survey`.
- `TODO.txt`: Lista comandos e instruções úteis para o funcionamento do app.

---

## Fluxo de Uso

1. **Selecionar Container**: O usuário escolhe o container do banco de dados usando o comando `docker ps --format "{{.Names}} ({{.Image}})"`.
2. **Importar SQL**: O usuário navega pelos diretórios locais, seleciona um arquivo `.sql` e importa para o container via `docker cp`.
3. **Executar SQL**: O usuário informa as credenciais do banco e executa o arquivo `.sql` dentro do container usando o comando `mysql -u<user> -p<password> <database> -e "source /tmp/<arquivo.sql>"`.
4. **Remover SQL**: O usuário remove o arquivo `.sql` do container via `docker exec <container> rm -f /tmp/<arquivo.sql>`.

---

## Requisitos

- Docker instalado e containers MySQL/MariaDB rodando.
- Go instalado (opcional, se usar Docker).
- Permissões para executar comandos Docker.
- Dependências Go: `github.com/AlecAivazis/survey/v2`.

---

## Observações Técnicas

- O programa utiliza comandos Docker para manipulação dos arquivos e execução dos scripts.
- A interface interativa é feita com a biblioteca `survey`.
- O container principal para execução do app é chamado `go_dev`.
- O diretório de trabalho do container é `/app`, com o código montado via volume.

---

## Comandos Úteis

- Subir o ambiente: `docker-compose up -d --build`
- Baixar dependências: `docker exec go_dev go mod download`
- Executar o programa: `docker exec go_dev go run main.go`
- Buildar o programa: `docker exec go_dev go build -o main`
- Finalizar: `docker