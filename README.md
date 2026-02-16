# rateguard

Projeto de **Rate Limiter** em Go (desafio Go Expert / FullCycle).

Objetivo: limitar o número máximo de requisições por segundo, usando:
- **IP** do cliente
- **Token** opcional no header `API_KEY` (quando presente, **sobrepõe** o limite por IP)

O projeto usa **Redis** como store para contagem e TTL.

---

## Rotas

- `GET /api/v1/healthz` → status do serviço
- `GET /api/v1/zipcode/{zipcode}` → proxy para ViaCEP (somente CEP com 8 dígitos)

---

## Configuração

Variáveis de ambiente (com defaults):

- `HTTP_HOST` (default: `0.0.0.0`)
- `HTTP_PORT` (default: `8080`)
- `REDIS_HOST` (default: `localhost`)
- `REDIS_PORT` (default: `6379`)
- `RATE_LIMIT_IP` (default: `10`) — reqs por janela
- `RATE_LIMIT_TOKEN` (default: `20`) — reqs por janela quando `API_KEY` está presente
- `BLOCK_DURATION` (default: `60`) — janela em segundos (TTL no Redis)

Você pode usar um arquivo `.env` local (opcional). Se não existir, o app sobe normal lendo do ambiente.

---

## Rodando localmente

### Com Docker Compose
```bash
docker compose up --build
```

### Sem Docker
1. Suba um Redis local (ex.: `localhost:6379`)
2. Rode:
```bash
go run ./cmd/api
```

---

## Exemplo de chamada com Token
```bash
curl -H "API_KEY: mytoken" http://localhost:8080/api/v1/healthz
```

