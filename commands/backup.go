package commands

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/storage"
	_ "modernc.org/sqlite"
)

type BackupManifest struct {
	CreatedAt      time.Time         `json:"created_at"`
	DatabaseSHA256 string            `json:"database_sha256"`
	DatabaseBytes  int64             `json:"database_bytes"`
	Files          map[string]string `json:"files"`
	FileCount      int               `json:"file_count"`
	TotalFileBytes int64             `json:"total_file_bytes"`
}

// Backup creates a consistent SQLite + local storage archive (.tar.gz).
type Backup struct {
	out    string
	dir    string
	dbPath string
	keep   int
}

func (*Backup) Name() string { return "pbx:backup" }
func (*Backup) Description() string {
	return "Create a consistent SQLite database and file storage backup archive"
}

func (b *Backup) Flags(flags *flag.FlagSet) {
	flags.StringVar(&b.out, "out", "", "Output .tar.gz path (mutually exclusive with --dir)")
	flags.StringVar(&b.dir, "dir", "", "Directory to write timestamped archive into")
	flags.StringVar(&b.dbPath, "db", "", "SQLite database path (empty uses the app's configured connection)")
	flags.IntVar(&b.keep, "keep", 0, "When --dir is set, keep only the newest N backups (0 keeps all)")
}

func (b *Backup) Run(ctx context.Context, c *console.Console) error {
	if (b.out == "" && b.dir == "") || (b.out != "" && b.dir != "") {
		return errors.New("specify exactly one of --out or --dir")
	}

	target := b.out
	if b.dir != "" {
		if err := os.MkdirAll(b.dir, 0o755); err != nil {
			return err
		}
		target = filepath.Join(b.dir, fmt.Sprintf("pbx-backup-%s.tar.gz", time.Now().UTC().Format("20060102-150405")))
	}

	filesDir, err := storage.Use("local").Path(ctx, "")
	if err != nil {
		return fmt.Errorf("backup requires a local storage disk: %w", err)
	}

	var m BackupManifest
	if b.dbPath != "" {
		m, err = CreateBackupArchiveFromFile(b.dbPath, filesDir, target)
	} else {
		m, err = CreateBackupArchive(ctx, filesDir, target)
	}
	if err != nil {
		return err
	}

	c.Successf("Backup created: %s (db %d bytes, %d files, %d bytes)", target, m.DatabaseBytes, m.FileCount, m.TotalFileBytes)

	if b.dir != "" && b.keep > 0 {
		removed, err := pruneBackups(b.dir, b.keep)
		if err != nil {
			return fmt.Errorf("backup created, but prune failed: %w", err)
		}
		if removed > 0 {
			c.Infof("Pruned %d old backup(s).", removed)
		}
	}

	return nil
}

// VerifyBackup validates checksums and SQLite integrity of a backup archive.
type VerifyBackup struct {
	file string
}

func (*VerifyBackup) Name() string        { return "pbx:verify-backup" }
func (*VerifyBackup) Description() string { return "Verify checksums and SQLite integrity of a backup archive" }

func (v *VerifyBackup) Flags(flags *flag.FlagSet) {
	flags.StringVar(&v.file, "file", "", "Path to the backup .tar.gz archive (required)")
}

func (v *VerifyBackup) Run(_ context.Context, c *console.Console) error {
	if v.file == "" {
		return errors.New("--file is required")
	}
	m, err := VerifyBackupArchive(v.file)
	if err != nil {
		return err
	}
	c.Successf("Backup verified: %s (created %s, db %d bytes, %d files)",
		v.file, m.CreatedAt.UTC().Format(time.RFC3339), m.DatabaseBytes, m.FileCount)
	return nil
}

// Restore extracts a verified backup archive into the target database and files directory.
type Restore struct {
	file     string
	dbPath   string
	filesDir string
	force    bool
}

func (*Restore) Name() string        { return "pbx:restore" }
func (*Restore) Description() string { return "Restore database and files from a verified backup archive" }

func (r *Restore) Flags(flags *flag.FlagSet) {
	flags.StringVar(&r.file, "file", "", "Path to the backup .tar.gz archive (required)")
	flags.StringVar(&r.dbPath, "db", "storage/database.sqlite", "Destination SQLite database path")
	flags.StringVar(&r.filesDir, "files", "storage/app/private", "Destination private storage directory")
	flags.BoolVar(&r.force, "force", false, "Overwrite existing database and files directory")
}

func (r *Restore) Run(_ context.Context, c *console.Console) error {
	if r.file == "" {
		return errors.New("--file is required")
	}
	m, err := RestoreBackupArchive(r.file, r.dbPath, r.filesDir, r.force)
	if err != nil {
		return err
	}
	c.Successf("Restored %s -> db %s, files %s (%d files, %d bytes)",
		r.file, r.dbPath, r.filesDir, m.FileCount, m.TotalFileBytes)
	return nil
}

func CreateBackupArchive(ctx context.Context, filesDir, outPath string) (BackupManifest, error) {
	return createBackupWithSnapshot(filesDir, outPath, func(snapshotPath string) error {
		_, err := db.Exec(ctx, "VACUUM INTO ?", snapshotPath)
		return err
	})
}

func CreateBackupArchiveFromFile(srcDBPath, filesDir, outPath string) (BackupManifest, error) {
	return createBackupWithSnapshot(filesDir, outPath, func(snapshotPath string) error {
		conn, err := sql.Open("sqlite", srcDBPath)
		if err != nil {
			return err
		}
		defer func() { _ = conn.Close() }()
		_, err = conn.Exec("VACUUM INTO ?", snapshotPath)
		return err
	})
}

func createBackupWithSnapshot(filesDir, outPath string, snapshot func(string) error) (BackupManifest, error) {
	tmpDir, err := os.MkdirTemp("", "pbx-backup-*")
	if err != nil {
		return BackupManifest{}, err
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	snapshotPath := filepath.Join(tmpDir, "database.sqlite")
	if err := snapshot(snapshotPath); err != nil {
		return BackupManifest{}, fmt.Errorf("sqlite snapshot: %w", err)
	}

	dbDigest, dbSize, err := hashFile(snapshotPath)
	if err != nil {
		return BackupManifest{}, err
	}

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return BackupManifest{}, err
	}

	outFile, err := os.Create(outPath)
	if err != nil {
		return BackupManifest{}, err
	}
	defer func() { _ = outFile.Close() }()

	gz := gzip.NewWriter(outFile)
	tw := tar.NewWriter(gz)

	if err := addFileToTar(tw, snapshotPath, "database.sqlite"); err != nil {
		return BackupManifest{}, err
	}

	manifest := BackupManifest{
		CreatedAt:      time.Now().UTC(),
		DatabaseSHA256: dbDigest,
		DatabaseBytes:  dbSize,
		Files:          make(map[string]string),
	}

	if _, statErr := os.Stat(filesDir); statErr == nil {
		err = filepath.WalkDir(filesDir, func(p string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil || d.IsDir() {
				return walkErr
			}
			rel, err := filepath.Rel(filesDir, p)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			digest, size, err := hashFile(p)
			if err != nil {
				return err
			}
			if err := addFileToTar(tw, p, "files/"+rel); err != nil {
				return err
			}
			manifest.Files[rel] = digest
			manifest.FileCount++
			manifest.TotalFileBytes += size
			return nil
		})
		if err != nil {
			return BackupManifest{}, err
		}
	}

	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return BackupManifest{}, err
	}
	if err := tw.WriteHeader(&tar.Header{
		Name:    "manifest.json",
		Mode:    0o644,
		Size:    int64(len(manifestBytes)),
		ModTime: manifest.CreatedAt,
	}); err != nil {
		return BackupManifest{}, err
	}
	if _, err := tw.Write(manifestBytes); err != nil {
		return BackupManifest{}, err
	}
	if err := tw.Close(); err != nil {
		return BackupManifest{}, err
	}
	if err := gz.Close(); err != nil {
		return BackupManifest{}, err
	}

	return manifest, nil
}

func VerifyBackupArchive(archivePath string) (BackupManifest, error) {
	tmpDir, err := os.MkdirTemp("", "pbx-verify-*")
	if err != nil {
		return BackupManifest{}, err
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	manifest, err := extractAndVerify(archivePath, tmpDir)
	if err != nil {
		return BackupManifest{}, err
	}
	return manifest, nil
}

func RestoreBackupArchive(archivePath, dbPath, filesDir string, force bool) (BackupManifest, error) {
	if !force {
		if _, err := os.Stat(dbPath); err == nil {
			return BackupManifest{}, fmt.Errorf("%s already exists (pass --force to overwrite)", dbPath)
		}
	}

	tmpDir, err := os.MkdirTemp("", "pbx-restore-*")
	if err != nil {
		return BackupManifest{}, err
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	manifest, err := extractAndVerify(archivePath, tmpDir)
	if err != nil {
		return BackupManifest{}, err
	}

	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return BackupManifest{}, err
	}
	if err := copyFile(filepath.Join(tmpDir, "database.sqlite"), dbPath); err != nil {
		return BackupManifest{}, err
	}

	if err := os.RemoveAll(filesDir); err != nil {
		return BackupManifest{}, err
	}
	if err := os.MkdirAll(filesDir, 0o755); err != nil {
		return BackupManifest{}, err
	}
	for rel := range manifest.Files {
		src := filepath.Join(tmpDir, "files", filepath.FromSlash(rel))
		dst := filepath.Join(filesDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return BackupManifest{}, err
		}
		if err := copyFile(src, dst); err != nil {
			return BackupManifest{}, err
		}
	}

	return manifest, nil
}

func extractAndVerify(archivePath, destDir string) (BackupManifest, error) {
	f, err := os.Open(archivePath)
	if err != nil {
		return BackupManifest{}, err
	}
	defer func() { _ = f.Close() }()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return BackupManifest{}, err
	}
	defer func() { _ = gz.Close() }()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return BackupManifest{}, err
		}
		clean := filepath.Clean(hdr.Name)
		if strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
			return BackupManifest{}, fmt.Errorf("unsafe tar entry %q", hdr.Name)
		}
		target := filepath.Join(destDir, clean)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return BackupManifest{}, err
		}
		out, err := os.Create(target)
		if err != nil {
			return BackupManifest{}, err
		}
		if _, err := io.Copy(out, tr); err != nil {
			_ = out.Close()
			return BackupManifest{}, err
		}
		if err := out.Close(); err != nil {
			return BackupManifest{}, err
		}
	}

	rawManifest, err := os.ReadFile(filepath.Join(destDir, "manifest.json"))
	if err != nil {
		return BackupManifest{}, fmt.Errorf("missing manifest.json: %w", err)
	}
	var manifest BackupManifest
	if err := json.Unmarshal(rawManifest, &manifest); err != nil {
		return BackupManifest{}, fmt.Errorf("invalid manifest.json: %w", err)
	}

	dbFile := filepath.Join(destDir, "database.sqlite")
	gotDBHash, _, err := hashFile(dbFile)
	if err != nil {
		return BackupManifest{}, fmt.Errorf("database.sqlite missing: %w", err)
	}
	if gotDBHash != manifest.DatabaseSHA256 {
		return BackupManifest{}, errors.New("database.sqlite checksum mismatch")
	}

	conn, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return BackupManifest{}, err
	}
	defer func() { _ = conn.Close() }()

	var check string
	if err := conn.QueryRow("PRAGMA integrity_check").Scan(&check); err != nil {
		return BackupManifest{}, fmt.Errorf("sqlite integrity_check failed: %w", err)
	}
	if check != "ok" {
		return BackupManifest{}, fmt.Errorf("sqlite integrity_check returned %q", check)
	}

	for rel, wantHash := range manifest.Files {
		gotHash, _, err := hashFile(filepath.Join(destDir, "files", filepath.FromSlash(rel)))
		if err != nil {
			return BackupManifest{}, fmt.Errorf("archived file %q missing: %w", rel, err)
		}
		if gotHash != wantHash {
			return BackupManifest{}, fmt.Errorf("archived file %q checksum mismatch", rel)
		}
	}

	return manifest, nil
}

func hashFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

func addFileToTar(tw *tar.Writer, srcPath, tarName string) error {
	info, err := os.Stat(srcPath)
	if err != nil {
		return err
	}
	f, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	if err := tw.WriteHeader(&tar.Header{
		Name:    tarName,
		Mode:    0o644,
		Size:    info.Size(),
		ModTime: info.ModTime(),
	}); err != nil {
		return err
	}
	_, err = io.Copy(tw, f)
	return err
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func pruneBackups(dir string, keep int) (int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), "pbx-backup-") && strings.HasSuffix(e.Name(), ".tar.gz") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	if len(names) <= keep {
		return 0, nil
	}
	removed := 0
	for _, name := range names[:len(names)-keep] {
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}
