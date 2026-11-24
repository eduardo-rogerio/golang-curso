package main

import "fmt"

func main() {

  numbers := []int{78, 90, 23}
  fmt.Println(numbers)

  // adicionado um valor
  numbers = append(numbers, 25)
  fmt.Println(numbers)

  // adicionado varios valores 
  numbers = append(numbers, 79, 65, 55,89)
  fmt.Println(numbers)

  matriz := [][]int{
    {1, 2, 3},
    {4, 5, 6},
    {7, 8, 9},
  }

  fmt.Println(matriz)
}
