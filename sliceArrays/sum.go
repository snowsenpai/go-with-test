package main

// import "fmt"

func Sum(numbers [5]int) int {
	var sum int
	for _, number := range numbers {
		//? the println below causes ExampleSum to fail
		// fmt.Println(number)
		sum += number
	}
	return sum
}
