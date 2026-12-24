package orchestrator

import (
	"context"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/llm"
)

func TestEmptyAnswerIsTriedAgainAndThenReported(t *testing.T) {
	for name, test := range map[string]struct {
		answers []string
		status  domain.MessageStatus
		content string
	}{
		"second try": {[]string{" \n", "here"}, domain.StatusComplete, "here"},
		"always":     {[]string{"", ""}, domain.StatusFailed, "without an answer"},
	} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			f := newFixture(t, scriptedModel(func(context.Context, llm.Request, func(string)) (llm.Response, error) {
				calls++
				return llm.Response{Text: test.answers[calls-1]}, nil
			}))
			f.send(t, "hi")
			f.waitUntilIdle(t)
			messages := f.messages(t)
			if last := messages[len(messages)-1]; calls != 2 || last.Status != test.status || !strings.Contains(last.Content, test.content) {
				t.Fatalf("got %d calls and %+v", calls, last)
			}
		})
	}
}
