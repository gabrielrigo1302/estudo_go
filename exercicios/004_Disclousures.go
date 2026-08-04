package main

import (
	"fmt"
)

func fibonacci() func() int {
	numeroFibonacciAnterior, numeroFibonacci := 0, 1

	return func() int {
		resultado := numeroFibonacciAnterior
		numeroFibonacciAnterior, numeroFibonacci = numeroFibonacci, numeroFibonacci+numeroFibonacciAnterior

		return resultado
	}
}

func disclousureExercicios() {
	funcaoFibonacci := fibonacci()

	for indice := 0; indice < 10; indice++ {
		fmt.Printf("O %do número: %d\n", indice+1, funcaoFibonacci())
	}
}
