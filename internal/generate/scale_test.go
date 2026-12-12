package generate

import (
	"fmt"
	"strings"
	"testing"
)

// Each resource adds three ordinary endpoints. Include parsing the Go
// declaration so the cost of conflict checks is visible in context.
func BenchmarkReadRoutesScale(b *testing.B) {
	for _, size := range []int{20, 200, 1000, 3000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			var s strings.Builder
			s.WriteString("package config\nimport \"github.com/tramhq/tram/route\"\nvar Routes = route.Map{\n")
			for i := 0; i < size; i++ {
				fmt.Fprintf(&s, "{Name:\"item%04ds\", Only:route.Index|route.Show|route.Create},\n", i)
			}
			s.WriteString("}\n")
			src := []byte(s.String())
			for b.Loop() {
				if r, err := readRoutes(src); err != nil || len(r) != size {
					b.Fatalf("read %d of %d resources, error %v", len(r), size, err)
				}
			}
		})
	}
}
