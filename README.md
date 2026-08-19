# Calculadora em Golang (Terminal)

Uma calculadora simples, robusta e interativa para terminal desenvolvida em Go.

## 🚀 Como Executar

### Pré-requisitos
- Ter o [Go](https://go.dev/) instalado (versão 1.22 ou superior).

### Executar diretamente com `go run`:
```bash
cd /home/altacir/development/calculadora-go
go run .
```

### Compilar e rodar o binário:
```bash
go build -o calc .
./calc
```

### Executar os testes automatizados:
```bash
go test -v ./...
```

## ✨ Funcionalidades

- **Operações Suportadas:**
  - `+` : Soma (ex: `10 + 5`)
  - `-` : Subtração (ex: `20 - 8`)
  - `*` ou `x` : Multiplicação (ex: `7 * 6` ou `7 x 6`)
  - `/` : Divisão (ex: `100 / 4`) com proteção contra divisão por zero
  - `%` : Módulo/Resto da divisão (ex: `10 % 3`)
  - `^` : Potenciação (ex: `2 ^ 10`)

- **Modos de Entrada:**
  1. **Expressão Direta:** Digite `15 * 3` ou `2.5 + 4.1` direto no prompt.
  2. **Modo Passo a Passo:** Pressione `Enter` no prompt vazio para inserir número a número.

- **Comandos Úteis:**
  - `sair` ou `q`: Encerra o programa.
  - `ajuda` ou `help`: Exibe o menu de instruções.
  - `limpar` ou `clear`: Limpa a tela do terminal.
