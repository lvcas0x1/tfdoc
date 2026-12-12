package terraform

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

// S3Backend is the literal configuration of a backend "s3" block.
type S3Backend struct {
	Bucket             string
	Key                string
	WorkspaceKeyPrefix string
	KMSKeyID           string
}

// FindS3Backend reads the backend "s3" block of the root module in dir
// (repository-relative). Only literal values are returned; ok is false when
// there is no S3 backend.
func FindS3Backend(repoRoot, dir string) (S3Backend, bool) {
	files, _ := filepath.Glob(filepath.Join(repoRoot, filepath.FromSlash(dir), "*.tf"))
	sort.Strings(files)
	p := hclparse.NewParser()
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		file, diags := p.ParseHCL(src, f)
		if diags.HasErrors() {
			continue
		}
		body, ok := file.Body.(*hclsyntax.Body)
		if !ok {
			continue
		}
		for _, tb := range body.Blocks {
			if tb.Type != "terraform" {
				continue
			}
			for _, b := range tb.Body.Blocks {
				if b.Type != "backend" || len(b.Labels) != 1 || !strings.EqualFold(b.Labels[0], "s3") {
					continue
				}
				get := func(name string) string {
					if a, ok := b.Body.Attributes[name]; ok {
						return literalString(a.Expr)
					}
					return ""
				}
				return S3Backend{Bucket: get("bucket"), Key: get("key"), WorkspaceKeyPrefix: get("workspace_key_prefix"), KMSKeyID: get("kms_key_id")}, true
			}
		}
	}
	return S3Backend{}, false
}
