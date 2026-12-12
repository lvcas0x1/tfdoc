package scaffold

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lvcas0x1/tfdoc/internal/terraform"
)

func TestTrustPolicyIsExactAndScoped(t *testing.T) {
	files, _ := IAMFiles(IAMInput{Owner: "example", Repo: "infra", DefaultBranch: "main"})
	s := strings.Join(strings.Fields(string(files[".tfdoc/iam/plan-role-trust.json"])), "")
	for _, want := range []string{
		`"Action":"sts:AssumeRoleWithWebIdentity"`,
		`"token.actions.githubusercontent.com:aud":"sts.amazonaws.com"`,
		`"repo:example/infra:pull_request"`,
		`"repo:example@<GITHUB_OWNER_ID>/infra@<GITHUB_REPO_ID>:pull_request"`,
		`oidc-provider/token.actions.githubusercontent.com`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("trust policy lacks %s: %s", want, s)
		}
	}
	if strings.Contains(s, "*") || strings.Contains(s, "StringLike") {
		t.Fatalf("trust policy must not use wildcards: %s", s)
	}
}

func TestStateReadPolicyIsLeastPrivilege(t *testing.T) {
	b, _ := json.Marshal(StateReadPolicy(IAMInput{StateBucket: "tfstate-example", StateKeys: []string{"infra/prod.tfstate"}, StateKMSKeyID: "arn:aws:kms:ap-northeast-1:111122223333:key/abc"}))
	s := string(b)
	for _, want := range []string{`"s3:ListBucket"`, `"arn:aws:s3:::tfstate-example"`, `"s3:prefix":["infra/prod.tfstate","infra/"]`, `"s3:GetObject"`, `"arn:aws:s3:::tfstate-example/infra/prod.tfstate"`, `"kms:Decrypt"`} {
		if !strings.Contains(s, want) {
			t.Errorf("state policy lacks %s: %s", want, s)
		}
	}
	for _, forbidden := range []string{"PutObject", "DeleteObject", ".tflock", `"s3:*"`} {
		if strings.Contains(s, forbidden) {
			t.Errorf("state policy must not contain %s: %s", forbidden, s)
		}
	}
	noKMS, _ := json.Marshal(StateReadPolicy(IAMInput{StateBucket: "b", StateKeys: []string{"k"}}))
	if strings.Contains(string(noKMS), "kms:") {
		t.Fatal("kms:Decrypt granted without a state KMS key")
	}
}

func TestFindS3Backend(t *testing.T) {
	dir := t.TempDir()
	tf := "terraform {\n  backend \"s3\" {\n    bucket     = \"tfstate-example\"\n    key        = \"infra/prod.tfstate\"\n    kms_key_id = \"arn:aws:kms:ap-northeast-1:111122223333:key/abc\"\n  }\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "backend.tf"), []byte(tf), 0o644); err != nil {
		t.Fatal(err)
	}
	b, ok := terraform.FindS3Backend(dir, ".")
	if !ok || b.Bucket != "tfstate-example" || b.Key != "infra/prod.tfstate" || !strings.HasSuffix(b.KMSKeyID, "key/abc") {
		t.Fatalf("backend = %+v ok=%v", b, ok)
	}
	if _, ok := terraform.FindS3Backend(t.TempDir(), "."); ok {
		t.Fatal("found a backend in an empty directory")
	}
}

func TestIAMFilesAreValidJSON(t *testing.T) {
	files, err := IAMFiles(IAMInput{Owner: "o", Repo: "r", DefaultBranch: "main"})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 3 {
		t.Fatalf("files = %d", len(files))
	}
	for p, b := range files {
		var v any
		if err := json.Unmarshal(b, &v); err != nil {
			t.Fatalf("%s: %v", p, err)
		}
	}
	if !strings.Contains(string(files[".tfdoc/iam/drift-role-trust.json"]), "repo:o/r:ref:refs/heads/main") {
		t.Fatal("drift role is not scoped to the default branch")
	}
}
