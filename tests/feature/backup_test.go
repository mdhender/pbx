package feature_test

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"app/commands"
)

func TestBackupVerifyAndRestoreRoundTrip(t *testing.T) {
	tmpDir := t.TempDir()
	srcDB := filepath.Join(tmpDir, "source.sqlite")
	srcFiles := filepath.Join(tmpDir, "files")

	conn, err := sql.Open("sqlite", srcDB)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE notes (id INTEGER PRIMARY KEY, body TEXT); INSERT INTO notes (body) VALUES ('hello pbx');`); err != nil {
		_ = conn.Close()
		t.Fatal(err)
	}
	_ = conn.Close()

	blobPath := filepath.Join(srcFiles, "games", "1", "ab", "sample.txt")
	if err := os.MkdirAll(filepath.Dir(blobPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(blobPath, []byte("turn orders data"), 0o644); err != nil {
		t.Fatal(err)
	}

	archivePath := filepath.Join(tmpDir, "pbx-backup-test.tar.gz")

	manifest, err := commands.CreateBackupArchiveFromFile(srcDB, srcFiles, archivePath)
	if err != nil {
		t.Fatalf("CreateBackupArchiveFromFile failed: %v", err)
	}
	if manifest.FileCount != 1 {
		t.Fatalf("expected 1 archived file, got %d", manifest.FileCount)
	}

	verified, err := commands.VerifyBackupArchive(archivePath)
	if err != nil {
		t.Fatalf("VerifyBackupArchive failed: %v", err)
	}
	if verified.DatabaseSHA256 != manifest.DatabaseSHA256 {
		t.Fatalf("database sha256 mismatch: %q vs %q", verified.DatabaseSHA256, manifest.DatabaseSHA256)
	}

	restoreDB := filepath.Join(tmpDir, "restored.sqlite")
	restoreFiles := filepath.Join(tmpDir, "restored-files")
	if _, err := commands.RestoreBackupArchive(archivePath, restoreDB, restoreFiles, false); err != nil {
		t.Fatalf("RestoreBackupArchive failed: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(restoreFiles, "games/1/ab/sample.txt"))
	if err != nil {
		t.Fatalf("expected restored file to exist: %v", err)
	}
	if string(got) != "turn orders data" {
		t.Fatalf("unexpected restored file content: %q", string(got))
	}

	restoredConn, err := sql.Open("sqlite", restoreDB)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = restoredConn.Close() }()
	var body string
	if err := restoredConn.QueryRow(`SELECT body FROM notes WHERE id = 1`).Scan(&body); err != nil {
		t.Fatal(err)
	}
	if body != "hello pbx" {
		t.Fatalf("expected restored DB row 'hello pbx', got %q", body)
	}
}
