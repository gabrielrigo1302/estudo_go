package main

import (
	"fmt"
	"math"
)

func calcularRaizQuadradaMath(x float64) float64 {
	return math.Sqrt(x)
}

func calcularRaizQuadrada(x float64) (float64, int) {
	resposta := 1.0
	indice := 0

	for ; indice < 10; indice++ {
		resposta -= (resposta*resposta - x) / (2 * resposta)

		fmt.Print("Resposta para índice ", indice)
		fmt.Println(" = ", resposta)

		if resposta*resposta == x {
			return resposta, indice
		}
	}

	return resposta, indice
}

func loopsAndFunctions() {
	const x = 400.0

	var respostaRaizQuadradaMath = calcularRaizQuadradaMath(x)
	var respostaRaizQuadrada, tentativas = calcularRaizQuadrada(x)

	fmt.Println("Resposta da função math.Sqrt = ", respostaRaizQuadradaMath)
	fmt.Println("Resposta da função criada    = ", respostaRaizQuadrada)
	fmt.Println("Quantidade de tentativas     = ", tentativas)
}
