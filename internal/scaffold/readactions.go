package scaffold

import (
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v4"
)

// presetIAM is a preset's iam.yaml: the read-only actions the provider
// calls when it refreshes the preset's resources (design D14).
type presetIAM struct {
	Actions []string `yaml:"actions"`
}

var actionPattern = regexp.MustCompile(`^[a-z0-9-]+:[A-Z][A-Za-z0-9]+$`)

// readVerbs are the action name prefixes accepted as read-only.
var readVerbs = []string{"Describe", "Get", "List", "BatchGet", "BatchDescribe", "Search", "Lookup"}

// dataReads are read actions that return customer data or secrets rather
// than configuration. The drift and plan roles must never hold them.
var dataReads = map[string]bool{
	"s3:GetObject":                  true,
	"s3:GetObjectVersion":           true,
	"secretsmanager:GetSecretValue": true,
	"ssm:GetParameter":              true,
	"ssm:GetParameters":             true,
	"ssm:GetParametersByPath":       true,
	"athena:GetQueryResults":        true,
	"glue:GetTableData":             true,
	"dynamodb:GetItem":              true,
	"dynamodb:BatchGetItem":         true,
	"kms:Decrypt":                   true,
	"logs:GetLogEvents":             true,
}

// validAction reports why action is not an acceptable read-only action.
func validAction(action string) error {
	if !actionPattern.MatchString(action) {
		return fmt.Errorf("%q is not service:Action", action)
	}
	if dataReads[action] {
		return fmt.Errorf("%s reads data, not configuration", action)
	}
	name := action[strings.Index(action, ":")+1:]
	for _, v := range readVerbs {
		if strings.HasPrefix(name, v) {
			return nil
		}
	}
	return fmt.Errorf("%s is not a read action (%s)", action, strings.Join(readVerbs, ", "))
}

// PresetActions returns the sorted, de-duplicated read-only actions of the
// given presets. Presets without iam.yaml contribute nothing.
func PresetActions(fsys fs.FS, ids []string) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	for _, id := range ids {
		b, err := fs.ReadFile(fsys, id+"/iam.yaml")
		if err != nil {
			if strings.Contains(err.Error(), "not exist") {
				continue
			}
			return nil, err
		}
		var p presetIAM
		if err := yaml.Unmarshal(b, &p); err != nil {
			return nil, fmt.Errorf("preset %s/iam.yaml: %w", id, err)
		}
		if len(p.Actions) == 0 {
			return nil, fmt.Errorf("preset %s/iam.yaml: no actions", id)
		}
		for _, a := range p.Actions {
			if err := validAction(a); err != nil {
				return nil, fmt.Errorf("preset %s/iam.yaml: %w", id, err)
			}
			if !seen[a] {
				seen[a] = true
				out = append(out, a)
			}
		}
	}
	sort.Strings(out)
	return out, nil
}

// ProviderReadPolicy grants the refresh actions of the selected presets.
// Describe/Get/List actions mostly do not support resource-level
// permissions, so the resource is "*"; the actions themselves are limited to
// configuration reads.
func ProviderReadPolicy(actions []string) map[string]any {
	return map[string]any{
		"Version": "2012-10-17",
		"Statement": []any{map[string]any{
			"Sid":      "RefreshDocumentedServices",
			"Effect":   "Allow",
			"Action":   actions,
			"Resource": "*",
		}},
	}
}
