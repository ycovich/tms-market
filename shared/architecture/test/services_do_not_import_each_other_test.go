package test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServicesDoNotImportEachOther(t *testing.T) {
	services := []string{"backoffice", "customers", "products", "orders"}
	for _, service := range services {
		root := filepath.Join("..", "..", "..", "services", service)
		err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || !strings.HasSuffix(path, ".go") {
				return nil
			}

			file, parseErr := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if parseErr != nil {
				return parseErr
			}
			for _, imported := range file.Imports {
				pathValue := strings.Trim(imported.Path.Value, `"`)
				for _, other := range services {
					if other != service && strings.HasPrefix(pathValue, "market/services/"+other) {
						t.Errorf("%s imports service %s", path, other)
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
