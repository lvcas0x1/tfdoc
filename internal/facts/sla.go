package facts

import (
	"github.com/lvcas0x1/tfdoc/internal/config"
)

// SLA chapter fact names (sections.yaml requires them in the sla chapter).
const (
	SLAChapter     = "sla"
	FactPublished  = "published"
	FactCommitment = "commitment"
	FactUptime     = "uptime_percent"
	slaOrigin      = "sla_catalog"
)

type tri int

const (
	triFalse tri = iota
	triTrue
	triUnknown
)

// ApplySLA selects the applicable commitments of each service from the
// catalog and writes them as facts in the sla chapter (design D16).
func ApplySLA(services map[string]*Service, catalog *config.SLACatalog) {
	if catalog == nil {
		return
	}
	for _, entry := range catalog.Services {
		svc, ok := services[entry.Service]
		if !ok {
			continue
		}
		facts := map[string]config.Fact{}
		published := entry.Published == nil || *entry.Published
		if !published {
			facts[FactPublished] = config.Fact{Value: false, Origin: slaOrigin, Source: entry.SourceURL}
			svc.Chapters[SLAChapter] = facts
			continue
		}
		facts[FactPublished] = config.Fact{Value: true, Origin: slaOrigin, Source: entry.Commitments[0].SourceURL}
		if entry.Select == "all" {
			for _, c := range entry.Commitments {
				suffix := "__" + sanitize(c.Name)
				switch holds(svc.Chapters, c.When) {
				case triTrue:
					addCommitment(facts, suffix, c, false)
				case triUnknown:
					addCommitment(facts, suffix, c, true)
				}
			}
		} else {
			for _, c := range entry.Commitments {
				r := holds(svc.Chapters, c.When)
				if r == triFalse {
					continue
				}
				addCommitment(facts, "", c, r == triUnknown)
				break
			}
		}
		svc.Chapters[SLAChapter] = facts
	}
}

func addCommitment(facts map[string]config.Fact, suffix string, c config.Commitment, unknown bool) {
	name := config.Fact{Value: c.Name, Origin: slaOrigin, Source: c.SourceURL}
	uptime := config.Fact{Value: c.UptimePercent, Origin: slaOrigin, Source: c.SourceURL}
	if unknown {
		name = config.Fact{Status: "unknown", Origin: slaOrigin, Source: c.SourceURL}
		uptime = config.Fact{Status: "unknown", Origin: slaOrigin, Source: c.SourceURL}
	}
	facts[FactCommitment+suffix] = name
	facts[FactUptime+suffix] = uptime
}

// holds evaluates all conditions; unknown when a condition depends on an
// unknown fact and no condition is false.
func holds(chapters map[string]map[string]config.Fact, when []config.Condition) tri {
	result := triTrue
	for _, c := range when {
		switch condition(chapters, c) {
		case triFalse:
			return triFalse
		case triUnknown:
			result = triUnknown
		}
	}
	return result
}

// condition is true when any matching fact satisfies it, unknown when none
// does but some matching fact is unknown.
func condition(chapters map[string]map[string]config.Fact, c config.Condition) tri {
	facts := matching(chapters, c.Fact)
	sawUnknown := false
	for _, f := range facts {
		if f.Status == "unknown" || f.Sensitive {
			sawUnknown = true
			continue
		}
		if compare(f.Value, c.Op, c.Value) {
			return triTrue
		}
	}
	if sawUnknown {
		return triUnknown
	}
	return triFalse
}

func compare(v any, op string, want any) bool {
	switch op {
	case "exists":
		return v != nil
	case "eq":
		return equalValues(v, want)
	case "ne":
		return !equalValues(v, want)
	case "in":
		list, ok := want.([]any)
		if !ok {
			return false
		}
		for _, w := range list {
			if equalValues(v, w) {
				return true
			}
		}
		return false
	}
	a, ok1 := toFloat(v)
	b, ok2 := toFloat(want)
	if !ok1 || !ok2 {
		return false
	}
	switch op {
	case "gt":
		return a > b
	case "gte":
		return a >= b
	case "lt":
		return a < b
	case "lte":
		return a <= b
	}
	return false
}
