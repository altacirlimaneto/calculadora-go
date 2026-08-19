package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Códigos de cor ANSI para terminal
const (
	CorReset   = "\033[0m"
	CorNegrito = "\033[1m"
	CorVermelho = "\033[31m"
	CorVerde   = "\033[32m"
	CorAmarelo = "\033[33m"
	CorAzul    = "\033[34m"
	CorCiano   = "\033[36m"
)

func exibirCabecalho() {
	fmt.Println(CorCiano + CorNegrito + "========================================" + CorReset)
	fmt.Println(CorCiano + CorNegrito + "         CALCULADORA EM GOLANG          " + CorReset)
	fmt.Println(CorCiano + CorNegrito + "========================================" + CorReset)
	fmt.Println("Operações suportadas:")
	fmt.Println("  " + CorAmarelo + "+ " + CorReset + ": Adição")
	fmt.Println("  " + CorAmarelo + "- " + CorReset + ": Subtração")
	fmt.Println("  " + CorAmarelo + "* " + CorReset + ": Multiplicação (ou 'x')")
	fmt.Println("  " + CorAmarelo + "/ " + CorReset + ": Divisão")
	fmt.Println("  " + CorAmarelo + "% " + CorReset + ": Módulo (resto da divisão)")
	fmt.Println("  " + CorAmarelo + "^ " + CorReset + ": Potenciação")
	fmt.Println(CorCiano + "----------------------------------------" + CorReset)
	fmt.Println("Dica: Digite a expressão direta (ex: " + CorVerde + "10 + 5" + CorReset + " ou " + CorVerde + "2 ^ 8" + CorReset + ")")
	fmt.Println("      ou pressione Enter para o modo passo a passo.")
	fmt.Println("      Digite " + CorVermelho + "'sair'" + CorReset + " ou " + CorVermelho + "'q'" + CorReset + " para encerrar.")
	fmt.Println(CorCiano + "========================================" + CorReset)
	fmt.Println()
}

// formatarResultado formata o número removendo decimais desnecessários (.0) se for inteiro
func formatarResultado(num float64) string {
	if num == float64(int64(num)) {
		return fmt.Sprintf("%.0f", num)
	}
	return strconv.FormatFloat(num, 'f', -1, 64)
}

func parseExpressao(linha string) (float64, string, float64, error) {
	partes := strings.Fields(linha)
	if len(partes) == 3 {
		n1, err1 := strconv.ParseFloat(partes[0], 64)
		if err1 != nil {
			return 0, "", 0, fmt.Errorf("primeiro valor '%s' não é um número válido", partes[0])
		}
		op := partes[1]
		n2, err2 := strconv.ParseFloat(partes[2], 64)
		if err2 != nil {
			return 0, "", 0, fmt.Errorf("segundo valor '%s' não é um número válido", partes[2])
		}
		return n1, op, n2, nil
	}

	// Trata casos colados como "10+5" ou "2^3"
	operadores := []string{"+", "-", "*", "/", "%", "^", "x", "X"}
	for _, op := range operadores {
		idx := strings.Index(linha, op)
		if idx > 0 && idx < len(linha)-len(op) {
			p1 := strings.TrimSpace(linha[:idx])
			p2 := strings.TrimSpace(linha[idx+len(op):])

			n1, err1 := strconv.ParseFloat(p1, 64)
			n2, err2 := strconv.ParseFloat(p2, 64)
			if err1 == nil && err2 == nil {
				return n1, op, n2, nil
			}
		}
	}

	return 0, "", 0, fmt.Errorf("formato inválido. Use: <número> <operador> <número>")
}

func modoPassoAPasso(scanner *bufio.Scanner) {
	fmt.Print(CorAmarelo + "Digite o primeiro número: " + CorReset)
	if !scanner.Scan() {
		return
	}
	txt1 := strings.TrimSpace(scanner.Text())
	if txt1 == "sair" || txt1 == "q" {
		os.Exit(0)
	}
	n1, err := strconv.ParseFloat(txt1, 64)
	if err != nil {
		fmt.Printf("%s[Erro] '%s' não é um número válido.%s\n\n", CorVermelho, txt1, CorReset)
		return
	}

	fmt.Print(CorAmarelo + "Digite a operação (+, -, *, /, %, ^): " + CorReset)
	if !scanner.Scan() {
		return
	}
	op := strings.TrimSpace(scanner.Text())
	if op == "sair" || op == "q" {
		os.Exit(0)
	}

	fmt.Print(CorAmarelo + "Digite o segundo número: " + CorReset)
	if !scanner.Scan() {
		return
	}
	txt2 := strings.TrimSpace(scanner.Text())
	if txt2 == "sair" || txt2 == "q" {
		os.Exit(0)
	}
	n2, err := strconv.ParseFloat(txt2, 64)
	if err != nil {
		fmt.Printf("%s[Erro] '%s' não é um número válido.%s\n\n", CorVermelho, txt2, CorReset)
		return
	}

	executarCalculo(n1, op, n2)
}

func executarCalculo(n1 float64, op string, n2 float64) {
	res, err := Calcular(n1, op, n2)
	if err != nil {
		fmt.Printf("%s[Erro]%s %s\n\n", CorVermelho+CorNegrito, CorReset, err.Error())
		return
	}

	strN1 := formatarResultado(n1)
	strN2 := formatarResultado(n2)
	strRes := formatarResultado(res)

	fmt.Printf("%s✔ Resultado:%s %s %s %s = %s%s%s\n\n",
		CorVerde+CorNegrito, CorReset,
		strN1, op, strN2,
		CorVerde+CorNegrito, strRes, CorReset)
}

func main() {
	exibirCabecalho()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print(CorAzul + CorNegrito + "calc> " + CorReset)
		if !scanner.Scan() {
			break
		}

		entrada := strings.TrimSpace(scanner.Text())
		if entrada == "" {
			fmt.Println(CorAmarelo + "Entrando no modo passo a passo..." + CorReset)
			modoPassoAPasso(scanner)
			continue
		}

		switch strings.ToLower(entrada) {
		case "sair", "exit", "q", "quit":
			fmt.Println(CorCiano + "Obrigado por usar a calculadora! Até logo." + CorReset)
			return
		case "ajuda", "help", "h":
			exibirCabecalho()
			continue
		case "limpar", "clear", "cls":
			fmt.Print("\033[H\033[2J")
			exibirCabecalho()
			continue
		}

		n1, op, n2, err := parseExpressao(entrada)
		if err != nil {
			fmt.Printf("%s[Aviso]%s %s. Digite 'ajuda' para instruções.\n\n", CorAmarelo, CorReset, err.Error())
			continue
		}

		executarCalculo(n1, op, n2)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao ler entrada: %v\n", err)
	}
}
