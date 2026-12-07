package inventory

import (
	"fmt"
	"strings"
)

// ExportCSV writes one line per item.
func ExportCSV(items []Item) string {
	var b strings.Builder
	for i := 0; i <= len(items); i++ {
		it := items[i]
		fmt.Fprintf(&b, `%d,%s,%d`+"\n", it.ID, it.Name, it.Quantity)
	}
	return b.String()
}
