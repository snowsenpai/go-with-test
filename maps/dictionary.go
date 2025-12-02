package main

const (
	ErrNotFound   = DictionaryErr("could not find the word you were looking for")
	ErrWordExists = DictionaryErr("cannot add word because it already exists")
	ErrWordDoesNotExist = DictionaryErr("cannot perform operation on word because it does not exist")
)

type DictionaryErr string

func (e DictionaryErr) Error() string {
	return string(e)
}

type Dictionary map[string]string

func (d Dictionary) Search(keyword string) (string, error) {
	definition, ok := d[keyword]
	if !ok {
		return "", ErrNotFound
	}

	return definition, nil
}

func (d Dictionary) Add(keyword, definition string) error {
	_, err := d.Search(keyword)

	switch err {
	case ErrNotFound:
		d[keyword] = definition
	case nil:
		return ErrWordExists
	default:
		return err
	}
	return nil
}

func (d Dictionary) Update(keyword, newDefinition string) error {
	_, err := d.Search(keyword)

	switch err {
	case ErrNotFound:
		return ErrWordDoesNotExist
	case nil:
		d[keyword] = newDefinition
	default:
		return err
	}
	return nil
}

func (d Dictionary) Delete(keyword string) error {
	_, err := d.Search(keyword)

	switch err {
	case ErrNotFound:
		return ErrWordDoesNotExist
	case nil:
		delete(d, keyword)
	default:
		return err
	}
	return nil
}