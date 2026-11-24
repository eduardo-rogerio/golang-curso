package main

import "fmt"

func main() {

  // forma basica
  var number [5]int
  number[0] = 23
  fmt.Println(number)

  // sem declarar a capacidade
  days := [7]string{"segunda", "terça", "quarta", "quinta", "sexta", "sábado", "domingo"}
  fmt.Println(days)
}
