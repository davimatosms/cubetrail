package llm

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestEachProviderReceivesFilesInItsFormat(t *testing.T) {
	image := File{Name: "a.png", MediaType: "image/png", Data: []byte("png")}
	pdf := File{Name: "b.pdf", MediaType: "application/pdf", Data: []byte("pdf")}
	request := func(files ...File) Request {
		return Request{Messages: []Message{{Role: RoleUser, Content: "veja", Files: files}}}
	}
	anthropic, _ := newAnthropicRequest(request(image, pdf))
	for name, test := range map[string]struct {
		sent any
		want []string
	}{
		"anthropic": {anthropic, []string{`{"type":"image","source":{"type":"base64","media_type":"image/png","data":"cG5n"}}`, `{"type":"document","source":{"type":"base64","media_type":"application/pdf","data":"cGRm"}}`}},
		"gemini":    {newGeminiRequest(request(image, pdf)), []string{`{"inlineData":{"mimeType":"image/png","data":"cG5n"}}`, `"mimeType":"application/pdf"`}},
		"openai":    {newOpenAIRequest(request(image)), []string{`{"type":"image_url","image_url":{"url":"data:image/png;base64,cG5n"}}`, `{"type":"text","text":"veja"}`}},
		"responses": {newResponsesRequest(request(image)), []string{`{"type":"input_image","image_url":"data:image/png;base64,cG5n"}`, `{"type":"input_text","text":"veja"}`}},
		"only text": {newOpenAIRequest(request()), []string{`"content":"veja"`}},
	} {
		body, err := json.Marshal(test.sent)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range test.want {
			if !strings.Contains(string(body), want) {
				t.Errorf("%s: missing %s in %s", name, want, body)
			}
		}
	}
}
