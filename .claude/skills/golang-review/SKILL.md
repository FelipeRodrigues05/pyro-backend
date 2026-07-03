---
name: golang-code-review
description: >
  Faz code review de código Go, retornando os pontos de melhoria organizados por nível de
  severidade (Critico, Alto, Medio, Baixo), cada um com exemplo de antes/depois. Use sempre
  que o usuario pedir para revisar, analisar, dar feedback sobre, ou olhar codigo Go/Golang -
  mesmo que ele nao use a palavra review explicitamente (ex: da uma olhada nesse handler,
  o que acha desse pacote, tem algo errado aqui). Tambem use antes de fazer merge/commit de
  codigo Go quando o usuario pedir uma checagem de qualidade.
---

# Golang Code Review

Skill para revisar código Go de forma estruturada e acionável, priorizando o que realmente importa antes de detalhes cosméticos.

## Como revisar

1. **Leia o código completo antes de comentar.** Não revise arquivo por arquivo isoladamente se houver mais de um — entenda o fluxo entre eles primeiro (chamadas entre pacotes, quem usa o quê).
2. **Rode o código pela lista de checagem abaixo** (seção "O que checar"), indo dos níveis mais graves para os mais leves.
3. **Classifique cada achado em um dos 4 níveis** (seção "Níveis de severidade"). Não force achados — se o código está limpo em algum nível, diga isso explicitamente ("Nenhum problema crítico encontrado").
4. **Para cada achado, mostre um exemplo de correção** — trecho do código atual vs. versão sugerida. Use o código real do usuário, não um exemplo genérico, sempre que possível.
5. **Feche com um resumo curto**: quantos achados por nível, e qual seria o primeiro passo se o usuário só tiver tempo de corrigir uma coisa.

## Níveis de severidade

Use esses critérios para classificar — não pelo "quanto trabalho dá corrigir", mas pelo **impacto**:

### 🔴 Crítico
Causa bug em produção, race condition, vazamento de dados, panic não tratado, ou brecha de segurança.
- Erros ignorados (`_ = err` ou `val, _ := fn()`) em caminhos que afetam dados ou dinheiro
- Race conditions (acesso concorrente sem mutex/canal, `go func()` capturando variável de loop sem cópia)
- SQL Injection (concatenação de string em query em vez de parâmetros)
- Goroutine leak (goroutine sem forma de terminar, sem `ctx.Done()`)
- Nil pointer dereference em caminho alcançável
- Falta de filtro por tenant/workspace em query multi-tenant (vaza dado entre usuários/orgs)
- Deadlock potencial (lock adquirido em ordem inconsistente, mutex não liberado em early return)

### 🟠 Alto
Não quebra agora, mas é uma bomba-relógio — dívida técnica séria ou comportamento incorreto em casos de borda.
- Erros tratados mas sem contexto (`return err` sem `fmt.Errorf("pacote.Funcao: %w", err)`)
- Falta de timeout/cancelamento em chamadas externas (HTTP, DB) via `context.Context`
- Interface grande demais (mais de 3-4 métodos) forçando implementações desnecessárias
- Mutação de struct via receptor por valor quando deveria ser ponteiro (ou vice-versa, inconsistência entre métodos do mesmo tipo)
- Falta de teste em lógica de negócio não trivial (cálculos, regras de permissão, parsing)
- `context.Context` guardado em struct em vez de passado como parâmetro
- Recursos não fechados (`defer rows.Close()`, `defer resp.Body.Close()` ausentes)

### 🟡 Médio
Prejudica manutenção e legibilidade, mas não causa bug diretamente.
- Nomenclatura fora da convenção Go (`GetUserById` em vez de `GetUserByID`, pacotes com nome genérico tipo `utils`/`helpers`)
- Abstração prematura (interface criada antes de existir uma segunda implementação real)
- Função fazendo mais de uma coisa (dificulta teste e leitura)
- Duplicação de lógica que já existe em outro lugar do pacote
- Uso de `int`/`string` cru onde um tipo customizado (`type UserID uuid.UUID`) evitaria erros de troca de parâmetro
- Structs de erro ou sentinel errors mal definidos (não usa `errors.Is`/`errors.As` corretamente)

### 🟢 Baixo
Estilo, preferência, ou otimização sem impacto prático perceptível.
- Formatação (o `gofmt`/`goimports` já resolveria)
- Comentários redundantes (`// GetUser retorna o usuário` sem valor além do óbvio) ou ausência de comentário em função exportada
- Ordem de declaração de campos/métodos
- Pequenas otimizações de performance sem medição (micro-otimização prematura)
- Nomes de variáveis curtos em escopos pequenos (`i`, `err`, `ok` — isso geralmente está OK em Go, só reportar se realmente prejudicar leitura)

## Formato de saída

Estruture a resposta assim:

```
## Code Review — [nome do arquivo/pacote]

### 🔴 Crítico (N encontrados)
**1. [título curto do problema]** — `arquivo.go:linha`

[explicação breve do porquê é crítico]

Antes:
​```go
[trecho atual]
​```

Depois:
​```go
[trecho corrigido]
​```

### 🟠 Alto (N encontrados)
[mesmo formato]

### 🟡 Médio (N encontrados)
[mesmo formato]

### 🟢 Baixo (N encontrados)
[mesmo formato]

---
**Resumo:** X crítico, Y alto, Z médio, W baixo. Se só puder corrigir uma coisa agora: [a mais crítica/impactante].
```

Se um nível não tiver achados, mantenha o cabeçalho com "(0 encontrados) — nada a reportar" em vez de omitir a seção — isso deixa claro que a checagem foi feita, não esquecida.

## Notas

- Seja direto e específico — cite arquivo e linha sempre que possível, em vez de "em algum lugar do código".
- Não invente problemas para preencher todos os níveis. Um review com só 2 achados no total é um resultado válido e bom.
- Se o código seguir convenções específicas de um projeto que já apareceram na conversa (ex: padrão de erros com `fmt.Errorf("pacote.Função: %w", err)`, CQS com actions/queries separados, uso de `uuid.UUID` como ID), cheque contra essas convenções também, não só contra o Go idiomático genérico.
- Para arquivos muito grandes, é aceitável e recomendado revisar por partes (ex: um handler por vez), avisando o usuário que a review será feita em blocos.
