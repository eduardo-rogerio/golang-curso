package main

import "fmt"

func main() {
	name := "diego"
	var pointer *string

	// & obtém o endereço de memoria de uma variável
	// * acessa o valor armazenado no endereço de memória do ponteiro

	fmt.Println("endereço de memória das variaveis")
  fmt.Println("variável name:", &name)
	fmt.Println("variável pointer:", &pointer)

  // ponteiro é uma variavel que aramazena o endereço de memória de outra variável
  pointer = &name
  
  // veja que agora o valor de pointer é o endereço de memória da variável name
  fmt.Println("\nvalor da variável pointer:", pointer)
  fmt.Println("\nvalor da variável que o endereço de memória de pointer aponta:", *pointer)

  // alterando o valor da variavel name pelo ponteiro
  *pointer = "diego fernando" // dereferenciação
  fmt.Println("valor da variavel name alterado pelo ponteiro:", name)


}
