package navigation

import (
	"strings"

	"app/resources/views/components/ui/icon"

	"github.com/a-h/templ"
)

type Item struct {
	Label    string
	Route    string
	Match    []string
	Icon     func(...icon.Props) templ.Component
	Children []Item
}

type Group struct {
	Label string
	Items []Item
}

type Crumb struct {
	Label string
	Route string
}

type User struct {
	Name     string
	Email    string
	Initials string
}

func Initials(name string) string {
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return "?"
	}
	first := []rune(parts[0])
	if len(parts) == 1 {
		return strings.ToUpper(string(first[:1]))
	}
	last := []rune(parts[len(parts)-1])

	return strings.ToUpper(string([]rune{first[0], last[0]}))
}
