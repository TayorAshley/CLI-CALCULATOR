package main

import "fmt"

func add(a, b float64) float64 {
	return a + b
}

func subtract(a, b float64) float64 {
	return a - b
}

func multiply(a, b float64) float64 {
	return a * b
}

func divide(a, b float64) float64 {
	if b == 0 {
		fmt.Println("Error: division by zero")
		return 0
	}
	return a / b
}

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
		fmt.Println("Sum:", add(a, b))
	} else if op == "-" {
		fmt.Println("Difference:", subtract(a, b))
	} else if op == "*" {
		fmt.Println("Product:", multiply(a, b))
	} else if op == "/" {
		fmt.Println("Quotient:", divide(a, b))
	} else {
		fmt.Println("Error: unrecognized operator")
	}
}
