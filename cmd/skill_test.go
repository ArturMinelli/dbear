package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"dbear/skills"
)

func TestSkillInstallAndPrint(t *testing.T) {
	base := t.TempDir()
	for i := 0; i < 2; i++ { // second run = overwrite
		path, err := installSkill(base)
		if err != nil {
			t.Fatal(err)
		}
		if path != filepath.Join(base, "dbear", "SKILL.md") {
			t.Fatalf("path %s", path)
		}
		got, _ := os.ReadFile(path)
		if string(got) != skills.DBear || len(got) == 0 {
			t.Fatal("installed content differs from embedded")
		}
	}

	var out bytes.Buffer
	skillPrintCmd.SetOut(&out)
	if err := skillPrintCmd.RunE(skillPrintCmd, nil); err != nil {
		t.Fatal(err)
	}
	if out.String() != skills.DBear {
		t.Fatal("print differs from embedded")
	}
}
