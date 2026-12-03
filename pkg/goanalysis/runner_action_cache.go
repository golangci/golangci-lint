package goanalysis

import (
	"errors"
	"fmt"
	"io"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/objectpath"

	"github.com/golangci/golangci-lint/v2/internal/cache"
)

type Fact struct {
	Path string // non-empty only for object facts
	Fact analysis.Fact
}

func (act *action) loadActionCachedFacts(reload bool) bool {
	if reload {
		if !act.loadCachedFactsOk {
			return act.loadCachedFactsOk
		}
	} else if act.loadCachedFactsDone { // can't be set in parallel
		return act.loadCachedFactsOk
	}

	act.loadCachedFactsOk = act.loadCacheFacts(reload)
	act.loadCachedFactsDone = true

	return act.loadCachedFactsOk
}

func (act *action) loadCacheFacts(reset bool) bool {
	if act.isInitialPkg {
		return true // load cached facts only for non-initial packages
	}

	if len(act.Analyzer.FactTypes) == 0 {
		return true // no need to load facts
	}

	if reset {
		act.objectFacts = make(map[objectFactKey]analysis.Fact)
		act.packageFacts = make(map[packageFactKey]analysis.Fact)
	}

	// The cache only stores the facts a package produces about its own objects.
	// The facts about the dependencies are read from the actions of the dependencies (see runner_facts.go).
	return act.loadPersistedFacts()
}

func (act *action) persistFactsToCache() error {
	analyzer := act.Analyzer

	if len(analyzer.FactTypes) == 0 {
		return nil
	}

	// Persist only the facts this package produces about its own objects.
	// An action only holds facts about its own package (see runner_facts.go),
	// the checks below are a safeguard: the facts about other packages must not be persisted,
	// doing so duplicates them in every cache entry along the import graph and makes the cache grow quadratically.

	var facts []Fact

	for key, fact := range act.packageFacts {
		if key.pkg != act.Package.Types {
			// The fact is inherited from another package.
			continue
		}

		facts = append(facts, Fact{
			Path: "",
			Fact: fact,
		})
	}

	for key, fact := range act.objectFacts {
		obj := key.obj

		if obj.Pkg() != act.Package.Types {
			// The fact is inherited from another package.
			continue
		}

		path, err := objectpath.For(obj)
		if err != nil {
			// The object is not globally addressable
			continue
		}

		facts = append(facts, Fact{
			Path: string(path),
			Fact: fact,
		})
	}

	if isFactsCacheDebug {
		factsCacheDebugf("Caching %d facts for package %q and analyzer %s", len(facts), act.Package.Name, act.Analyzer.Name)
	}

	return act.runner.pkgCache.Put(act.Package, cache.HashModeNeedAllDeps, factCacheKey(analyzer), facts)
}

func (act *action) loadPersistedFacts() bool {
	var facts []Fact

	err := act.runner.pkgCache.Get(act.Package, cache.HashModeNeedAllDeps, factCacheKey(act.Analyzer), &facts)
	if err != nil {
		if !errors.Is(err, cache.ErrMissing) && !errors.Is(err, io.EOF) {
			act.runner.log.Warnf("Failed to get persisted facts: %s", err)
		}

		if isFactsCacheDebug {
			factsCacheDebugf("No cached facts for package %q and analyzer %s", act.Package.Name, act.Analyzer.Name)
		}

		return false
	}

	if isFactsCacheDebug {
		factsCacheDebugf("Loaded %d cached facts for package %q and analyzer %s", len(facts), act.Package.Name, act.Analyzer.Name)
	}

	for _, f := range facts {
		if f.Path == "" { // this is a package fact
			key := packageFactKey{pkg: act.Package.Types, typ: act.factType(f.Fact)}
			act.packageFacts[key] = f.Fact
			continue
		}

		obj, err := objectpath.Object(act.Package.Types, objectpath.Path(f.Path))
		if err != nil {
			// Be lenient about these errors.
			// For example, when analyzing io/ioutil from source,
			// we may get a fact for methods on the devNull type,
			// and objectpath will happily create a path for them.
			// However,
			// when we later load io/ioutil from export data,
			// the path no longer resolves.
			//
			// If an exported type embeds the unexported type,
			// then (part of) the unexported type will become part of the type information and our path will resolve again.
			continue
		}
		factKey := objectFactKey{obj, act.factType(f.Fact)}
		act.objectFacts[factKey] = f.Fact
	}

	return true
}

func factCacheKey(a *analysis.Analyzer) string {
	return fmt.Sprintf("%s/facts", a.Name)
}
