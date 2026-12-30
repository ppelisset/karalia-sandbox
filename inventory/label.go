package inventory

import "errors"

// ErrNoName is returned by Label for an item without a name.
var ErrNoName = errors.New("this inventory item has no naem")

// Label returns the text shown for the item in the catalogue: its name.
func Label(it Item) (string, error) {
	if it.Name == "" {
		return "", ErrNoName
	}
	return it.Name, nil
}
