package main

func Sum(numbers []int) int {
	var sum int
	for number := range numbers {
		sum += number
	}
	return sum
}
