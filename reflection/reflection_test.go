package main

import (
	"reflect"
	"testing"
)

func TestWalk(t *testing.T) {
	cases := []struct {
		Name          string
		Input         any
		ExpectedCalls []string
	}{
		{
			"struct with one string field",
			struct {
				Name string
			}{"Chris"},
			[]string{"Chris"},
		},
		{
			"struct with two string field",
			struct {
				Name string
				City string
			}{"Chris", "Uyo"},
			[]string{"Chris", "Uyo"},
		},
		{
			"struct with non string field",
			struct {
				Name string
				Age  int
			}{"Chris", 44},
			[]string{"Chris"},
		},
		{
			"nested fields",
			Person{
				"Chris",
				Profile{44, "Uyo"},
			},
			[]string{"Chris", "Uyo"},
		},
		{
			"pointers to things",
			&Person{
				"Chris",
				Profile{44, "Uyo"},
			},
			[]string{"Chris", "Uyo"},
		},
		{
			"slices",
			[]Profile{
				{33, "Ibadan"},
				{44, "Uyo"},
			},
			[]string{"Ibadan", "Uyo"},
		},
		{
			"arrays",
			[3]Profile{
				{33, "Ibadan"},
				{44, "Uyo"},
				{21, "Akure"},
			},
			[]string{"Ibadan", "Uyo", "Akure"},
		},
	}

	for _, test := range cases {
		t.Run(test.Name, func(t *testing.T) {
			var got []string
			walk(test.Input, func(input string) {
				got = append(got, input)
			})

			if !reflect.DeepEqual(got, test.ExpectedCalls) {
				t.Errorf("got %v, want %v", got, test.ExpectedCalls)
			}
		})
	}
	t.Run("with maps", func(t *testing.T) {
		aMap := map[string]string{
			"Dog": "Woof",
			"Cat": "Meow",
		}

		var got []string
		walk(aMap, func(input string) {
			got = append(got, input)
		})

		assertContains(t, got, "Woof")
		assertContains(t, got, "Meow")
	})
	t.Run("with channels", func(t *testing.T) {
		aChannel := make(chan Profile)

		go func() {
			aChannel <- Profile{32, "Merlin"}
			aChannel <- Profile{34, "Sarah"}
			close(aChannel)
		}()

		var got []string
		want := []string{"Merlin", "Sarah"}

		walk(aChannel, func(input string) {
			got = append(got, input)
		})
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
	t.Run("with functions", func(t *testing.T) {
		aFunction := func() (Profile, Profile) {
			return Profile{32, "Merlin"}, Profile{34, "Sarah"}
		}

		var got []string
		want := []string{"Merlin", "Sarah"}

		walk(aFunction, func(input string) {
			got = append(got, input)
		})

		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
}

type Person struct {
	Name    string
	Profile Profile
}

type Profile struct {
	Age  int
	City string
}

func assertContains(t testing.TB, haystack []string, needle string) {
	t.Helper()
	contains := false
	for _, x := range haystack {
		if x == needle {
			contains = true
		}
	}
	if !contains {
		t.Errorf("expected %v to contain %q but it didn't", haystack, needle)
	}
}
