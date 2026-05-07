# Segurança para o artigo: modelo de ameaça, OWASP, RNF04 e RS03

Este documento apoia a redação do TCC ao amarrar os requisitos de [ideia.md](../ideia.md) (RNF04, RS02–RS04) a uma análise explícita de riscos e às referências da OWASP. Ele descreve o **estado conceitual desejado** e o **que o repositório atualmente implementa ou ainda não cobre**, para manter rigor acadêmico.

Para invariantes de domínio e fluxo de voto, ver também [AGREGADOS_E_INVARIANTES.md](./AGREGADOS_E_INVARIANTES.md).

---

## 1. RNF04 (confidencialidade) e RS03 (anonimato)

### 1.1 Definição no escopo do trabalho

- **RNF04**: não deve ser possível **associar diretamente** o voto registrado na auditoria ao eleitor (identidade institucional ou conta).
- **RS03**: análise de **anonimato** — separar identidade do voto no desenho de dados e processos.

### 1.2 Como o sistema atual apoia esses requisitos

| Aspecto | Comportamento |
|--------|----------------|
| Registro no ledger | A tabela `ledger_entries` armazena `election_id`, `candidate_id`, `commitment_hash` e `committed_at`, **sem** coluna de eleitor. O tipo de domínio `BallotCommitment` também **proíbe** `VoterID` por construção. |
| Compromisso criptográfico | O `commitment_hash` é SHA-256 sobre `election_id`, `candidate_id` e um **nonce** imprevisível, o que impede inferir o voto só a partir do hash público sem conhecimento do nonce. |
| Unicidade do voto | A marcação “já votou” fica em `voter_participation` (ligação **eleitor ↔ eleição**), separada do conteúdo anônimo do ledger. |

Assim, **consultas normais ao ledger** não expõem o eleitor: o requisito de “não associar diretamente” é atendido no **modelo de dados público da cadeia**.

### 1.3 Limitações e riscos residuais (importante para o artigo)

Nenhum destes pontos “anula” o RNF04 no sentido de dado público, mas **qualificam** o RS03:

1. **Administrador de banco / infraestrutura**: quem controla o PostgreSQL, backups e logs de aplicação pode, em princípio, correlacionar **timestamp**, **sessão**, **ordem de commits** na mesma transação ou metadados de rede com uma linha do ledger. Isso é um limite típico de sistemas centralizados.
2. **Administrador da aplicação**: em cenários de logging amplo (ex.: registrar escolha em log de acesso), o anonimato seria quebrado por política operacional — o código atual não deve adicionar tal log, mas o **modelo de ameaça** deve assumir que políticas ruins são um vetor.
3. **Anonimato vs. auditabilidade**: garantir integridade (cadeia de hashes) e anonimato forte ao mesmo tempo costuma exigir primitivas adicionais (mix networks, criptografia homomórfica, bulletin boards com provas, etc.). O escopo deste trabalho permanece no **compromisso anônimo + ledger encadeado**, com limitações documentadas.

**Sugestão de texto para o artigo**: declarar explicitamente que o anonimato é **“no registro público de voto”** e que a **confiança** na separação identidade/voto em ambiente hostil depende de governança de infraestrutura e endurecimento operacional (seção 4).

---

## 2. RS04 — Modelo de ameaça

A [ideia.md](../ideia.md) pede consideração de: **usuário malicioso**, **administrador mal-intencionado** e **ataque externo**. Abaixo, um quadro **STRIDE** (Spoofing, Tampering, Repudiation, Information disclosure, Denial of service, Elevation of privilege) aplicado ao sistema de votação acadêmico (API Go + PostgreSQL + JWT + ledger SQL).

### 2.1 Ativos principais

- Credenciais e tokens (senhas hasheadas, JWT).
- Integridade e ordem dos registros no ledger (`ledger_entries`).
- Unicidade do voto (`voter_participation` + regras de domínio).
- Confidencialidade do voto em relação a observadores do ledger (RNF04/RS03).

### 2.2 Matriz STRIDE × ator (resumo para o artigo)

| Ameaça (STRIDE) | Usuário malicioso | Admin mal-intencionado | Ataque externo |
|-----------------|-------------------|------------------------|----------------|
| **Spoofing** (falsificar identidade) | Tentativa de uso de token alheio, credential stuffing | Emissão ou reuso de contas privilegiadas se o modelo de confiança for fraco | MITM se não houver TLS; roubo de JWT em cliente XSS |
| **Tampering** (alterar dados) | Exploração de bug de autorização para alterar recurso de outrem | Alteração direta no BD ou bypass de regras de negócio | SQL injection se consultas parametrizadas falharem em evoluções futuras |
| **Repudiation** | Eleitor nega ter votado (ou afirma ter votado outro) | Admin nega ação privilegiada | Depende de logs imutáveis e segregação de papéis — hoje parcial |
| **Information disclosure** | Enumeração de eleitores, vazamento por respostas verbosas | Acesso a correlacionar voto ↔ eleitor via infra | Vazamento por misconfiguração, dependências vulneráveis |
| **Denial of service** | Flood em login ou criação de recurso | Indisponibilidade acidental ou lock agressivo no ledger | Volume de requisições sem rate limit |
| **Elevation of privilege** | Eleitor acessa rotas `/admin` | Conta admin comprometida | JWT com claims mal validadas, bugs de RBAC |

### 2.3 Cenários prioritários para discussão no TCC

1. **Voto duplicado ou fora da janela**: mitigado por domínio + transação no fluxo `CastVote` (ver documento de agregados).
2. **Alteração de voto no BD**: detecção pela verificação da cadeia (`/v1/ledger/verify` e `VerifyChain`).
3. **Quebra de anonimato**: principalmente por **correlação temporal** ou **acesso privilegiado ao BD**, não por coluna `voter_id` no ledger.
4. **Brute force em login (RF02 / RS02)**: ainda **não** implementado no repositório; tratar como lacuna com mitigação proposta (rate limit, bloqueio progressivo, MFA opcional).

---

## 3. RS02 e OWASP — proteção contra ataques

### 3.1 Referências OWASP recomendadas no artigo

- **OWASP Top 10 (2021)** — categorias aplicáveis a APIs e backends: *A01 Broken Access Control*, *A02 Cryptographic Failures*, *A03 Injection*, *A04 Insecure Design*, *A05 Security Misconfiguration*, *A07 Identification and Authentication Failures*.
- **OWASP API Security Top 10** — especialmente **API1 Broken Object Level Authorization**, **API2 Broken Authentication**, **API4 Lack of Resources & Rate Limiting**, **API8 Security Misconfiguration**.
- **OWASP ASVS** (Application Security Verification Standard) — usar como **checklist** de maturidade (V2 autenticação, V4 controle de acesso, V5 validação, V9 comunicação, etc.), mesmo que nem todos os níveis sejam atingidos no protótipo.

### 3.2 Mapeamento RS02 → riscos OWASP → estado no projeto

| RS02 / foco | Risco OWASP típico | Situação no código (alto nível) |
|-------------|-------------------|----------------------------------|
| **Brute force** (RF02) | A07 / API2 | JWT após login com bcrypt; **sem** limite de tentativas documentado na API. |
| **SQL Injection** | A03 / API8 | Uso de queries parametrizadas (`$1`, `$2`) no Postgres; manter disciplina em novas queries. |
| **XSS** | A03 (em contexto web) | API JSON pura: XSS é principalmente risco de **futuro frontend**; citar CSP, sanitização e frameworks seguros quando o React existir. |

### 3.3 Outros controles OWASP-relevantes (para roadmap ou “trabalhos futuros”)

- **Rate limiting** e **WAF**/reverse proxy para DoS e credential stuffing.
- **Headers de segurança** (HSTS, `X-Content-Type-Options`, etc.) na borda ou middleware.
- **CORS restritivo** quando houver origem web fixa.
- **Rotação de segredos** (`JWT_SECRET`), TLS obrigatório em produção, política de backups cifrados.

---

## 4. Síntese para o capítulo de segurança do artigo

1. **RNF04 / RS03**: o trabalho adota **separação identidade–voto** no modelo persistido do ledger e **compromisso com nonce**; o artigo deve qualificar o anonimato frente a **insiders** e **correlação**.
2. **RS04**: apresentar atores da ideia e uma tabela STRIDE (ou diagrama DFD + ameaças) como evidência de **design consciente**, não só lista de ferramentas.
3. **RS02 / OWASP**: posicionar o protótipo frente ao **Top 10** e ao **API Security Top 10**, sendo explícito sobre **força** (parametrização, hashing de senha, JWT com escopo admin) e **lacunas** (brute force, rate limit, headers, TLS em produção).

Com isso, o artigo atende à intenção de **análise de segurança** alinhada aos requisitos formais, com linguagem acadêmica e rastreabilidade aos documentos e ao código do repositório.
