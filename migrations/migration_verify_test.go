package migrations

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommentParentIDForeignKeyHasOnDeleteCascade(t *testing.T) {
	t.Parallel()

	currentDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get current directory: %v", err)
	}

	migrationFile := filepath.Join(currentDir, "03_add_comment_parent_id.up.sql")

	content, err := os.ReadFile(migrationFile)
	if err != nil {
		t.Fatalf("failed to read migration file %s: %v", migrationFile, err)
	}

	contentStr := string(content)

	if !strings.Contains(contentStr, "ON DELETE CASCADE") {
		t.Errorf("migration file %s does not contain 'ON DELETE CASCADE'. "+
			"Foreign key must have ON DELETE CASCADE to ensure replies are deleted when parent comment is deleted.",
			migrationFile)
	}

	if !strings.Contains(contentStr, "REFERENCES comments (comment_id)") {
		t.Errorf("migration file %s does not contain self-referential foreign key 'REFERENCES comments (comment_id)'",
			migrationFile)
	}

	if !strings.Contains(contentStr, "parent_id") {
		t.Errorf("migration file %s does not add 'parent_id' column", migrationFile)
	}
}
