package main

import (
	"fmt"
	"reflect"
	"slices"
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

func TestSumAll(t *testing.T) {
	got := SumAll([]int{1,2,3}, []int{8,1})
	want := []int{6,9}

	if !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestSumAllTails(t *testing.T) {
	checkSums := func(t testing.TB, got, want []int) {
		t.Helper()
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v want %v", got, want)
		}
	}
	t.Run("sum up all elements excluding the first element", func(t *testing.T) {
		got := SumAllTails([]int{2,3,4}, []int{5,6})
		want := []int{7, 6}

		checkSums(t, got, want)
	})
	t.Run("safely sum empty slices", func(t *testing.T) {
		got := SumAllTails([]int{}, []int{5,6,9})
		want := []int{0, 15}

		checkSums(t, got, want)
	})
}
