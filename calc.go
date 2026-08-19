package main

import (
	"errors"
	"math"
)

var (
	ErrDivisaoPorZero   = errors.New("erro: divisão por zero não é permitida")
	ErrOperadorInvalido = errors.New("erro: operador matemático inválido")
)

// Somar realiza a adição entre dois números.
func Somar(a, b float64) float64 {
	return a + b
}

// Subtrair realiza a subtração entre dois números.
func Subtrair(a, b float64) float64 {
	return a - b
}

// Multiplicar realiza a multiplicação entre dois números.
func Multiplicar(a, b float64) float64 {
	return a * b
}

// Dividir realiza a divisão entre dois números com validação de divisor zero.
func Dividir(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivisaoPorZero
	}
	return a / b, nil
}

// Modulo calcula o resto da divisão inteira/decimal entre a e b.
func Modulo(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivisaoPorZero
	}
	return math.Mod(a, b), nil
}

// Potencia calcula a base elevada ao expoente.
func Potencia(base, expoente float64) float64 {
	return math.Pow(base, expoente)
}

// Calcular executa a operação baseada no símbolo do operador fornecido.
func Calcular(a float64, op string, b float64) (float64, error) {
	switch op {
	case "+":
		return Somar(a, b), nil
	case "-":
		return Subtrair(a, b), nil
	case "*", "x", "X":
		return Multiplicar(a, b), nil
	case "/":
		return Dividir(a, b)
	case "%":
		return Modulo(a, b)
	case "^":
		return Potencia(a, b), nil
	default:
		return 0, ErrOperadorInvalido
	}
}
