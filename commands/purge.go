package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"

	"app/models"
)

// Purge removes disk blobs for soft-deleted files past the retention period.
type Purge struct {
	dryRun bool
}

func (*Purge) Name() string { return "pbx:purge" }
func (*Purge) Description() string {
	return "Purge soft-deleted game file blobs past the retention window"
}

func (p *Purge) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&p.dryRun, "dry-run", false, "Report eligible files without deleting anything")
}

func (p *Purge) Run(ctx context.Context, c *console.Console) error {
	res, err := models.PurgeExpiredDeletedFiles(ctx, nil, p.dryRun)
	if err != nil {
		return err
	}

	if p.dryRun {
		c.Infof("Dry run (retention %d days): %d file(s) (%d bytes) eligible for purge.",
			res.RetentionDays, res.PurgedFiles, res.ReclaimedBytes)
		return nil
	}

	c.Successf("Purged %d file(s) (%d bytes reclaimed, retention %d days).",
		res.PurgedFiles, res.ReclaimedBytes, res.RetentionDays)
	return nil
}
