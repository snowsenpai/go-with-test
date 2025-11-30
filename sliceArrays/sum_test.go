package main

import (
	"fmt"
	"testing"
)

func ExampleSum() {
	result := Sum([5]int{1,2,3,4,5})
	fmt.Println(result)
	// Output: 15
}

func TestSum(t *testing.T) {
	numbers := [5]int{1, 2, 3, 4, 5}

	got := Sum(numbers)
	want := 15

	if got != want {
		t.Errorf("got %d want %d given, %v", got, want, numbers)
	}
}
