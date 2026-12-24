package orchestrator

import (
	"context"
	"fmt"
	"strings"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/models"
	"github.com/davimatosms/cubetrail/internal/tools"
)

const (
	// maxAttachedText bounds, in characters, the text of one file sent with every request.
	maxAttachedText = 40_000
	// maxAttachedBytes bounds the images and PDFs of one request. Providers refuse about 20 MB
	// after encoding, and the most recent ones matter more.
	maxAttachedBytes = 14 << 20
	// attachedFileTokens is a rough cost of an image or a PDF in the history.
	attachedFileTokens = 1_500
)

// attachedFile is what the model gets for one attachment: a file or an explanation.
type attachedFile struct {
	file *llm.File
	text string
}

// loadAttachments reads the files of the history, by attachment. A text is shortened to fit
// in historyLimit.
func (r *Runner) loadAttachments(ctx context.Context, history []domain.Message, selection models.Selection, historyLimit int) (map[string]attachedFile, error) {
	loaded := map[string]attachedFile{}
	remaining := maxAttachedBytes
	for index := len(history) - 1; index >= 0; index-- {
		if history[index].Role != domain.RoleUser {
			continue // The picture of a tool is only for the user.
		}
		for _, attachment := range history[index].Attachments {
			isText := attachment.MediaType == domain.MediaTypeText
			switch {
			case attachment.IsImage() && !selection.SeesImages, attachment.MediaType == domain.MediaTypePDF && !selection.ReadsPDFs:
				loaded[attachment.ID] = attachedFile{text: fmt.Sprintf("[The user attached %q, but this model cannot open this type of file. Say so if it matters]", attachment.Name)}
				continue
			case !isText && attachment.Size > remaining:
				loaded[attachment.ID] = attachedFile{text: fmt.Sprintf("[The user attached %q earlier. It is no longer included, ask for it again if you need it]", attachment.Name)}
				continue
			}
			_, content, err := r.Store.Attachment(ctx, attachment.ID)
			if err != nil {
				return nil, err
			}
			if isText {
				loaded[attachment.ID] = attachedFile{text: fmt.Sprintf("[File attached by the user: %q]\n%s\n[End of the file]", attachment.Name, tools.Truncate(string(content), min(maxAttachedText, maxPieceSize(historyLimit))))}
				continue
			}
			remaining -= attachment.Size
			loaded[attachment.ID] = attachedFile{
				file: &llm.File{Name: attachment.Name, MediaType: attachment.MediaType, Data: content},
				text: fmt.Sprintf("[Attached: %q]", attachment.Name),
			}
		}
	}
	return loaded, nil
}

// userPrompt is a message of the user with its attachments.
func userPrompt(message domain.Message, attached map[string]attachedFile) llm.Message {
	prompt := llm.Message{Role: llm.RoleUser}
	var parts []string
	if message.Content != "" {
		parts = append(parts, message.Content)
	}
	for _, attachment := range message.Attachments {
		loaded := attached[attachment.ID]
		parts = append(parts, loaded.text)
		if loaded.file != nil {
			prompt.Files = append(prompt.Files, *loaded.file)
		}
	}
	prompt.Content = strings.Join(parts, "\n\n")
	return prompt
}
