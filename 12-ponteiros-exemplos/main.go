
package main

import "fmt"

func main() {
  age := 25
  fmt.Println("endereço de memória de age:", &age)
  
  ShowAge(age)
  fmt.Println("valor da variavel age depois de passar pela primeira função:", age)
  
  // passagem por referência
  SetAge(&age)
  fmt.Println("valor da variavel age depois de passar pela segunda função:", age)
}

// passagem por valor, a função recebe uma cópia da variável original
func ShowAge(age int) {
  // repare que os valores dos endereços de memória são diferentes
  fmt.Println("endereço de memória de age dentro da função:", &age)

  // alterar o valor da variável dentro da função não altera a variável original fora dela
  age = 31
}

// agora a função recebe o endereço de memória da variável original.
func SetAge(age *int) {
  // agora os endereços de memórias são iguais
  fmt.Println("endereço de memória de age dentro da função:", age)

  // alterar o valor da variável dentro da função altera a variável original fora dela
  *age = 31
}
