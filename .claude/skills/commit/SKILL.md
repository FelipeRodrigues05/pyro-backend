---
name: git-commit-message
description: >
  Gera mensagens de commit a partir das alteracoes atuais (git diff/git status), seguindo o
  padrao Conventional Commits. Use sempre que o usuario pedir para escrever, sugerir ou gerar
  uma mensagem de commit, perguntar o que mudou antes de commitar, pedir para revisar o diff
  para fins de commit, ou disser algo como 'commita isso pra mim', 'que mensagem eu uso aqui',
  'resume essas mudancas'. Nao executa o commit sozinha — so gera o texto da mensagem.
---

# Git Commit Message

Skill para gerar mensagens de commit claras a partir do que realmente mudou no working tree, seguindo o padrão [Conventional Commits](https://www.conventionalcommits.org/).

## Como gerar a mensagem

1. **Levante o contexto real das mudanças** antes de escrever qualquer coisa:
   ```bash
   git status
   git diff HEAD
   ```
   Se já houver arquivos staged (`git add` já foi feito), use `git diff --staged` em vez de `git diff HEAD` — a mensagem deve refletir o que **vai** ser commitado, não o working tree inteiro.

   Se não houver nenhuma mudança (`git diff` vazio e `git status` limpo), avise o usuário em vez de inventar uma mensagem.

2. **Leia o diff de verdade**, não só os nomes de arquivo — o tipo e o escopo do commit dependem do *conteúdo* da mudança, não só de qual arquivo foi tocado (ex: mudar um arquivo `_test.go` normalmente é `test:`, mas se o teste foi ajustado porque o comportamento mudou, pode ser parte de um `fix:`/`feat:` maior).

3. **Se houver mudanças de naturezas muito diferentes misturadas** (ex: uma feature nova + uma correção de bug não relacionada no mesmo diff), avise o usuário e sugira separar em dois commits — não force tudo numa mensagem só. Ofereça a mensagem para cada parte se ele quiser fazer `git add -p`.

## Formato — Conventional Commits

```
<tipo>(<escopo opcional>): <descrição curta no imperativo>

<corpo opcional — o quê e por quê, não como>

<rodapé opcional — BREAKING CHANGE, Closes #123, etc.>
```

**Tipos:**
| Tipo | Quando usar |
|---|---|
| `feat` | Nova funcionalidade |
| `fix` | Correção de bug |
| `docs` | Só documentação (README, comentários, etc.) |
| `style` | Formatação, sem mudança de lógica (gofmt, espaçamento) |
| `refactor` | Mudança de código que não corrige bug nem adiciona feature |
| `test` | Adição ou ajuste de testes |
| `chore` | Manutenção — deps, configs, build, CI |
| `perf` | Mudança focada em performance |

**Regras da descrição curta:**
- Modo imperativo: "adiciona", "corrige", "remove" — não "adicionado", "adicionando", "correção de".
- Até ~50 caracteres na linha de assunto quando possível; nunca termina com ponto final.
- Escopo (entre parênteses) é o pacote/módulo afetado quando fizer sentido — ex: `feat(notes): adiciona busca full-text`, `fix(auth): corrige expiração de token JWT`. Se a mudança tocar o projeto inteiro ou não houver um escopo claro, pode omitir.
- O corpo só é necessário se a descrição curta não for autoexplicativa — explique o **porquê** da mudança, não repita o diff em prosa.
- Use `BREAKING CHANGE:` no rodapé se a mudança quebra compatibilidade (assinatura de função exportada, schema de banco, contrato de API).

## Saída

Sempre ofereça:
1. **A mensagem pronta**, em um bloco de código (pra facilitar copiar).
2. Se houver ambiguidade real entre dois tipos (ex: pode ser `fix` ou `refactor`), mostre as duas opções e explique a diferença de interpretação — não escolha silenciosamente.
3. Se o diff for grande/multi-arquivo, pode oferecer também uma versão com corpo detalhado (bullet points do que mudou por arquivo/pacote), além da linha de assunto.

Exemplo de saída:

```
feat(gamification): adiciona cálculo de nível por XP acumulado

Implementa CalculateLevel e XPForLevel com curva de raiz quadrada,
usados pelo endpoint de perfil de gamificação.
```

## Regras importantes

- **Nunca rode `git commit`, `git add` ou `git push` sozinha.** Essa skill só lê o estado do repositório (`git status`, `git diff`, `git log`) e gera texto — a ação de commitar é sempre do usuário, mesmo que ele peça "comita isso pra mim". Nesse caso, entregue a mensagem pronta e pergunte se ele quer que você rode o commit (aí sim, com confirmação explícita, pode propor o comando `git commit -m "..."` para ele revisar antes).
- Se o repositório usar um padrão de commit diferente do Conventional Commits (ex: já existem mensagens no `git log` que seguem outro estilo), rode `git log --oneline -10` primeiro e siga o padrão que já está em uso no projeto em vez de forçar Conventional Commits.
- Não invente detalhes que não estão no diff (nomes de issue, números de ticket) — só inclua rodapé tipo `Closes #123` se o usuário informar o número.
