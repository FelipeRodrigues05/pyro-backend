---
name: golang-ci-local
description: Roda um pipeline de CI/CD local para projetos Go — lint, testes (se houver) e checagem de qualidade de código — e retorna um relatório consolidado com o que passou, o que falhou e o que corrigir. Use sempre que o usuário pedir para "rodar CI", "rodar os testes", "checar antes de commitar/dar push", "validar o código", "rodar lint", ou qualquer variação de checagem de qualidade num repositório Go local. Também use proativamente depois de gerar ou editar código Go relevante, perguntando se o usuário quer rodar o pipeline antes de seguir.
---

# Golang CI/CD Local

Skill para simular localmente o que um pipeline de CI rodaria num projeto Go, antes do usuário dar push — sem precisar de GitHub Actions ou qualquer CI remoto configurado.

## Pipeline (nessa ordem)

Rode sempre nessa sequência — se um passo falhar de forma bloqueante, ainda vale rodar os seguintes (não pare o pipeline inteiro), mas deixe claro no relatório final qual foi o primeiro a falhar.

### 1. Formatação
```bash
gofmt -l .
```
Lista arquivos que não estão formatados. Se houver saída, é falha (mas de fácil correção automática).

Correção automática:
```bash
gofmt -w .
```

### 2. Vet (checagem estática básica, já inclusa no Go)
```bash
go vet ./...
```
Pega erros comuns: printf com argumentos errados, struct tags inválidas, comparações suspeitas, etc.

### 3. Lint
```bash
golangci-lint run ./...
```
Se `golangci-lint` não estiver instalado, avise o usuário e ofereça instalar:
```bash
go install github.com/golangci-lint/golangci-lint/cmd/golangci-lint@latest
```
Se não houver acesso à internet no ambiente, informe isso e caia para `go vet` + `gofmt` como alternativa mínima, deixando claro no relatório que o lint completo não rodou.

Se o projeto tiver um `.golangci.yml` ou `.golangci.yaml` na raiz, use a configuração dele — não ignore regras customizadas do projeto.

### 4. Build
```bash
go build ./...
```
Garante que o projeto compila antes de perder tempo rodando teste.

### 5. Testes (se houver)
Primeiro verifique se existem arquivos `*_test.go`:
```bash
find . -name '*_test.go' -not -path './vendor/*'
```
Se não houver nenhum, pule esse passo e avise no relatório final ("nenhum teste encontrado — considere adicionar testes para [pacotes com lógica de negócio, se identificáveis]"), em vez de reportar como falha.

Se houver, rode com cobertura:
```bash
go test ./... -race -cover
```
- Sempre use `-race` — detecta race conditions, que são o tipo de bug mais caro de debugar depois.
- Se algum teste falhar, capture o output relevante (nome do teste, arquivo, mensagem de erro) em vez de colar o log inteiro.

### 6. Verificação de módulos
```bash
go mod tidy -diff
```
(Se a flag `-diff` não existir na versão do Go instalada, rode `go mod tidy` e depois `git diff go.mod go.sum` para ver se algo mudaria.)
Sinaliza se `go.mod`/`go.sum` estão desatualizados em relação ao código.

## Formato do relatório final

```
## CI Local — [nome do projeto/pasta]

| Etapa | Status | Detalhes |
|---|---|---|
| gofmt | ✅/❌ | N arquivos não formatados |
| go vet | ✅/❌ | N problemas |
| golangci-lint | ✅/❌ ⚠️ (não instalado) | N problemas |
| go build | ✅/❌ | — |
| go test | ✅/❌ ⚠️ (sem testes) | X/Y testes passaram, cobertura Z% |
| go mod tidy | ✅/❌ | — |

### Detalhes das falhas
[para cada ❌, mostrar o trecho de output relevante e, se for simples, o comando exato pra corrigir]

### Resultado
✅ Pronto para commit/push — ou —
❌ Bloqueado em: [primeira etapa que falhou de forma crítica: build ou testes]
```

## Regras importantes

- **`go build` e `go test` que falham são bloqueantes** — não recomende push/commit se algum desses falhar.
- **`gofmt`, `go vet` e `golangci-lint` são corrigíveis automaticamente na maior parte dos casos** — ofereça rodar a correção automática (`gofmt -w .`, e `golangci-lint run --fix` quando aplicável) em vez de só reportar.
- **Nunca rode `git commit`, `git push` ou qualquer comando que altere o repositório remoto** sem confirmação explícita do usuário — essa skill só executa checagens locais e leitura.
- Se o diretório atual não for a raiz de um módulo Go (sem `go.mod`), avise o usuário e pergunte o caminho correto em vez de assumir.
- Se o projeto for um monorepo com múltiplos módulos Go (vários `go.mod`), pergunte ao usuário se quer rodar em todos ou só no módulo atual antes de sair rodando em tudo.
