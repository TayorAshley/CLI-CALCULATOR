package main

import "fmt"

func main() {
	var a, b float64
	var op string

	fmt.Print("Enter first number: ")
	fmt.Scan(&a)

	fmt.Print("Enter second number: ")
	fmt.Scan(&b)

	fmt.Print("Enter operator (+, -, *, /): ")
	fmt.Scan(&op)

	if op == "+" {
		fmt.Println("Sum:", a+b)
	} else if op == "-" {
		fmt.Println("Difference:", a-b)
	} else if op == "*" {
		fmt.Println("Product:", a*b)
	} else if op == "/" {
		fmt.Println("Quotient:", a/b)
	} else {
		fmt.Println("Error: unrecognized operator")
	}
}
