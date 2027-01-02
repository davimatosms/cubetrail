// Package community reads, checks and prepares the agents that people share with each other.
package community

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/skills"
)

const (
	// ListAddress is the list that the owner of the project approved. Each agent enters it after a review.
	ListAddress = "https://raw.githubusercontent.com/davimatosms/cubetrail/main/community/agents.json"
	newIssue    = "https://github.com/davimatosms/cubetrail/issues/new"
	rules       = "https://github.com/davimatosms/cubetrail/blob/main/community/README.md"

	fileVersion  = 1
	maxList      = 4 << 20
	fetchTimeout = 10 * time.Second
	// GitHub refuses addresses longer than about 8,000 characters.
	maxAddress = 7000
)

// File is an agent that leaves this computer. Memory, permissions, apps and model stay out,
// because they belong to who uses the agent.
type File struct {
	Version   int    `json:"cubetrail_agent"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	Color     string `json:"color"`
	Accessory string `json:"accessory"`
	// Look is absent in the files of older versions, which also ignore it in the community list.
	Look         *domain.Look `json:"look,omitempty"`
	MaxSteps     int          `json:"max_steps"`
	Instructions string       `json:"instructions"`
	Skills       []Skill      `json:"skills"`
}

// Skill is a skill of the user that the agent needs.
type Skill struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Steps       string `json:"steps"`
}

// Agent is a published agent.
type Agent struct {
	File
	ID string `json:"id"`
	// Author is the GitHub user who sent it.
	Author string `json:"author"`
}

var authorFormat = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{0,38}$`)

// IsReadable tells if this version of CubeTrail knows the format.
func (f File) IsReadable() bool { return f.Version == fileVersion }

// NewFile fills in the version.
func NewFile(file File) File {
	file.Version = fileVersion
	return file
}

// Validate checks the same things that creating the agent does.
func (f File) Validate() error {
	if !f.IsReadable() {
		return errors.New("this version of CubeTrail can't read this agent")
	}
	if _, err := domain.NewAgent(domain.Agent{Name: f.Name, Role: f.Role, Color: f.Color, Accessory: f.Accessory, Look: f.Look, MaxSteps: f.MaxSteps}, time.Now()); err != nil {
		return err
	}
	for _, skill := range f.Skills {
		if err := (skills.Skill{Name: skill.Name, Description: skill.Description, Steps: skill.Steps}).Validate(); err != nil {
			return fmt.Errorf("skill %q: %w", skill.Name, err)
		}
	}
	return nil
}

// Validate also checks who published it.
func (a Agent) Validate() error {
	if a.ID == "" || !authorFormat.MatchString(a.Author) {
		return errors.New("the agent has no valid author")
	}
	return a.File.Validate()
}

// CheckOriginal refuses an agent that comes with CubeTrail, even with another name or look.
func (f File) CheckOriginal() error {
	own := normalize(f.Instructions)
	if own == "" {
		return errors.New("write the instructions of this agent before you share it")
	}
	templates, err := memory.AgentTemplates()
	if err != nil {
		return err
	}
	for _, template := range templates {
		if own == normalize(template.Instructions) {
			return fmt.Errorf("these are the instructions of the %s that comes with CubeTrail, so everyone already has it. Make them yours, save, and then share", template.Name)
		}
	}
	return nil
}

func normalize(text string) string { return strings.ToLower(strings.Join(strings.Fields(text), " ")) }

// HasSecret tells if the texts seem to have a password or a key. It can be wrong.
func (f File) HasSecret() bool {
	texts := []string{f.Name, f.Role, f.Instructions}
	for _, skill := range f.Skills {
		texts = append(texts, skill.Description, skill.Steps)
	}
	text := strings.Join(texts, "\n")
	return domain.HideSecrets(text) != text
}

// Submission is what the user sends to GitHub, from their own account.
type Submission struct {
	URL string `json:"url"`
	// Text is what the user has to paste, when the agent doesn't fit in the address.
	Text string `json:"text,omitempty"`
}

// Submit prepares the page that asks for the review. Nothing is sent.
func (f File) Submit() (Submission, error) {
	content, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return Submission{}, fmt.Errorf("prepare the agent: %w", err)
	}
	text := "```json\n" + string(content) + "\n```\n"
	intro := "I want to share this agent. It follows the [rules](" + rules + ").\n\n"
	address := func(body string) string {
		return newIssue + "?" + url.Values{"title": {"Agent: " + f.Name}, "body": {intro + body}}.Encode()
	}
	if full := address(text); len(full) <= maxAddress {
		return Submission{URL: full}, nil
	}
	return Submission{URL: address("Paste the agent below this line. CubeTrail already copied it.\n\n"), Text: text}, nil
}

// List brings the approved agents. One that this version can't use is left out.
func List(ctx context.Context, address string) ([]Agent, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("read the community: %w", err)
	}
	request.Header.Set("User-Agent", "CubeTrail")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("read the community: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("read the community: GitHub answered %d", response.StatusCode)
	}
	var all []Agent
	if err := json.NewDecoder(io.LimitReader(response.Body, maxList)).Decode(&all); err != nil {
		return nil, fmt.Errorf("read the community: %w", err)
	}
	usable := []Agent{}
	for _, agent := range all {
		if agent.Validate() == nil {
			if agent.Skills == nil {
				agent.Skills = []Skill{}
			}
			usable = append(usable, agent)
		}
	}
	return usable, nil
}
