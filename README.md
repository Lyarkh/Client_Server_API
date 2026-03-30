# Client-Server-API

Sistema de cotacao USD-BRL com dois componentes Go (server + client) que trocam dados respeitando timeouts via `context`.

## Requisitos

- Docker e Docker Compose

## Como executar

```bash
docker-compose up --build
```

O server sobe na porta 8080 e o client executa automaticamente apos o healthcheck passar, exibindo a cotacao no log.

Para parar:

```bash
docker-compose down
```

## Como testar manualmente

Com os containers rodando via `docker-compose up --build`, em outro terminal:

```bash
# Via curl (host)
curl http://localhost:8080/cotacao

# Via Docker (dentro do container)
docker exec client_server_api-server-1 wget -qO- http://localhost:8080/cotacao
```

Resposta esperada:
```json
{"bid":"5.00"}
```

O arquivo `cotacao.txt` e gerado automaticamente pelo client na raiz do projeto com o formato `Dolar: {valor}`. O arquivo e sobrescrito a cada execucao — nao acumula historico.

## Endpoints

| Metodo | Endpoint | Descricao |
|--------|----------|-----------|
| GET | /cotacao | Retorna cotacao USD-BRL em JSON |
| GET | /health | Healthcheck do servidor |

## Timeouts

| Componente | Operacao | Timeout |
|-----------|----------|---------|
| Server | API externa | 200ms |
| Server | SQLite | 10ms |
| Client | Requisicao | 300ms |
