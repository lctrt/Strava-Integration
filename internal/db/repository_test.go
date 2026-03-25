package db

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	if os.Getenv("SKIP_DB_TESTS") == "" {
		os.Exit(m.Run())
	}
}

func TestRepositoryImports(t *testing.T) {
	repo := &Repository{}
	_ = repo
	t.Log("Repository struct is importable")
}
