package main

import "fmt"

func main() {
	a := 10
	fmt.Println(a)

	marks := 30

	if marks > 30 {
		fmt.Println("You pass in exam")
	} else if marks < 30 {
		fmt.Println("You fail in the exam")
	} else {
		fmt.Println("You will fail")
	}

	res := 30

	switch {
	case res > 30:
		fmt.Println("Your resul is",res)
	case res < 30:
		fmt.Println("Your result is",res)
	default:
		fmt.Println("Your result",res)
	}
}
