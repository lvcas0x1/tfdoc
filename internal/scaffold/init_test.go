package scaffold

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func touch(t *testing.T, root, rel string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, nil, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDetectEnvs(t *testing.T) {
	tfvars := t.TempDir()
	touch(t, tfvars, "environments/Prod_JP.tfvars")
	touch(t, tfvars, "environments/dev.tfvars")
	if got := DetectEnvs(tfvars); !reflect.DeepEqual(got, []Env{
		{Name: "dev", Root: ".", Tfvars: []string{"environments/dev.tfvars"}},
		{Name: "prod-jp", Root: ".", Tfvars: []string{"environments/Prod_JP.tfvars"}},
	}) {
		t.Fatalf("tfvars layout = %+v", got)
	}
	dirs := t.TempDir()
	touch(t, dirs, "envs/prod/main.tf")
	touch(t, dirs, "envs/stg/main.tf")
	touch(t, dirs, "envs/README.md")
	if got := DetectEnvs(dirs); !reflect.DeepEqual(got, []Env{{Name: "prod", Root: "envs/prod"}, {Name: "stg", Root: "envs/stg"}}) {
		t.Fatalf("directory layout = %+v", got)
	}
	if got := DetectEnvs(t.TempDir()); !reflect.DeepEqual(got, []Env{{Name: "default", Root: "."}}) {
		t.Fatalf("single root = %+v", got)
	}
}
