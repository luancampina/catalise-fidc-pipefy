# Catálise FIDC → Pipefy

Ferramenta de automação para ingestão de fundos FIDC da base pública da CVM e criação de cards no Pipefy.

## 📋 Sobre

Este script automatiza o processo de:
1. Download dos dados de fundos da CVM
2. Filtragem por critérios específicos da Catálise Investimentos
3. Criação de cards no Pipefy via API GraphQL

---

## 🚀 Instalação

### Pré-requisitos

- Go 1.21 ou superior
- Acesso à internet (para download da CVM e API Pipefy)
- Credenciais da conta de serviço Pipefy

### Clone e Setup

```bash
# Clone o repositório
git clone https://github.com/luancampina/catalise-fidc-pipefy.git
cd catalise-fidc-pipefy

# Copie o arquivo de exemplo e configure
cp .env.example .env

# Edite o .env com suas credenciais
nano .env  # ou seu editor preferido

# Instale as dependências
go mod download

# Compile (opcional)
go build -o catalise-fidc-pipefy .
```

---

## ⚙️ Configuração

### Variáveis de Ambiente

Edite o arquivo `.env` com os valores obtidos da Catálise:

| Variável | Descrição | Obrigatório |
|----------|-----------|-------------|
| `PIPEFY_TOKEN` | Token de autenticação | Sim |
| `PIPEFY_PIPE_ID` | ID do Pipe de destino | Sim |
| `PIPEFY_FIELD_RAZAO_SOCIAL` | ID do campo "Razão Social" | Sim |
| `PIPEFY_FIELD_CNPJ` | ID do campo "CNPJ" | Sim |
| `PIPEFY_FIELD_PATRIMONIO` | ID do campo "Patrimônio líquido" | Sim |

### Obtendo os IDs dos Campos

Acesse https://app.pipefy.com/graphiql e execute:

```graphql
query {
  pipe(id: "SEU_PIPE_ID") {
    start_form_fields {
      id
      label
    }
  }
}
```

---

## 🔄 Normalização de Dados

### Tratamento de Patrimônio Vazio

Alguns fundos na base CVM podem ter o campo `PATRIMONIO_LIQUIDO` vazio. O script trata automaticamente esses casos:

1. **Normalização**: Valores vazios são convertidos para `0`
2. **Rastreabilidade**: Fundos normalizados são marcados internamente (`PatrimonioVazio: true`)
3. **Visibilidade**: 
   - No `--preview-csv`: coluna "Obs" mostra `⚠ vazio`
   - No `--logs-run`: detalhes mostram observação "Patrimônio vazio (definido como 0)"
   - No `--export-csv`: coluna "Patrimônio Vazio" indica "Sim" ou "Não"
4. **Logs de execução**: Fundos com patrimônio vazio são registrados no banco com nota explicativa

Este comportamento garante que nenhum dado seja perdido ou cause erros na criação de cards, mantendo auditoria completa das normalizações aplicadas.

---

## ▶️ Execução

Duas formas de rodar:

```bash
# Direto do source (dev)
go run . --help

# Ou via binário compilado
go build -o catalise-fidc-pipefy .
./catalise-fidc-pipefy --help
```

O resto da doc usa `go run .` mas funciona igual com o binário.

### Modo Principal (Ingestão Completa)

```bash
# Rodar com configurações padrão (5 workers)
go run .

# Rodar com mais workers paralelos (mais rápido)
go run . --workers=10

# Modo verbose para debug
go run . --verbose
```

### Helpers (Ferramentas Auxiliares)

```bash
# Listar campos do Pipe (obter field_ids para .env)
go run . --list-fields

# Preview dos dados filtrados (sem criar nada)
go run . --preview-csv

# Testar integração com Pipefy
go run . --test-card

# Simular execução sem criar cards
go run . --dry-run

# Limpar todos os cards do Pipe (cuidado!)
go run . --clear-cards

# Ver todas as opções
go run . --help
```

### Logs e Histórico

```bash
# Ver detalhes da última execução (mais prático!)
go run . --log

# Ver histórico de todas as execuções
go run . --logs

# Ver detalhes de uma execução específica (por timestamp parcial)
go run . --logs-run="2026-02-05"           # apenas data
go run . --logs-run="2026-02-05T10:55"     # data e hora
go run . --logs-run="2026-02-05T10:55:36"  # timestamp completo
```

### Export CSV

```bash
# Exportar resultado da execução para CSV
go run . --export-csv=resultado.csv
```

### Flags Disponíveis

| Flag | Descrição | Default |
|------|-----------|---------|
| `--list-fields` | Lista campos do Pipe com IDs | - |
| `--preview-csv` | Mostra preview dos dados filtrados | - |
| `--test-card` | Cria card de teste e deleta | - |
| `--dry-run` | Simula execução sem criar cards | - |
| `--clear-cards` | Remove todos os cards do Pipe | - |
| `--log` | Detalhes da **última** execução | - |
| `--logs` | Histórico de todas as execuções | - |
| `--logs-run=TIMESTAMP` | Detalhes de uma execução (aceita parcial) | - |
| `--export-csv=PATH` | Exporta resultado para CSV | - |
| `--workers` | Número de goroutines paralelas | 5 |
| `--verbose` | Logs mais detalhados | false |

### Workflow Recomendado

```bash
# 1. Descobrir IDs dos campos
go run . --list-fields

# 2. Configurar .env com os IDs obtidos
nano .env

# 3. Verificar se os dados estão corretos (observe fundos com patrimônio vazio!)
go run . --preview-csv

# 4. Testar a integração
go run . --test-card

# 5. Simular a execução completa
go run . --dry-run

# 6. Executar
go run . --workers=10

# 7. Ver detalhes da última execução
go run . --log

# 8. Ou ver histórico de execuções
go run . --logs

# 9. Buscar execução por data/hora
go run . --logs-run="2026-02-05"

# 10. Exportar resultado para CSV (opcional)
go run . --export-csv=resultado.csv

# 11. Se precisar limpar para testar novamente
go run . --clear-cards
```

---

## 📊 Exemplo de Saída

### Execução Principal

```
[INFO] ================================================
[INFO] Catálise FIDC → Pipefy - Iniciando execução
[INFO] ================================================
[INFO] Workers: 10 | Verbose: false | DryRun: false | CSV: false
[INFO] ------------------------------------------------
[INFO] Baixando dados da CVM...
[INFO] Total de fundos no arquivo: 86952
[INFO] Aplicando filtros...
[INFO]   → Tipo FIDC: 7148 fundos
[INFO]   → Em funcionamento: 3998 fundos
[INFO]   → Gestor Catálise: 99 fundos
[INFO] ------------------------------------------------
[INFO] Criando cards no Pipefy...
[OK]   [W03] FIDC CATÁLISE CREDITO I → Card #850123456 (312ms)
[OK]   [W01] FIDC CATÁLISE CREDITO II → Card #850123457 (287ms)
[ERRO] [W05] FIDC EXEMPLO: campo inválido
...
[INFO] ================================================
[INFO] RELATÓRIO DA EXECUÇÃO
[INFO] ================================================
[INFO] Run ID: 2026-02-05T10:30:00-03:00
[INFO] Duração: 4.73s
[INFO] Workers utilizados: 10
[INFO] ------------------------------------------------
[INFO] Fundos processados: 99
[OK]   Cards criados: 97
[ERRO] Falhas: 2
[INFO] Taxa de sucesso: 98.0%
[INFO] Speedup vs sequencial: 10.2x mais rápido
[INFO] ================================================
[INFO] Log salvo em: ./catalise_fundos.db
[INFO] ✅ Execução finalizada!
```

### Preview com Patrimônio Vazio

O script detecta automaticamente fundos com patrimônio vazio e os marca:

```
[INFO] Estatísticas de filtro:
[INFO]   → Total no arquivo: 86952
[INFO]   → Após filtro FIDC: 7148
[INFO]   → Após filtro situação: 3998
[INFO]   → Após filtro gestor: 99
[WARN]   ⚠ Patrimônio vazio (definido como 0): 42

┌────┬─────────────────────────────────────┬────────────────┬──────────────┬───────────┐
│ #  │ Razão Social                        │ CNPJ           │ Patrimônio   │ Obs       │
├────┼─────────────────────────────────────┼────────────────┼──────────────┼───────────┤
│ 17 │ LIBRA FUNDO DE INVESTIMENTO EM C... │ 45274408000190 │ 0            │ ⚠ vazio   │
└────┴─────────────────────────────────────┴────────────────┴──────────────┴───────────┘
```

### Histórico de Execuções (--logs)

```
[INFO] ================================================
[INFO] HISTÓRICO DE EXECUÇÕES
[INFO] ================================================
┌───────────────────────────┬──────────────────┬───────┬─────────┬───────┬───────┐
│ Run ID                    │ Data             │ Total │ Sucesso │ Erros │ Taxa  │
├───────────────────────────┼──────────────────┼───────┼─────────┼───────┼───────┤
│ 2026-02-05T10:55:36-03:00 │ 05/02/2026 13:55 │ 99    │ 57      │ 42    │ 57.6% │
│ 2026-02-05T10:53:37-03:00 │ 05/02/2026 13:53 │ 99    │ 0       │ 99    │ 0.0%  │
└───────────────────────────┴──────────────────┴───────┴─────────┴───────┴───────┘

[INFO] Use --log para ver a última execução ou --logs-run="TIMESTAMP" para uma específica
```

### Última Execução (--log)

O comando mais prático para ver o resultado da última execução:

```bash
go run . --log
```

### Detalhes de Execução (--logs-run)

```
[INFO] ================================================
[INFO] DETALHES DA EXECUÇÃO: 2026-02-05T10:55:36-03:00
[INFO] ================================================
[INFO] Total: 99 | Sucesso: 57 | Erros: 42 | Com observações: 42

┌────────┬────────────────┬────────────────────────────────┬────────────┬───────────┬─────┐
│ Status │ CNPJ           │ Razão Social                   │ Card ID    │ Duração   │ Obs │
├────────┼────────────────┼────────────────────────────────┼────────────┼───────────┼─────┤
│ ✓      │ 30142432000106 │ IPÊ - FUNDO DE INVESTIMENT...  │ 1293664948 │ 1028ms    │     │
│ ✗      │ 45274408000190 │ LIBRA FUNDO DE INVESTIMENT...  │ -          │ 228ms     │ ⚠   │
└────────┴────────────────┴────────────────────────────────┴────────────┴───────────┴─────┘

[WARN] OBSERVAÇÕES:
  ⚠ 45274408000190: Patrimônio vazio (definido como 0)

[ERRO] ERROS:
  ✗ 45274408000190: erro GraphQL: campo inválido
```

---

## ⚡ Performance

O script usa **goroutines** (worker pool) para criar cards em paralelo:

| Workers | Tempo estimado (96 cards) |
|---------|---------------------------|
| 1 (sequencial) | ~48 segundos |
| 5 (default) | ~10 segundos |
| 10 | ~5 segundos |

Ajuste com `--workers=N` conforme rate limits do Pipefy.

---

## 🗃️ Persistência e Analytics (Diferencial)

O script mantém um **histórico temporal dos fundos** em SQLite, permitindo análises de variação patrimonial.

### Export CSV

Exporte os resultados de uma execução para CSV:

```bash
./catalise-fidc-pipefy --export-csv=resultado.csv
```

O CSV gerado contém:
- Status (SUCCESS/ERROR)
- CNPJ
- Razão Social
- Patrimônio
- Patrimônio Vazio (Sim/Não)
- Card ID
- Duração (ms)
- Erro (se houver)
- Timestamp

### Banco de Dados

Arquivo: `catalise_fundos.db`

**Tabelas:**
- `fund_snapshots` — Snapshots diários do patrimônio de cada fundo
- `execution_logs` — Histórico de sucesso/erro na criação de cards (inclui campo `notes` para observações como patrimônio vazio)

### Comandos de Analytics

```bash
# Estatísticas gerais
./catalise-fidc-pipefy --stats

# Meses de maior e menor liquidez por fundo
./catalise-fidc-pipefy --stats-extremes

# Histórico de um fundo específico
./catalise-fidc-pipefy --stats-fund="12.345.678/0001-90"

# Tendência mensal do patrimônio total
./catalise-fidc-pipefy --stats-trend
```

### Exemplo: --stats-extremes

```
[INFO] 📅 MESES DE MAIOR E MENOR LIQUIDEZ POR FUNDO

┌────────────────────────────────┬─────────────────────────────┬─────────────────────────────┬───────────┐
│ Fundo                          │ Mês Maior Liquidez          │ Mês Menor Liquidez          │ Amplitude │
├────────────────────────────────┼─────────────────────────────┼─────────────────────────────┼───────────┤
│ FIDC CATÁLISE TECH IV          │ 2026-01 (R$ 51M)            │ 2025-10 (R$ 32M)            │ +59.4%    │
│ FIDC CATÁLISE AGRO I           │ 2025-11 (R$ 395M)           │ 2025-10 (R$ 298M)           │ +32.5%    │
│ FIDC CATÁLISE CREDITO I        │ 2025-12 (R$ 530M)           │ 2025-10 (R$ 412M)           │ +28.6%    │
└────────────────────────────────┴─────────────────────────────┴─────────────────────────────┴───────────┘

[INFO] 💡 Insights:
  • FIDC CATÁLISE TECH IV teve a maior amplitude (59.4%)
  • 75% dos fundos tiveram pico de liquidez em Dez/2025
```

### Queries SQL Disponíveis

O módulo de storage demonstra conhecimento em SQL avançado:

- **CTEs** (Common Table Expressions)
- **Window Functions** (ROW_NUMBER, LAG, FIRST_VALUE)
- **Agregações** com GROUP BY e HAVING
- **Joins** e subqueries
- **Índices** para performance

Consulte `STORAGE_ANALYTICS.md` para ver todas as queries.

---

## 📁 O que acontece no Pipefy

Após a execução bem-sucedida:

1. **Cards criados:** Um card para cada fundo FIDC da Catálise em funcionamento normal
2. **Campos preenchidos:**
   - **Razão Social:** Nome completo do fundo (ex: "FIDC CATÁLISE CREDITO I")
   - **CNPJ:** CNPJ formatado do fundo
   - **Patrimônio líquido:** Valor do patrimônio conforme base CVM

3. **Localização:** Cards aparecem na primeira fase do Pipe configurado

---

## 🏗️ Estrutura do Projeto

```
catalise-fidc-pipefy/
├── main.go                 # Ponto de entrada e orquestração
├── cmd/
│   ├── flags.go            # Parsing de flags CLI
│   └── stats.go            # Comandos de analytics e logs
├── internal/
│   ├── cvm/
│   │   ├── downloader.go   # Download e parse do ZIP/CSV
│   │   ├── filter.go       # Filtros de negócio
│   │   └── models.go       # Estruturas de dados (Fundo)
│   ├── pipefy/
│   │   ├── client.go       # Cliente HTTP/GraphQL
│   │   ├── mutations.go    # Mutations (createCard, deleteCard)
│   │   ├── queries.go      # Queries (listFields, allCards)
│   │   ├── worker.go       # Worker pool para paralelismo
│   │   └── helpers.go      # Helpers CLI (list-fields, test-card)
│   ├── report/
│   │   ├── colors.go       # Cores ANSI para terminal
│   │   ├── logger.go       # Logger customizado (Info, OK, Warn, Error)
│   │   ├── table.go        # Tabelas formatadas ASCII
│   │   └── summary.go      # Relatório de execução
│   └── storage/
│       └── sqlite.go       # Persistência e analytics SQL
├── .env.example            # Template de configuração
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

---

## 🔧 Troubleshooting

### Erro de autenticação Pipefy

```
[ERRO] Falha na autenticação: 401 Unauthorized
```
→ Verifique se o `PIPEFY_TOKEN` está correto no `.env`

### Timeout no download

```
[ERRO] Timeout ao baixar ZIP da CVM
```
→ Verifique sua conexão. O script tentará automaticamente 3 vezes.

### Campo inválido no Pipefy

```
[ERRO] Invalid field_id
```
→ Confirme os IDs dos campos via GraphiQL

---

## 📜 Licença

Projeto desenvolvido para o case técnico Catálise Investimentos - Janeiro 2026
