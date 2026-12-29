package services

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// pgvectorImage is PostgreSQL 16 with the vector extension, for projects that use it: the
// official postgres image doesn't have it, and CREATE EXTENSION vector fails there.
const pgvectorImage = "pgvector/pgvector:pg16"

var (
	pgvectorPackage = regexp.MustCompile(`(?i)["'\s/=]pgvector(?:-go|-python)?\b|pgvector/pgvector-go`)
	vectorExtension = regexp.MustCompile(`(?i)create\s+extension[^;\n]*\bvector\b|extensions\s*=\s*\[[^\]]*\b(?:pg)?vector\b`)
)

// usesPgvector says whether a part's folder (or the project's root) uses pgvector: a client
// package in its manifest, or a migration or Prisma schema that creates the extension.
func usesPgvector(root string, dirs []string) bool {
	manifests := []string{"package.json", "requirements.txt", "pyproject.toml", "Pipfile", "go.mod"}
	for _, d := range append([]string{"."}, dirs...) {
		base := filepath.Join(root, d)
		for _, m := range manifests {
			if b, err := os.ReadFile(filepath.Join(base, m)); err == nil && pgvectorPackage.Match(b) {
				return true
			}
		}
		found := false
		filepath.WalkDir(base, func(p string, e fs.DirEntry, err error) error {
			if err != nil || found {
				return filepath.SkipDir
			}
			if e.IsDir() {
				rel, _ := filepath.Rel(base, p)
				if n := e.Name(); p != base && (strings.HasPrefix(n, ".") || n == "node_modules" || n == "vendor" || n == "venv" || strings.Count(rel, string(filepath.Separator)) >= 4) {
					return filepath.SkipDir
				}
				return nil
			}
			if ext := filepath.Ext(p); ext != ".sql" && ext != ".prisma" && ext != ".py" && ext != ".ts" && ext != ".js" {
				return nil
			}
			if st, err := e.Info(); err != nil || st.Size() > 1<<20 {
				return nil
			}
			if b, err := os.ReadFile(p); err == nil && vectorExtension.Match(b) {
				found = true
			}
			return nil
		})
		if found {
			return true
		}
	}
	return false
}
