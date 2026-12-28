package inventory

import "fmt"

// Label returns the text printed on the shelf of the item.
func (it Item) Label() string { return fmt.Sprintf("%s (%d)", it.Name, it.Quantity) }
