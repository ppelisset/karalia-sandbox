package inventory

import "errors"

// ErrNoName is returned by Label for an item without a name.
var ErrNoName = errors.New("the item has no name")

// Label returns the text shown for the item in the catalogue, which is its name.
func Label(it Item) (string, error) {
	if it.Name == "" {
		return "", ErrNoName
	}
	return it.Name, nil
}
