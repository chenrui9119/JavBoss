package screenshot

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"

	"javboss/internal/db"
	"javboss/internal/models"
)

var active atomic.Pointer[queue]

// Start configures and starts thumbnail generation. Call once before consumers.
// An empty directory disables the queue; CaptureFile remains available.
// queueDataDir records the data directory so ThumbnailExists can probe videos
// without going through the worker queue.
var queueDataDir string

// ThumbnailExists reports whether the video already has a generated screenshot.
func ThumbnailExists(videoID int64) bool {
	if queueDataDir == "" {
		return false
	}
	entries, err := os.ReadDir(filepath.Join(queueDataDir, "video", strconv.FormatInt(videoID, 10), "screenshot"))
	return err == nil && len(entries) > 0
}

func Start(ctx context.Context, dataDir string) {
	queueDataDir = dataDir
	q := newQueue(dataDir, func(ctx context.Context, id int64) (*models.Video, error) {
		return db.Default().GetVideo(ctx, id)
	})
	active.Store(q)
	q.Start(ctx)
}

// GetThumbnail reads a cached thumbnail or waits for the shared queue to generate it.
func GetThumbnail(ctx context.Context, video *models.Video) (string, error) {
	return active.Load().GetThumbnail(ctx, video)
}

// EnqueueThumbnail schedules generation, or does nothing when the queue is disabled.
func EnqueueThumbnail(video *models.Video) { active.Load().EnqueueThumbnail(video) }

// EnqueueThumbnailContext allows a scan to stop waiting for queue space without
// canceling screenshots that have already been queued.
func EnqueueThumbnailContext(ctx context.Context, video *models.Video) {
	active.Load().EnqueueThumbnailContext(ctx, video)
}

// EnqueueCloudThumbnail submits the scanned file to the independent cloud queue.
func EnqueueCloudThumbnail(video *models.Video, loc *models.VideoLocation) {
	active.Load().EnqueueCloudThumbnail(video, loc)
}
