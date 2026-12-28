package models

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
)

const (
	FileCategoryOrder         = "order"
	FileCategoryPrivateReport = "private_report"
	FileCategorySharedReport  = "shared_report"
	FileCategoryResource      = "resource"
	FileCategoryGMWorking     = "gm_working"
)

var (
	ErrInvalidFilename = errors.New("the filename is not valid")
	ErrFileTooLarge    = errors.New("the file exceeds the maximum allowed size")
	ErrQuotaExceeded   = errors.New("this upload would exceed the game's storage quota")
)

type GameFile struct {
	model.Model

	ID             int64      `json:"id"`
	GameInstanceID int64      `json:"game_instance_id"`
	TurnID         *int64     `json:"turn_id"`
	PositionID     *int64     `json:"position_id"`
	Category       string     `json:"category"`
	UploadedBy     int64      `json:"uploaded_by"`
	StorageKey     string     `json:"-"`
	OriginalName   string     `json:"original_name"`
	ContentType    string     `json:"content_type"`
	SizeBytes      int64      `json:"size_bytes"`
	SHA256         string     `json:"sha256"`
	Version        int        `json:"version" db:",default"`
	ReplacesFileID *int64     `json:"replaces_file_id"`
	PublishedAt    *time.Time `json:"published_at"`
	PresentAtLock  bool       `json:"present_at_lock" db:",default"`
	HiddenAt       *time.Time `json:"hidden_at"`
	DeletedAt      *time.Time `json:"deleted_at"`
	PurgedAt       *time.Time `json:"purged_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Position *Position `json:"position,omitzero" model:"belongs_to"`
	Turn     *Turn     `json:"turn,omitzero" model:"belongs_to"`
}

func (GameFile) TableName() string { return "game_files" }

func SanitizeFilename(name string) (string, error) {
	name = strings.TrimSpace(path.Base(strings.ReplaceAll(name, "\\", "/")))
	if name == "" || name == "." || name == ".." || len(name) > 255 {
		return "", ErrInvalidFilename
	}
	if strings.ContainsAny(name, "/\\\x00") {
		return "", ErrInvalidFilename
	}
	return name, nil
}

func NewBlobKey(instanceID int64) string {
	token := strings.ToLower(rand.Text())
	return fmt.Sprintf("instances/%d/%s/%s", instanceID, token[:2], token)
}

func StoreBlob(ctx context.Context, instanceID int64, data []byte) (key, digest string, err error) {
	sum := sha256.Sum256(data)
	digest = hex.EncodeToString(sum[:])
	key = NewBlobKey(instanceID)
	if err := storage.Put(ctx, key, data); err != nil {
		return "", "", err
	}
	return key, digest, nil
}

func InstanceStorageUsedBytes(ctx context.Context, instanceID int64) (int64, error) {
	type sumRow struct {
		Total int64 `db:"total"`
	}
	row, err := db.Table("game_files").
		SelectRaw("coalesce(sum(size_bytes), 0) AS total").
		WhereEq("game_instance_id", instanceID).
		WhereNull("purged_at").
		First[sumRow](ctx)
	if err != nil {
		return 0, err
	}
	return row.Total, nil
}

func EffectiveInstanceQuotaBytes(ctx context.Context, instance *GameInstance) (int64, error) {
	if instance.QuotaBytes != nil && *instance.QuotaBytes > 0 {
		return *instance.QuotaBytes, nil
	}
	settings, err := CurrentSiteSettings(ctx)
	if err != nil {
		return settings.DefaultGameQuotaBytes, nil
	}
	return settings.DefaultGameQuotaBytes, nil
}

func CheckInstanceQuota(ctx context.Context, instance *GameInstance, incomingBytes int64) error {
	quota, err := EffectiveInstanceQuotaBytes(ctx, instance)
	if err != nil {
		return err
	}
	used, err := InstanceStorageUsedBytes(ctx, instance.ID)
	if err != nil {
		return err
	}
	if used+incomingBytes > quota {
		return ErrQuotaExceeded
	}
	return nil
}

type PurgeResult struct {
	RetentionDays  int   `json:"retention_days"`
	PurgedFiles    int   `json:"purged_files"`
	ReclaimedBytes int64 `json:"reclaimed_bytes"`
}

// PurgeExpiredDeletedFiles removes disk blobs for soft-deleted files past the
// configured retention period. Orders present at lock and published reports
// are never purged.
func PurgeExpiredDeletedFiles(ctx context.Context, actorID *int64, dryRun bool) (PurgeResult, error) {
	settings, _ := CurrentSiteSettings(ctx)
	now := date.Now(ctx)
	cutoff := now.Add(-time.Duration(settings.DeletedFileRetentionDays) * 24 * time.Hour)

	candidates, err := model.Query[GameFile]().
		WhereNotNull("deleted_at").
		WhereNull("purged_at").
		WhereEq("present_at_lock", false).
		WhereNull("published_at").
		Where("deleted_at", "<=", cutoff).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return PurgeResult{}, err
	}

	res := PurgeResult{RetentionDays: settings.DeletedFileRetentionDays}
	for _, f := range candidates {
		res.PurgedFiles++
		res.ReclaimedBytes += f.SizeBytes
		if dryRun {
			continue
		}
		_ = storage.Delete(ctx, f.StorageKey)
		f.PurgedAt = &now
		if err := model.Save(ctx, &f); err != nil {
			return res, err
		}
	}

	if !dryRun && res.PurgedFiles > 0 {
		_ = RecordAudit(ctx, actorID, nil, "storage.purge", "site_settings", nil, res)
	}

	return res, nil
}
