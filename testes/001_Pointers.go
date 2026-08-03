package main

import (
	"fmt"
)

func testes_pointers() {
	numeroQualquer := 1
	fmt.Println("Número qualquer: ", numeroQualquer)
	fmt.Println("Endereço de meméria do Número qualquer: ", &numeroQualquer)

	var ponteiroDeInteiro *int
	fmt.Println("Ponteiro Vazio: ", ponteiroDeInteiro)
	//fmt.Println("Valor do Ponteiro Vazio: ", *ponteiroVazio) -> Causa erro ao tentar ler o valor de uma memória que não existe
	//Salvar endereço de memória de numeroQualquer em ponteiroDeInteiro
	ponteiroDeInteiro = &numeroQualquer
	fmt.Println("Número qualquer acessado através da memória: ", *ponteiroDeInteiro)

	*ponteiroDeInteiro = 2
	fmt.Println("Valor de Número qualquer alterado através do ponteiro: ", numeroQualquer)
}
