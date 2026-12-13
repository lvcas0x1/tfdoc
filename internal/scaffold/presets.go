package scaffold

import (
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/lvcas0x1/tfdoc/internal/config"
)

// PresetIDs lists the presets in fsys (one directory each), sorted.
func PresetIDs(fsys fs.FS) ([]string, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, e := range entries {
		if e.IsDir() {
			if _, err := fs.Stat(fsys, e.Name()+"/mapping.yaml"); err == nil {
				ids = append(ids, e.Name())
			}
		}
	}
	sort.Strings(ids)
	return ids, nil
}

// topLevelBlocks splits a YAML file into the bodies of its top-level keys,
// dropping leading comment lines.
func topLevelBlocks(src string) (map[string]string, []string) {
	blocks := map[string]string{}
	var order []string
	key := ""
	var body []string
	flush := func() {
		if key != "" {
			blocks[key] = strings.TrimRight(strings.Join(body, "\n"), "\n")
		}
	}
	for _, line := range strings.Split(src, "\n") {
		if line != "" && line[0] != ' ' && line[0] != '#' && strings.HasSuffix(strings.TrimSpace(line), ":") {
			flush()
			key, body = strings.TrimSuffix(strings.TrimSpace(line), ":"), nil
			order = append(order, key)
			continue
		}
		if key != "" {
			body = append(body, line)
		}
	}
	flush()
	return blocks, order
}

// combine concatenates the top-level blocks of one file per preset, keeping
// each preset's entries under a comment that names it.
func combine(fsys fs.FS, ids []string, file, header string, keys []string) (string, error) {
	perKey := map[string][]string{}
	for _, id := range ids {
		b, err := fs.ReadFile(fsys, id+"/"+file)
		if err != nil {
			if strings.Contains(err.Error(), "not exist") {
				continue
			}
			return "", err
		}
		blocks, order := topLevelBlocks(string(b))
		for _, k := range order {
			if !contains(keys, k) {
				return "", fmt.Errorf("preset %s/%s: unknown top-level key %q", id, file, k)
			}
			if strings.TrimSpace(blocks[k]) != "" {
				perKey[k] = append(perKey[k], "  # preset: "+id+"\n"+strings.Trim(blocks[k], "\n"))
			}
		}
	}
	var out strings.Builder
	out.WriteString(header)
	wrote := false
	for _, k := range keys {
		if len(perKey[k]) == 0 {
			continue
		}
		if wrote {
			out.WriteString("\n")
		}
		out.WriteString(k + ":\n" + strings.Join(perKey[k], "\n\n") + "\n")
		wrote = true
	}
	return out.String(), nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// MappingYAML returns the mapping.yaml combining the given presets.
func MappingYAML(fsys fs.FS, ids []string) (string, error) {
	header := "# yaml-language-server: $schema=https://raw.githubusercontent.com/lvcas0x1/tfdoc/main/schemas/mapping.schema.json\n" +
		"# Copied from tfdoc presets: " + strings.Join(ids, ", ") + ". This copy is yours: edit it to fit the repository.\n" +
		"# Human-owned: agents are not allowed to edit this file.\n"
	out, err := combine(fsys, ids, "mapping.yaml", header, []string{"required_facts", "not_applicable", "derived", "resources"})
	if err != nil {
		return "", err
	}
	if !strings.Contains(out, "resources:") {
		out += "resources: []\n"
	}
	return out, nil
}

// SLAYAML returns the sla.yaml combining the given presets, or "" when none
// of them has SLA entries.
func SLAYAML(fsys fs.FS, ids []string) (string, error) {
	header := "# yaml-language-server: $schema=https://raw.githubusercontent.com/lvcas0x1/tfdoc/main/schemas/sla.schema.json\n" +
		"# Copied from tfdoc presets: " + strings.Join(ids, ", ") + ". Review each entry against its SLA page.\n" +
		"# Human-owned: agents are not allowed to edit this file.\n"
	out, err := combine(fsys, ids, "sla.yaml", header, []string{"services"})
	if err != nil || !strings.Contains(out, "services:") {
		return "", err
	}
	return out, nil
}

// CheckPresets validates every preset and verifies that no resource type is
// classified by two presets.
func CheckPresets(fsys fs.FS) error {
	ids, err := PresetIDs(fsys)
	if err != nil {
		return err
	}
	owner := map[string]string{}
	for _, id := range ids {
		b, err := fs.ReadFile(fsys, id+"/mapping.yaml")
		if err != nil {
			return err
		}
		m, err := config.Decode[config.Mapping](config.KindMapping, id+"/mapping.yaml", b)
		if err != nil {
			return err
		}
		for _, r := range m.Resources {
			key := r.Provider + "/" + r.Type
			if other, dup := owner[key]; dup && other != id {
				return fmt.Errorf("resource type %s is classified by presets %s and %s", key, other, id)
			}
			owner[key] = id
		}
		if _, err := PresetActions(fsys, []string{id}); err != nil {
			return err
		}
		if b, err := fs.ReadFile(fsys, id+"/sla.yaml"); err == nil {
			if _, err := config.Decode[config.SLACatalog](config.KindSLA, id+"/sla.yaml", b); err != nil {
				return err
			}
		}
	}
	return nil
}
