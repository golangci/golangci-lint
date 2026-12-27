//golangcitest:args -Eusebacktick
package testdata

import (
	"fmt"
	"strings"
)

func _() {
	message := "foo\"bar" // want "use raw string literal"

	if strings.Contains(message, "\\n") { // want "use raw string literal"
		fmt.Println("found")
	}

	_ = `foo"bar`
	_ = "foo\tbar"
	_ = "foo`bar\"baz"
	_ = "plain"
}
