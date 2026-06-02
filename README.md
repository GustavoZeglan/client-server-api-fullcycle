# Desafio Client-Server-API (Go Expert)

Este projeto foi desenvolvido como parte do desafio sobre manipulação de HTTP, Contextos, Banco de Dados e Arquivos em Go. 

O sistema é composto por duas aplicações interligadas (`client.go` e `server.go`) que realizam a busca, persistência e salvamento da cotação atual do Dólar (USD-BRL), respeitando limites estritos de tempo através do pacote `context`.

## Como Executar o Projeto

Certifique-se de estar na raiz do projeto ao abrir os terminais.

Passo 1: Inicializar o Servidor
Abra um terminal e execute o comando abaixo para subir o servidor HTTP e inicializar o banco de dados SQLite:

```go run cmd/server/server.go```

Você deverá ver a mensagem: Server running on port :8080.

Passo 2: Executar o Cliente
Abra um segundo terminal e execute o cliente para efetuar a requisição de cotação:

```go run cmd/client/client.go```