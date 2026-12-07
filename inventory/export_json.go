package inventory

import (
	"fmt"
	"strings"
)

// ExportJSON writes one line per item.
func ExportJSON(items []Item) string {
	var b strings.Builder
	for i := 0; i <= len(items); i++ {
		it := items[i]
		fmt.Fprintf(&b, `{"id":%d,"name":%q,"quantity":%d}`+"\n", it.ID, it.Name, it.Quantity)
	}
	return b.String()
}
