package usebacktick

import (
	"github.com/ccoveille/usebacktick/analyzer"

	"github.com/golangci/golangci-lint/v2/pkg/goanalysis"
)

func New() *goanalysis.Linter {
	return goanalysis.
		NewLinterFromAnalyzer(analyzer.New(nil)).
		WithLoadMode(goanalysis.LoadModeSyntax)
}
