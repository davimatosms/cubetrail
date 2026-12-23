package ollama

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
)

// progressInterval avoids flooding the interface: Ollama reports many times per second.
const progressInterval = 250 * time.Millisecond

// DownloadStatus is the state of a download.
type DownloadStatus string

const (
	Downloading DownloadStatus = "downloading"
	Completed   DownloadStatus = "completed"
	Cancelled   DownloadStatus = "cancelled"
	Failed      DownloadStatus = "failed"
)

// Download is the progress of one model. TotalBytes grows while Ollama discovers its parts.
type Download struct {
	Model          string         `json:"model"`
	Status         DownloadStatus `json:"status"`
	CompletedBytes int64          `json:"completed_bytes"`
	TotalBytes     int64          `json:"total_bytes"`
	Error          string         `json:"error,omitempty"`
}

// Downloads runs downloads in the background, one per model, and publishes their progress.
type Downloads struct {
	client *Client
	hub    *events.Hub

	mu      sync.Mutex
	active  map[string]*activeDownload // By model name.
	closed  bool
	running sync.WaitGroup
}

type activeDownload struct {
	progress Download
	cancel   context.CancelFunc
}

// NewDownloads returns a manager without downloads. The caller must close it.
func NewDownloads(client *Client, hub *events.Hub) *Downloads {
	return &Downloads{client: client, hub: hub, active: map[string]*activeDownload{}}
}

// Start begins to download a model.
func (d *Downloads) Start(model string) error {
	model = strings.TrimSpace(model)
	if model == "" || strings.ContainsAny(model, " \t\r\n") {
		return &domain.ValidationError{Field: "model", Message: "informe o nome do modelo, como qwen3:8b"}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return errors.New("o CubeTrail está fechando")
	}
	if d.active[model] != nil {
		return fmt.Errorf("este modelo já está sendo baixado: %w", domain.ErrConflict)
	}
	ctx, cancel := context.WithCancel(context.Background())
	download := &activeDownload{progress: Download{Model: model, Status: Downloading}, cancel: cancel}
	d.active[model] = download
	d.running.Go(func() {
		defer cancel()
		d.run(ctx, download)
	})
	return nil
}

func (d *Downloads) run(ctx context.Context, download *activeDownload) {
	parts := map[string]pullStep{} // By digest: a model is made of several files.
	var published time.Time
	err := d.client.pull(ctx, download.progress.Model, func(step pullStep) {
		if step.Digest != "" {
			parts[step.Digest] = step
		}
		var completed, total int64
		for _, part := range parts {
			completed, total = completed+part.Completed, total+part.Total
		}
		d.mu.Lock()
		download.progress.CompletedBytes, download.progress.TotalBytes = completed, total
		progress := download.progress
		d.mu.Unlock()
		if time.Since(published) >= progressInterval {
			published = time.Now()
			d.publish(progress)
		}
	})

	d.mu.Lock()
	delete(d.active, download.progress.Model)
	final := download.progress
	d.mu.Unlock()
	switch {
	case err == nil:
		final.Status, final.CompletedBytes = Completed, final.TotalBytes
	case ctx.Err() != nil:
		final.Status = Cancelled
	default:
		final.Status, final.Error = Failed, err.Error()
	}
	d.publish(final)
}

func (d *Downloads) publish(progress Download) {
	d.hub.Publish(events.Event{Type: events.OllamaDownload, Payload: progress})
}

// Active lists the downloads in progress.
func (d *Downloads) Active() []Download {
	d.mu.Lock()
	defer d.mu.Unlock()
	downloads := []Download{}
	for _, download := range d.active {
		downloads = append(downloads, download.progress)
	}
	return downloads
}

// Cancel interrupts a download. Starting it again continues from where it stopped.
func (d *Downloads) Cancel(model string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	download := d.active[model]
	if download == nil {
		return fmt.Errorf("download: %w", domain.ErrNotFound)
	}
	download.cancel()
	return nil
}

// Close interrupts every download and waits for them.
func (d *Downloads) Close() {
	d.mu.Lock()
	d.closed = true
	for _, download := range d.active {
		download.cancel()
	}
	d.mu.Unlock()
	d.running.Wait()
}
