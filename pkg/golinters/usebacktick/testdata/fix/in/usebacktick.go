//golangcitest:args -Eusebacktick
//golangcitest:expected_exitcode 0
package testdata

import (
	"fmt"
	"strings"
)

func _() {
	message := "foo\"bar"

	if strings.Contains(message, "\\n") {
		fmt.Println("found")
	}

	_ = `foo"bar`
	_ = "foo\tbar"
	_ = "foo`bar\"baz"
	_ = "plain"
}
