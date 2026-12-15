package main

import (
	"fmt"

	"example.com/blog/app/models/press"
)

func main() {
	for _, title := range []string{"Go", " 雨🌲 ", "Run"} {
		result := press.Problem(title, "Story")
		if result == "" {
			result = "ready"
		}
		fmt.Printf("%s: %s\n", title, result)
	}
}
