package errname

import (
	"github.com/Antonboom/errname/pkg/analyzer"

	"github.com/golangci/golangci-lint/v2/pkg/config"
	"github.com/golangci/golangci-lint/v2/pkg/goanalysis"
)

func New(settings *config.ErrnameSettings) *goanalysis.Linter {
	var cfg map[string]any

	if settings != nil {
		cfg = map[string]any{
			"include-local-errors": settings.IncludeLocalErrors,
		}
		if settings.LocalErrorsPattern != "" {
			cfg["local-errors-pattern"] = settings.LocalErrorsPattern
		}
	}

	return goanalysis.
		NewLinterFromAnalyzer(analyzer.New()).
		WithConfig(cfg).
		WithLoadMode(goanalysis.LoadModeTypesInfo)
}
