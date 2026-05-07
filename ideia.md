Sistema de Votação Acadêmico com Análise de Segurança

1. 📌 Visão Geral

Objetivo:
Desenvolver um sistema de votação para ambiente acadêmico (ex: eleição de diretor), utilizando Blockchain para garantir integridade dos votos, com foco adicional em análise de segurança e vulnerabilidades.

Escopo:

Cadastro e autenticação de eleitores
Registro de votos
Apuração automática
Auditoria dos votos
Análise de segurança do sistema
2. 👥 Atores do Sistema
Eleitor (Aluno/Professor)
Pode votar uma única vez
Administrador
Cria eleição, gerencia candidatos, visualiza resultados
Sistema Blockchain
Responsável por armazenar os votos de forma imutável
3. ⚙️ Requisitos Funcionais
RF01 – Cadastro de Eleitor
O sistema deve permitir cadastro de eleitores com:
Nome
Identificador único (RA ou matrícula)
Senha (criptografada)

Critério de aceite:

Senha deve ser armazenada com hash (ex: bcrypt)
RF02 – Autenticação
O usuário deve conseguir autenticar no sistema

Critério de aceite:

Deve existir proteção contra:
brute force (limite de tentativas)
sessões inválidas
RF03 – Criação de Eleição
Administrador pode criar uma eleição com:
Nome
Data início/fim
Lista de candidatos
RF04 – Votação
Eleitor autenticado pode votar uma única vez

Regras:

Um voto por usuário
Não permitir alteração após envio
RF05 – Registro em Blockchain
O voto deve ser registrado em uma estrutura baseada em blockchain

Critério de aceite:

Cada voto deve gerar um hash único
Deve ser impossível alterar votos anteriores
RF06 – Apuração
O sistema deve contar votos automaticamente
RF07 – Auditoria
Deve ser possível verificar:
integridade dos votos
histórico de transações
4. 🔐 Requisitos Não Funcionais (Segurança)
RNF01 – Criptografia
Dados sensíveis devem ser protegidos
Senhas com hash seguro
RNF02 – Integridade
Garantir que votos não sejam alterados (uso de blockchain)
RNF03 – Autorização
Apenas usuários autenticados podem votar
RNF04 – Confidencialidade
Não deve ser possível associar voto ao eleitor diretamente

⚠️ (IMPORTANTE — ponto forte do seu artigo)

RNF05 – Disponibilidade
Sistema deve estar disponível durante período de votação
5. ⚠️ Requisitos de Segurança (para análise no artigo)

Esses são diferenciais acadêmicos:

RS01 – Prevenção de voto duplicado
Garantir unicidade do voto
RS02 – Proteção contra ataques
Brute force
SQL Injection
XSS

Referência:

OWASP
RS03 – Análise de anonimato
Separar identidade do voto
RS04 – Modelo de ameaça

Você deve considerar:

usuário malicioso
administrador mal-intencionado
ataque externo
6. 🧱 Arquitetura Sugerida
Frontend: React
Backend: Node.js / Go
Blockchain:
Ethereum (testnet)
ou
blockchain simulada (mais simples)
7. 🔄 Fluxo Principal
Usuário faz login
Sistema valida identidade
Usuário seleciona candidato
Sistema:
gera hash do voto
registra na blockchain
Sistema marca usuário como “já votou”
Apuração disponível após encerramento
8. 📊 Casos de Teste (essenciais)
Usuário tenta votar duas vezes → deve falhar
Voto alterado manualmente → deve ser detectado
Login com senha errada múltiplas vezes → bloqueio
Consulta de votos → integridade validada