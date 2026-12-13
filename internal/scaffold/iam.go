package scaffold

import (
	"bytes"
	"encoding/json"
	"path"
)

// IAMInput describes what the generated IAM documents grant. tfdoc runs no
// CI, so the policies are for the AWS identity the agent uses locally for
// `terraform plan` (drift checks and plan JSON).
type IAMInput struct {
	StateBucket   string // empty when the S3 backend is not detected
	StateKeys     []string
	StateKMSKeyID string
	// ProviderActions are the read-only refresh actions of the selected
	// presets; empty when no selected preset has iam.yaml.
	ProviderActions []string
}

// StateReadPolicy grants read-only access to the Terraform state (design
// D14): ListBucket limited to the state prefixes, GetObject on the state
// keys, and kms:Decrypt only when the state is encrypted with a KMS key.
// No PutObject and no lock-file access, because plans run with -lock=false.
func StateReadPolicy(in IAMInput) map[string]any {
	bucket := in.StateBucket
	if bucket == "" {
		bucket = "<STATE_BUCKET>"
	}
	keys := in.StateKeys
	if len(keys) == 0 {
		keys = []string{"<STATE_KEY>"}
	}
	var objects, prefixes []string
	for _, k := range keys {
		objects = append(objects, "arn:aws:s3:::"+bucket+"/"+k)
		prefixes = append(prefixes, k)
		if dir := path.Dir(k); dir != "." {
			prefixes = append(prefixes, dir+"/")
		}
	}
	stmts := []any{
		map[string]any{
			"Sid":       "ListStatePrefix",
			"Effect":    "Allow",
			"Action":    "s3:ListBucket",
			"Resource":  "arn:aws:s3:::" + bucket,
			"Condition": map[string]any{"StringEquals": map[string]any{"s3:prefix": unique(prefixes)}},
		},
		map[string]any{"Sid": "ReadState", "Effect": "Allow", "Action": "s3:GetObject", "Resource": objects},
	}
	if in.StateKMSKeyID != "" {
		stmts = append(stmts, map[string]any{"Sid": "DecryptState", "Effect": "Allow", "Action": "kms:Decrypt", "Resource": in.StateKMSKeyID})
	}
	return map[string]any{"Version": "2012-10-17", "Statement": stmts}
}

func unique(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// IAMFiles returns the IAM documents init writes under .tfdoc/iam/.
func IAMFiles(in IAMInput) (map[string][]byte, error) {
	docs := map[string]any{
		".tfdoc/iam/state-read.json": StateReadPolicy(in),
	}
	if len(in.ProviderActions) > 0 {
		docs[".tfdoc/iam/provider-read.json"] = ProviderReadPolicy(in.ProviderActions)
	}
	out := map[string][]byte{}
	for p, d := range docs {
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		if err := enc.Encode(d); err != nil {
			return nil, err
		}
		out[p] = buf.Bytes()
	}
	return out, nil
}
