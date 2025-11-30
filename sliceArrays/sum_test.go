package main

import (
	"fmt"
	"testing"
)

func ExampleSum() {
	result := Sum([]int{1,2,3,4,5})
	fmt.Println(result)
	// Output: 15
}

func TestSum(t *testing.T) {
	t.Run("sum collection of any size", func(t *testing.T) {
		numbers := []int{3,4,5}

		got := Sum(numbers)
		want := 12

		if got != want {
			t.Errorf("got %d want %d given, %v", got, want, numbers)
		}
	})
}
