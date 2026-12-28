package main

import "fmt"

type Greeter struct {
    Name string
}

func (g Greeter) Hello() string {
    return fmt.Sprintf("Hello, %s", g.Name)
}

func main() {
    fmt.Println(Greeter{Name: "developer"}.Hello())
}
