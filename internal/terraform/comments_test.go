package terraform

import (
	"path/filepath"
	"testing"
)

func TestLexComments(t *testing.T) {
	src := []byte(`resource "aws_rds_cluster" "main" {
  backup_retention_period = 14 # 監査要件
  # 本番は削除保護を有効にする
  # 誤削除の防止
  deletion_protection = true
  /* 暗号化必須 */
  storage_encrypted = true // 監査
  engine = "aurora-postgresql"

  # 空行で区切られたコメントは付かない

  port = 5432
}
`)
	c := lexComments(src, "main.tf")
	cases := map[int]string{
		2:  "監査要件",
		5:  "本番は削除保護を有効にする 誤削除の防止",
		7:  "監査", // trailing wins over the comment line above
		8:  "",
		12: "",
	}
	for line, want := range cases {
		if got := c.note(line); got != want {
			t.Errorf("line %d: note = %q, want %q", line, got, want)
		}
	}
}

// Scenario: Comment beside an attribute (through the fixture).
func TestAttributeNoteFromFixture(t *testing.T) {
	res, err := Load(Env{RepoRoot: filepath.Join("..", "..", "testdata", "repos", "s3-basic"), Root: ".", Tfvars: []string{"envs/prod.tfvars"}})
	if err != nil {
		t.Fatal(err)
	}
	a := find(t, res, `module.bucket["data"].aws_s3_bucket_lifecycle_configuration.this`, "rule.noncurrent_version_expiration.noncurrent_days")
	if a.Note != "監査要件" {
		t.Fatalf("note = %q, want 監査要件", a.Note)
	}
	if v, _ := a.Value.AsBigFloat().Int64(); v != 90 {
		t.Fatalf("value = %d, want 90 (the note never changes the value)", v)
	}
}
