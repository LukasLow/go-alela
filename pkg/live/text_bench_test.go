package live

import (
	"fmt"
	"strings"
	"testing"
)

// Mirror the generated product loop with a reused page buffer, excluding HTTP.
func BenchmarkDynamicSSR(b *testing.B) {
	for _, tc := range []struct{ name, extra string }{
		{"Clean", ""},
		{"Sparse", " <&"},
		{"Dense", strings.Repeat(`<&>"'`, 4)},
		{"LongClean", strings.Repeat("π", 128)},
		{"LongSparse", strings.Repeat("π", 128) + "&"},
		{"LongDense", strings.Repeat(`<&>"'`, 52)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var rows [100]struct{ name, price string }
			for i := range rows {
				rows[i].name = fmt.Sprintf("Product %d%s", i, tc.extra)
				rows[i].price = fmt.Sprintf("%d.00 €", i%9+1)
			}
			var d document
			b.ReportAllocs()
			for b.Loop() {
				d.Reset()
				for _, row := range rows {
					if err := WriteString(&d, "<article><h2>"); err != nil {
						b.Fatal(err)
					}
					if err := WriteText(&d, row.name); err != nil {
						b.Fatal(err)
					}
					if err := WriteString(&d, "</h2><p>"); err != nil {
						b.Fatal(err)
					}
					if err := WriteText(&d, row.price); err != nil {
						b.Fatal(err)
					}
					if err := WriteString(&d, "</p></article>"); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}
