package main

import (
	"errors"
	"math"
	"testing"
)

func TestOperacoesBasicas(t *testing.T) {
	tests := []struct {
		name     string
		a        float64
		op       string
		b        float64
		expected float64
		hasError bool
		errType  error
	}{
		// Adição
		{name: "Soma de inteiros", a: 5, op: "+", b: 3, expected: 8, hasError: false},
		{name: "Soma com negativos", a: -5, op: "+", b: 3, expected: -2, hasError: false},
		{name: "Soma com decimais", a: 2.5, op: "+", b: 4.1, expected: 6.6, hasError: false},

		// Subtração
		{name: "Subtração simples", a: 10, op: "-", b: 4, expected: 6, hasError: false},
		{name: "Subtração com resultado negativo", a: 4, op: "-", b: 10, expected: -6, hasError: false},

		// Multiplicação
		{name: "Multiplicação simples", a: 6, op: "*", b: 7, expected: 42, hasError: false},
		{name: "Multiplicação com operador 'x'", a: 3, op: "x", b: 5, expected: 15, hasError: false},
		{name: "Multiplicação por zero", a: 10, op: "*", b: 0, expected: 0, hasError: false},

		// Divisão
		{name: "Divisão exata", a: 20, op: "/", b: 4, expected: 5, hasError: false},
		{name: "Divisão com resultado decimal", a: 7, op: "/", b: 2, expected: 3.5, hasError: false},
		{name: "Divisão por zero", a: 10, op: "/", b: 0, expected: 0, hasError: true, errType: ErrDivisaoPorZero},

		// Módulo
		{name: "Módulo resto positivo", a: 10, op: "%", b: 3, expected: 1, hasError: false},
		{name: "Módulo por zero", a: 10, op: "%", b: 0, expected: 0, hasError: true, errType: ErrDivisaoPorZero},

		// Potenciação
		{name: "Potência simples", a: 2, op: "^", b: 3, expected: 8, hasError: false},
		{name: "Potência expoente 0", a: 5, op: "^", b: 0, expected: 1, hasError: false},
		{name: "Potência expoente negativo", a: 2, op: "^", b: -1, expected: 0.5, hasError: false},

		// Operador inválido
		{name: "Operador desconhecido", a: 10, op: "&", b: 2, expected: 0, hasError: true, errType: ErrOperadorInvalido},
	}

	const tolerance = 1e-9

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := Calcular(tt.a, tt.op, tt.b)

			if tt.hasError {
				if err == nil {
					t.Fatalf("esperava erro mas obteve nil")
				}
				if tt.errType != nil && !errors.Is(err, tt.errType) {
					t.Errorf("esperava erro %v, mas obteve %v", tt.errType, err)
				}
			} else {
				if err != nil {
					t.Fatalf("não esperava erro, mas obteve: %v", err)
				}
				if math.Abs(res-tt.expected) > tolerance {
					t.Errorf("Calcular(%v, %q, %v) = %v; esperado %v", tt.a, tt.op, tt.b, res, tt.expected)
				}
			}
		})
	}
}
