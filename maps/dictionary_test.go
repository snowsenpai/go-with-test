package main

import "testing"

func TestSearch(t *testing.T) {
	dictionary := Dictionary{"test": "this is just a test"}

	t.Run("known word", func(t *testing.T) {
		got, _ := dictionary.Search("test")
		want := "this is just a test"

		assertStrings(t, got, want)
	})
	t.Run("unknown word", func(t *testing.T) {
		_, got := dictionary.Search("blyat")
		if got == nil {
			t.Fatal("expected to get an error")
		}

		assertError(t, got, ErrNotFound)
	})
}

func TestAdd(t *testing.T) {
	t.Run("new word", func(t *testing.T) {
		dictionary := Dictionary{}
		keyword := "test"
		definition := "this is just a test"

		err := dictionary.Add(keyword, definition)

		assertError(t, err, nil)
		assertDefinition(t, dictionary, keyword, definition)
	})
	t.Run("existing word", func(t *testing.T) {
		keyword := "test"
		definition := "this is just a test"
		dictionary := Dictionary{keyword: definition}

		err := dictionary.Add(keyword, "new test")

		assertError(t, err, ErrWordExists)
		assertDefinition(t, dictionary, keyword, definition)
	})
}

func TestUpdate(t *testing.T) {
	t.Run("existing word", func(t *testing.T) {
		keyword := "test"
		definition := "this is just a test"
		dictionary := Dictionary{keyword: definition}
		newDefinition := "new test"

		err := dictionary.Update(keyword, newDefinition)

		assertError(t, err, nil)
		assertDefinition(t, dictionary, keyword, newDefinition)
	})
	t.Run("new word", func(t *testing.T) {
		keyword := "test"
		definition := "this is just a test"
		dictionary := Dictionary{}

		err := dictionary.Update(keyword, definition)

		assertError(t, err, ErrWordDoesNotExist)
	})
}

func TestDelete(t *testing.T) {
	t.Run("existing word", func(t *testing.T) {
		keyword := "test"
		dictionary := Dictionary{keyword: "test definition"}

		err := dictionary.Delete(keyword)
		assertError(t, err, nil)

		_, err = dictionary.Search(keyword)
		assertError(t, err, ErrNotFound)
	})
	t.Run("non-existing word", func(t *testing.T) {
		keyword := "impossible"
		dictionary := Dictionary{}

		err := dictionary.Delete(keyword)
		assertError(t, err, ErrWordDoesNotExist)
 	})
}

func assertStrings(t testing.TB, got, want string) {
	t.Helper()

	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func assertError(t testing.TB, got, want error) {
	t.Helper()

	if got != want {
		t.Errorf("got error %q want %q", got, want)
	}
}

func assertDefinition(t testing.TB, dictionary Dictionary, keyword, definition string) {
	t.Helper()

	got, err := dictionary.Search(keyword)
	if err != nil {
		t.Fatal("should find added word:", err)
	}
	assertStrings(t, got, definition)
}
