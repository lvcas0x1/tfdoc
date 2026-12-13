package scaffold

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path"
)

// IAMInput describes what the generated IAM documents grant.
type IAMInput struct {
	Owner, Repo   string // GitHub repository
	DefaultBranch string
	StateBucket   string // empty when the S3 backend is not detected
	StateKeys     []string
	StateKMSKeyID string
	// ProviderActions are the read-only refresh actions of the selected
	// presets; empty when no selected preset has iam.yaml.
	ProviderActions []string
}

const (
	placeholderAccount = "<AWS_ACCOUNT_ID>"
	placeholderOwnerID = "<GITHUB_OWNER_ID>"
	placeholderRepoID  = "<GITHUB_REPO_ID>"
)

// subjects returns both GitHub OIDC sub formats for a context: the classic
// repo:OWNER/REPO:<context> and the immutable repo:OWNER@ID/REPO@ID:<context>
// used by repositories created after July 15, 2026 or opted in
// (https://docs.github.com/en/actions/reference/security/oidc).
func subjects(in IAMInput, context string) []string {
	return []string{
		fmt.Sprintf("repo:%s/%s:%s", in.Owner, in.Repo, context),
		fmt.Sprintf("repo:%s@%s/%s@%s:%s", in.Owner, placeholderOwnerID, in.Repo, placeholderRepoID, context),
	}
}

// TrustPolicy lets GitHub Actions assume a role through OIDC for one context
// only (exact matches, no wildcards).
func TrustPolicy(in IAMInput, context string) map[string]any {
	return map[string]any{
		"Version": "2012-10-17",
		"Statement": []any{map[string]any{
			"Effect":    "Allow",
			"Principal": map[string]any{"Federated": "arn:aws:iam::" + placeholderAccount + ":oidc-provider/token.actions.githubusercontent.com"},
			"Action":    "sts:AssumeRoleWithWebIdentity",
			"Condition": map[string]any{"StringEquals": map[string]any{
				"token.actions.githubusercontent.com:aud": "sts.amazonaws.com",
				"token.actions.githubusercontent.com:sub": subjects(in, context),
			}},
		}},
	}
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
		".tfdoc/iam/drift-role-trust.json": TrustPolicy(in, "ref:refs/heads/"+in.DefaultBranch),
		".tfdoc/iam/plan-role-trust.json":  TrustPolicy(in, "pull_request"),
		".tfdoc/iam/state-read.json":       StateReadPolicy(in),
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
