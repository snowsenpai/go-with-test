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

func SumAllTails(numberCollections ...[]int) []int {
	var sumOfTails []int

	for _, numbers := range numberCollections {
		if len(numbers) == 0 {
			sumOfTails = append(sumOfTails, 0)
		} else {
			tails := numbers[1:]
			sumOfTails = append(sumOfTails, Sum(tails))
		}
	}
	return sumOfTails
}
