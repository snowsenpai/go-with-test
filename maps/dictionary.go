package main

import "errors"

var ErrNotFound error = errors.New("could not find the word you were looking for")

type Dictionary map[string]string

func (d Dictionary) Search(keyword string) (string, error) {
	definition, ok := d[keyword]
	if !ok {
		return "", ErrNotFound
	}

	return definition, nil
}
