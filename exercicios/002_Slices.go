package main

import (
	"fmt"
)

func gerarElementos(x, y int) uint8 {
	resposta := uint8((x + y) / 2)

	return resposta
}

func Pic(dx, dy int) [][]uint8 {
	foto := make([][]uint8, dy)

	for indiceY := 0; indiceY < dy; indiceY++ {
		linha := make([]uint8, dx)

		for indiceX := 0; indiceX < dx; indiceX++ {
			linha[indiceX] = gerarElementos(indiceX, indiceY)
		}

		foto[indiceY] = linha
	}

	return foto
}

func exibirSlice(slice [][]uint8) {

	for indiceY := 0; indiceY < len(slice); indiceY++ {
		linha := slice[indiceY]

		for indiceX := 0; indiceX < len(linha); indiceX++ {
			fmt.Print(" ", linha[indiceX])

			if indiceX == len(linha)-1 {
				fmt.Println()
			}
		}
	}
}

func slicesExercicio() {
	imagemGerada := Pic(9, 9)

	exibirSlice(imagemGerada)
}
