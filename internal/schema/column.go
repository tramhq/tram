// Package schema defines the handoff between migrations and generation.
package schema

import (
	"cmp"
	"slices"
)

type Column struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	Nullable   bool   `json:"nullable"`
	PrimaryKey bool   `json:"primary_key,omitempty"`
	Default    string `json:"default,omitempty"`
	References string `json:"references,omitempty"`
}

// SortColumns puts id first and orders the rest by database name. Independent
// migrations can leave the same fields in different physical positions.
func SortColumns(columns []Column) {
	slices.SortFunc(columns, func(a, b Column) int {
		switch {
		case a.Name == b.Name:
			return 0
		case a.Name == "id":
			return -1
		case b.Name == "id":
			return 1
		default:
			return cmp.Compare(a.Name, b.Name)
		}
	})
}
