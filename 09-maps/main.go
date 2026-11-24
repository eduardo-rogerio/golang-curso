package main

import "fmt"

func main() {
	var person map[string]int
	person = make(map[string]int)
	person["diego"] = 28
	fmt.Println(person["diego"])

	// quando o map é acessado por chaves ele retorna um valor booleano como segunda variavel
	// indicando se a chave existe no map ou não

	_, exists := person["dfada"]

	if !exists {
		fmt.Println("o valor não existe")
	}

	// declaração e inicialização com valores
    	idade := map[string]int{
		"diego": 29,
		"maria": 27,
	}

	fmt.Println(idade)
}
