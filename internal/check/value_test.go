package check

import "testing"

func TestMatches(t *testing.T) {
	enabled := map[string]string{"Enabled": "有効", "Suspended": "停止"}
	cases := []struct {
		text   string
		value  any
		labels map[string]string
		want   bool
	}{
		{"14 日間", int64(14), nil, true},
		{"7 日間", int64(14), nil, false},     // Scenario: Value mismatch
		{"１４日間", int64(14), nil, true},      // full-width digits
		{"1,000 件", int64(1000), nil, true}, // thousands separator
		{"99.9%", 99.9, nil, true},
		{"99.0%", 99.0, nil, true},
		{"99.95%", 99.9, nil, false},
		{"有効", "Enabled", enabled, true},
		{"停止", "Enabled", enabled, false},
		{"有効", true, nil, true}, // default boolean labels
		{"無効", true, nil, false},
		{"公開されている", true, PublishedLabels, true},
		{"公開されていない", true, PublishedLabels, false}, // longest label wins
		{"公開されていない", false, PublishedLabels, true},
		{"aws:kms で暗号化", "aws:kms", nil, true},
		{"STANDARD", "STANDARD_IA", nil, false},
		{"a と b", []any{"a", "b"}, nil, true},
	}
	for _, c := range cases {
		if got := Matches(c.text, c.value, c.labels); got != c.want {
			t.Errorf("Matches(%q, %#v) = %v, want %v", c.text, c.value, got, c.want)
		}
	}
}
