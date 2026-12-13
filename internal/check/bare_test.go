package check

import (
	"reflect"
	"testing"
)

func TestStandaloneNumbers(t *testing.T) {
	cases := map[string][]string{
		"保持期間は 14 日":          {"14"},
		"稼働率は 99.9% とする":      {"99.9"},
		"S3 と EC2 を使う":        nil,
		"us-east-1 に置く":       nil,
		"ap-northeast-1a を使う": nil,
		"IPv4 と HTTP/2 を使う":   nil,
		Normalize("保持は１４日"):   {"14"}, // full-width digits after NFKC
		Normalize("１，０００件まで"): {"1000"},
		"バージョン v1.2.3 の後":     nil,
	}
	for in, want := range cases {
		if got := standaloneNumbers(in); !reflect.DeepEqual(got, want) {
			t.Errorf("standaloneNumbers(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestProductNamesAreExempt(t *testing.T) {
	s := blank("Route 53 のホストゾーンに 3 件のレコードを置く", productNames)
	if got := standaloneNumbers(s); !reflect.DeepEqual(got, []string{"3"}) {
		t.Fatalf("standaloneNumbers = %v, want [3]", got)
	}
}
