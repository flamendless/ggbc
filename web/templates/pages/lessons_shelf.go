package pages

import "fmt"

func hasEmptyBookSpines(spines []BookSpine) bool {
	for _, s := range spines {
		if s.Count == 0 {
			return true
		}
	}
	return false
}

func emptyBookSpinesToggleLabel(spines []BookSpine) string {
	n := 0
	for _, s := range spines {
		if s.Count == 0 {
			n++
		}
	}
	return fmt.Sprintf("Show all %d books", len(spines))
}

func emptyBookSpinesHiddenCount(spines []BookSpine) int {
	n := 0
	for _, s := range spines {
		if s.Count == 0 {
			n++
		}
	}
	return n
}

func bookStackClass(spine BookSpine, activeBook string, index int) string {
	c := "book-stack book-stack--tone-" + fmt.Sprintf("%d", index%6)
	if spine.Value == activeBook {
		c += " book-stack--active"
	}
	if spine.Count == 0 {
		c += " book-stack--empty"
	}
	// Slight width variation for a natural stack look.
	c += " book-stack--inset-" + fmt.Sprintf("%d", index%4)
	return c
}