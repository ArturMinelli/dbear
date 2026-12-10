package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestJSONRoundTripPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.json")
	m := NewJSONManager(path)

	cfg, err := m.Load()
	if err != nil || len(cfg.Connections) != 0 {
		t.Fatalf("empty load: %v %+v", err, cfg)
	}

	want := Connection{Name: "a", Type: TypePostgreSQL, Host: "localhost", Port: 5432, Database: "d", Username: "u", Password: "p"}
	if err := m.Save(&Config{Connections: []Connection{want}}); err != nil {
		t.Fatal(err)
	}
	got, err := m.Load()
	if err != nil || len(got.Connections) != 1 || got.Connections[0] != want {
		t.Fatalf("round trip: %v %+v", err, got)
	}

	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0600 {
		t.Errorf("file mode %v", fi.Mode().Perm())
	}
	if fi, _ := os.Stat(filepath.Dir(path)); fi.Mode().Perm() != 0700 {
		t.Errorf("dir mode %v", fi.Mode().Perm())
	}
	if entries, _ := os.ReadDir(filepath.Dir(path)); len(entries) != 1 {
		t.Errorf("temp file left behind: %v", entries)
	}
}
