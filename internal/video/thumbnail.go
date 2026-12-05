package video

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/lrstanley/go-ytdlp"
)

// TODO: This selects less-than-ideal images for recipes a lot of the time since Tiktok just provides
// the first frame of the video as the thumbnail. Figure out a better path for this later.

const (
	thumbnailFormat         = "jpg"
	thumbnailOutputTemplate = "thumbnail:thumbnail.%(ext)s"
	thumbnailFilename       = "thumbnail." + thumbnailFormat
)

func (e *Extraction) extractThumbnail(ctx context.Context) string {
	if e.Source.Thumbnail == "" {
		slog.DebugContext(ctx, "video has no thumbnail, skipping")
		return ""
	}

	path, err := e.downloadThumbnail(ctx)
	if err != nil {
		slog.WarnContext(ctx, "could not download video thumbnail", slog.Any("error", err))
		return ""
	}

	return path
}

func (e *Extraction) downloadThumbnail(ctx context.Context) (string, error) {
	if err := e.run(ctx, thumbnailCommand(e.baseCmd)); err != nil {
		return "", err
	}

	path := e.workdir.Join(mediaDir, thumbnailFilename)
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("yt-dlp did not write a thumbnail: %w", err)
	}

	return path, nil
}

func thumbnailCommand(cmd *ytdlp.Command) *ytdlp.Command {
	return cmd.Clone().
		SkipDownload().
		WriteThumbnail().
		ConvertThumbnails(thumbnailFormat).
		Output(thumbnailOutputTemplate)
}
