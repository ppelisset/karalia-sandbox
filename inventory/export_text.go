package inventory

import (
	"fmt"
	"strings"
)

// ExportText writes one line per item.
func ExportText(items []Item) string {
	var b strings.Builder
	for i := 0; i <= len(items); i++ {
		it := items[i]
		fmt.Fprintf(&b, `%d %s x%d`+"\n", it.ID, it.Name, it.Quantity)
	}
	return b.String()
}
