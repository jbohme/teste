# TCC — Sistema de votação acadêmico

API REST em **Go** para cadastro de eleitores, autenticação (JWT + refresh), gestão de eleições (admin), registro de voto único e **ledger** em PostgreSQL com encadeamento por hash (integridade auditável). O escopo funcional e de segurança está alinhado ao documento [`ideia.md`](ideia.md).

## Pré-requisitos

- Docker e Docker Compose **ou** Go 1.23+ e PostgreSQL 16+ (compatível com a imagem do `docker-compose.yml`).
- Variáveis de ambiente: ver [`.env.example`](.env.example).

## Executar com Docker

Na raiz do repositório:

```bash
docker compose up --build
```

A API fica em `http://localhost:8080`. O banco sobe com healthcheck; na primeira subida as migrações e o seed do admin são aplicados pelo binário (valores padrão em `docker-compose.yml`: usuário institucional `admin` / senha `admin123` — **altere em produção**).

Coleções HTTP de exemplo: pasta [`bruno/`](bruno/).

## Estrutura do código (resumo)

| Caminho | Papel |
|--------|--------|
| `cmd/api` | Ponto de entrada da API |
| `src/application` | Casos de uso (handlers) |
| `src/domain` | Regras e modelos de domínio |
| `src/infrastructure/http` | Rotas Chi, middlewares, JWT |
| `src/infrastructure/persistence/postgres` | Repositórios, ledger, segurança RF02 |
| `src/infrastructure/db/migrations` | SQL versionado |
| `src/testkit` | Testes (unitários; integração com tag `integration`) |

## Testes

```bash
go test ./...
```

Integração com Postgres (opcional):

```bash
export INTEGRATION_DATABASE_URL='postgres://...'
go test -tags=integration ./src/testkit/...
```

---

## Pendências para desenvolvimento posterior

Itens ainda fora do escopo implementado ou apenas parcialmente cobertos; úteis como backlog de TCC ou evolução do produto.

### Produto e escopo do `ideia.md`

- **Frontend React**: não há aplicação web no repositório; hoje só a API.
- **Blockchain em Ethereum (testnet)**: não implementado; o registro é **ledger SQL** com hashes encadeados (alternativa “simulada” aceitável no texto, mas não é rede Ethereum).
- **Node.js**: não utilizado; backend apenas em Go.

### API e domínio

- **`PATCH /v1/admin/elections/{id}`**: responde **501** — edição parcial de eleição não implementada.
- **Gestão de candidatos após criar eleição**: não há endpoints dedicados para incluir/remover candidatos fora do corpo da criação.
- **CORS em produção**: configurar `HTTP_CORS_ORIGINS` explicitamente; padrão sem CORS evita exposição acidental no browser.

### Segurança e requisitos (RS02 / artigo)

- **OWASP**: falta documentação ou testes automatizados explícitos para SQLi/XSS; endurecimento adicional pode incluir validação centralizada de entrada e revisão de superfície.
- **RS03 / RS04**: anonimato do voto e **modelo de ameaça** (ex.: STRIDE) — não há documento dedicado em `docs/` além do que já existir no trabalho escrito.
- **Rate limiting**: implementação **em memória por instância** da API; em ambiente com várias réplicas seria necessário Redis (ou similar) para limite global coerente.
- **`HTTP_TRUST_X_FORWARDED`**: só deve ser `true` atrás de proxy confiável; caso contrário o IP do cliente pode ser forjado para o bloqueio de login.

### Testes

- **Ledger corrompido no BD**: há teste de integração que cobre falha em `/v1/ledger/verify` quando o registro é alterado (rodar com tag `integration`).
- **Outros cenários OWASP / fuzz**: não cobertos.

### Operações e produção

- **HTTPS**, segredos fora do Compose, **rotação de `JWT_SECRET`**, backups de Postgres, métricas e logs estruturados: não tratados no código.

### Organização / DDD (opcional)

- Pasta tipo `src/infrastructure/blockchain/` como ACL da porta do ledger, se quiser espelhar o plano DDD original.
- Pastas vazias de exemplo no domínio (`value_objects/`, `events/`): cosmético.

### Inconsistências ou dívida técnica conhecidas

- **`Dockerfile`** usa imagem base `golang:1.23-alpine` enquanto o `go.mod` pode declarar outra versão de Go — alinhar versões para evitar surpresas no build CI.

---

Se quiser priorizar o “fechamento” do TCC, uma ordem razoável é: **frontend mínimo** → **documentação de segurança / modelo de ameaça** → **endpoints faltantes (patch eleição, candidatos)** → **Ethereum testnet** apenas se o orientador exigir cadeia real.
