package main

func Sum(numbers []int) int {
	var sum int
	for _, number := range numbers {
		sum += number
	}
	return sum
}

func SumAll(numberCollections ...[]int) []int {
	var collectionSums []int

	for _, numbers := range numberCollections {
		collectionSums = append(collectionSums, Sum(numbers))
	}

	return collectionSums
}
