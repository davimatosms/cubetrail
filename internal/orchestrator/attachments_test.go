package orchestrator

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/models"
)

const tinyPNG = "\x89PNG\r\n\x1a\n0000"

func (f *fixture) attach(t *testing.T, name, content string) string {
	t.Helper()
	attachment, err := domain.NewAttachment(f.thread.ID, name, []byte(content), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := f.store.SaveAttachment(t.Context(), attachment, []byte(content)); err != nil {
		t.Fatal(err)
	}
	return attachment.ID
}

func TestAttachmentsReachTheModelThatOpensThem(t *testing.T) {
	f, model := newGatedFixture(t)
	image, text := f.attach(t, "a.png", tinyPNG), f.attach(t, "log.txt", "linha 42")
	if err := f.runner.Send(t.Context(), f.thread.ID, "", image, text); err != nil {
		t.Fatal(err)
	}
	request := <-model.asked // The model of the fixture opens only text.
	last := request.Messages[len(request.Messages)-1]
	if len(last.Files) != 0 || !strings.Contains(last.Content, "cannot open") || !strings.Contains(last.Content, "linha 42") {
		t.Fatalf("got %+v", last)
	}
	// Used once, a file does not go to another message, and here it goes to the queue.
	var refused *domain.ValidationError
	if err := f.runner.Send(t.Context(), f.thread.ID, "x", image); !errors.As(err, &refused) || len(f.queue(t)) != 0 {
		t.Fatalf("got %v", err)
	}
	queued := f.attach(t, "b.txt", "da fila")
	if err := f.runner.Send(t.Context(), f.thread.ID, "", queued); err != nil {
		t.Fatal(err)
	}
	model.release <- llm.Response{Text: "r1"}
	request = <-model.asked
	if last := request.Messages[len(request.Messages)-1]; !strings.Contains(last.Content, "da fila") {
		t.Fatalf("got %+v", last)
	}
	model.release <- llm.Response{Text: "r2"}
	f.waitUntilIdle(t)

	loaded, err := f.runner.loadAttachments(t.Context(), f.messages(t), models.Selection{SeesImages: true}, 1000)
	if err != nil || loaded[image].file == nil || string(loaded[image].file.Data) != tinyPNG {
		t.Fatalf("got %+v, %v", loaded[image], err)
	}
}

func TestDroppedMessageLosesItsFiles(t *testing.T) {
	f, model := newGatedFixture(t)
	f.send(t, "um")
	<-model.asked
	id := f.attach(t, "a.txt", "x")
	if err := f.runner.Send(t.Context(), f.thread.ID, "", id); err != nil {
		t.Fatal(err)
	}
	if err := f.runner.DropQueued(t.Context(), f.thread.ID, f.queue(t)[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.store.Attachment(t.Context(), id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
	f.runner.Stop(f.thread.ID)
}

func TestAttachmentTypeComesFromTheContent(t *testing.T) {
	for content, want := range map[string]string{
		tinyPNG: "image/png", "%PDF-1.7": domain.MediaTypePDF, "<html><script>": domain.MediaTypeText, "<svg xmlns=''>": domain.MediaTypeText, "olá": domain.MediaTypeText, "PK\x03\x04\x00\xff": "", "": "",
	} {
		got, err := domain.NewAttachment("t", "../x/a.png", []byte(content), time.Now())
		if got.MediaType != want || (err == nil) != (want != "") || err == nil && got.Name != "a.png" {
			t.Errorf("%q: got %+v, %v", content, got, err)
		}
	}
}
