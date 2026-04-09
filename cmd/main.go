package main

import (
	"fmt"
	"practicum/sprint4/internal/calc"
)

func main() {
	fmt.Println("2 + 2 =", calc.Add(2, 2))
	fmt.Println("3 + 3 =", calc.Add(3, 3))
	fmt.Println("4 + 4 =", calc.Add(4, 4))
	fmt.Println("Finish")
}
