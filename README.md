# Go Avançado: Alto Desempenho

Códigos e anotações do curso **Go Avançado - Alto Desempenho**, da Udemy. Cada aula é um módulo Go independente, com exemplos pequenos e comentados, e todos são reunidos por um workspace (`go.work`).

## Pré-requisitos

- [Go](https://go.dev/dl/) 1.27.4 ou superior
- [Graphviz](https://graphviz.org/download/) (opcional), para os grafos do `pprof`
- [Docker](https://www.docker.com/) (opcional), para gerar mocks com o mockery

## Como executar

```bash
git clone https://github.com/dev-julioc/golang-avancado.git
cd golang-avancado

# Entre na pasta da aula e execute (as aspas são necessárias por causa dos espaços)
cd "4 - Channels - Padroes - Concorrencia/4.6 - Pipeline"
go run .
```

A aula 6.1 é a exceção: nela, use `go run ./cmd/app`.

## Conteúdo

### 1. [Hello World](<1 - Hello World>)

Primeiro programa em Go.

### 2. [Slices, Arrays e Ponteiros](<2 - Slices, Arrays e Ponteiros>)

| Aula | Assunto |
| --- | --- |
| 2.1 Introdução | Diferença entre array e slice, `len`, `cap` e `append` |
| 2.2 Cópia simples | Array interno compartilhado e cópia segura com `copy` |
| 2.3 Deep copy | Shallow copy e deep copy em matrizes |
| 2.4 Ponteiros | Ponteiros, campos opcionais e receivers por valor e por ponteiro |
| 2.5 Deep copy com ponteiros | Cópia de structs que contêm ponteiros |
| 2.6 Map, Filter e Reduce | Operações funcionais sobre slices |

### 3. [Maps](<3 - Maps>)

| Aula | Assunto |
| --- | --- |
| 3.1 Introdução | Criação, iteração e verificação com `ok` |
| 3.2 Race condition | Acesso concorrente sem proteção (o erro é proposital) |
| 3.3 Mutex | Proteção do map com `sync.Mutex` |
| 3.4 Async map | Map concorrente com `sync.Map` |
| 3.5 Cache com mutex | Cache em memória usando `sync.Mutex` |
| 3.6 Cache com async map | O mesmo cache usando `sync.Map` |

### 4. [Channels e Padrões de Concorrência](<4 - Channels - Padroes - Concorrencia>)

| Aula | Assunto |
| --- | --- |
| 4.1 Introdução | Comunicação entre goroutines com channel sem buffer |
| 4.2 Channel com buffer | Envio sem bloqueio enquanto há espaço no buffer |
| 4.3 Direções | Channels somente de envio e somente de recebimento |
| 4.4 ErrorGroup | `WaitGroup` e `errgroup`, com retorno de erro e limite de goroutines |
| 4.5 Fan-out / fan-in | Distribuição do trabalho e junção dos resultados |
| 4.6 Pipeline | Processamento em etapas ligadas por channels |
| 4.7 Select | Espera em vários channels, com timeout |
| 4.8 Agendamento | Tarefa periódica com `time.Ticker` e parada controlada |
| 4.9 Broadcast | Envio da mesma mensagem a vários consumidores |

### 5. [Sincronização Avançada](<5 - Sincronizacao Avancada>)

| Aula | Assunto |
| --- | --- |
| 5.1 RWMutex | Leituras simultâneas e escrita exclusiva |
| 5.2 Once | Inicialização única de um recurso |
| 5.3 Cond | Sinalização de mudança de estado com `Signal` |
| 5.4 Gerenciando conexões | Pool de conexões limitado com `sync.Cond` |
| 5.5 Cond Broadcast | Liberação de várias goroutines de uma vez |
| 5.6 Pool | Reutilização de objetos com `sync.Pool` |
| 5.7 Atomic | Leitura e escrita atômicas de inteiros |

### 6. [Interfaces e Tipos Dinâmicos](<6 - Interfaces e Tipos Dinamicos>)

| Aula | Assunto |
| --- | --- |
| 6.1 Introdução | Conversores de JSON e XML atrás de uma mesma interface |
| 6.2 Interfaces vazias | Módulo criado, ainda sem exemplo |
| 6.3 Reflect | Inspeção e alteração de valores em tempo de execução |
| 6.5 Generics | Funções com e sem parâmetros de tipo |
| 6.6 Constraints numéricos | Constraint própria e o operador `~` |
| 6.7 Constraints pré-definidas | Pacotes `cmp` e `golang.org/x/exp/constraints` |
| 6.8 Exercício 1 | Busca genérica em listas |
| 6.9 Cache com generics | Cache com tipos de chave e valor parametrizados |

### 7. [Context](<7 - Context>)

| Aula | Assunto |
| --- | --- |
| 7.1 Introdução | Valores no contexto e chaves com tipo próprio |
| 7.2 Cancelamento | Encerramento de workers com `WithCancel` |
| 7.3 Timeout e deadline | Cancelamento automático com `WithTimeout` |
| 7.4 Request HTTP | Requisição com tempo limite (requer internet) |
| 7.5 Graceful shutdown | Servidor Echo que conclui as requisições em andamento antes de encerrar |
| 7.6 Encadeamento | Hierarquia de contextos pai e filhos |
| 7.7 Contexto customizado | Implementação própria de `context.Context` |

### 8. [Profiling](<8 - Profiling>)

| Aula | Assunto | Saída |
| --- | --- | --- |
| 8.1 CPU | Onde o tempo de CPU é gasto | `cpu.prof` |
| 8.2 Heap | Memória em uso e vazamentos | `heap.prof` |
| 8.3 Allocs | Histórico de alocações | `allocs.prof` |
| 8.4 Goroutines | Goroutines ativas e bloqueadas | `goroutines.prof` |
| 8.5 Threads | Criação de threads do sistema | `threads.prof` |
| 8.6 Mutex | Contenção de locks | `mutex.prof` |
| 8.7 Block | Tempo de bloqueio em sincronização | `block.prof` |
| 8.8 Trace | Linha do tempo da execução | `trace.out` |
| 8.9 Perfis via HTTP | Coleta com o servidor em execução, pela porta 6060 | - |
| 8.10 Profile customizado | Perfil próprio que conta tarefas ativas | `tarefas-ativas.prof` |

### 9. [Testes Automatizados](<9 - Testes Automatizados>)

| Aula | Assunto |
| --- | --- |
| 9.1 Introdução | Pacote `testing` e testes orientados a tabela |
| 9.2 Testify | Asserções com `testify` e subtestes com `t.Run` |
| 9.3 Mocks | Simulação de cliente HTTP com mocks gerados pelo mockery |
| 9.4 Contextos | Testes de cancelamento, timeout e valores do contexto |
| 9.5 Fuzz e Quick | Fuzzing nativo e testes de propriedade com `testing/quick` |
| 9.6 Benchmarking | Comparação entre soma iterativa e recursiva |

## Comandos úteis

Execute dentro da pasta da aula correspondente.

```bash
# Detectar race conditions (requer cgo e um compilador C)
go run -race .

# Testes
go test ./...
go test -v -cover ./...

# Fuzzing (aula 9.5)
go test -fuzz=FuzzInverterString -fuzztime=10s ./utils

# Benchmarks (aula 9.6)
go test -bench=. -benchmem ./math

# Abrir um perfil no navegador e um trace (módulo 8)
go tool pprof -http=:8081 cpu.prof
go tool trace trace.out

# Coletar CPU de um servidor em execução (aula 8.9)
go tool pprof "http://localhost:6060/debug/pprof/profile?seconds=10"
```

## Adicionando uma nova aula

1. Crie a pasta e inicialize o módulo:

   ```bash
   go mod init github.com/dev-julioc/golang-avancado/<modulo>/<aula>
   ```

2. Na raiz do repositório, atualize o workspace. O script encontra todos os `go.mod` e os registra no `go.work`:

   ```bash
   go run update-go-work.go
   ```
