
package main

import "fmt"

type Person struct {
  Name string
  Age int
  Email string
  Address Address
}

type Address struct {
  Street string
  City string
  Zip string
}

func (p Person) Greet() string {
  return "Hello, my name is " + p.Name
}

func main() {
  p := Person{
    Name: "Paulo",
    Age: 44,
    Email: "paulo@gmail.com",
    Address: Address{
      Street: "Rua Potirendaba",
      City: "São José do Rio Preto",
      Zip: "15170-000",
    },
  }

  fmt.Println("name: ", p.Name)
  fmt.Println("idade: ", p.Age)
  fmt.Println("email: ", p.Email)
  fmt.Println("cidade: ", p.Address.City)
  fmt.Println(p.Greet())
}
