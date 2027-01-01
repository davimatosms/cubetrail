// Command publish-agent adds to the community an agent that the owner of the project approved.
//
//	go run ./cmd/publish-agent 123        shows the agent sent in issue 123
//	go run ./cmd/publish-agent 123 yes    also writes it to community/agents.json
//
// The agent only appears in the app after the file reaches the main branch.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"

	"github.com/davimatosms/cubetrail/internal/community"
	"github.com/davimatosms/cubetrail/internal/domain"
)

const listFile = "community/agents.json"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || len(args) > 2 || (len(args) == 2 && args[1] != "yes") {
		return errors.New("use: publish-agent <issue number> [yes]")
	}
	number, err := strconv.Atoi(args[0])
	if err != nil {
		return errors.New("the issue must be a number")
	}
	answer, err := exec.Command("gh", "api", fmt.Sprintf("repos/davimatosms/cubetrail/issues/%d", number)).Output()
	if err != nil {
		return fmt.Errorf("read the issue: %w", err)
	}
	var issue struct {
		Body string
		User struct{ Login string }
	}
	if err := json.Unmarshal(answer, &issue); err != nil {
		return fmt.Errorf("read the issue: %w", err)
	}
	agent, err := readAgent(issue.Body, issue.User.Login)
	if err != nil {
		return err
	}
	fmt.Printf("%s, by %s\n%s\n\n%s\n", agent.Name, agent.Author, agent.Role, visible(agent.Instructions))
	for _, skill := range agent.Skills {
		fmt.Printf("\nSkill %s: %s\n%s\n", skill.Name, visible(skill.Description), visible(skill.Steps))
	}
	if agent.HasSecret() {
		fmt.Println("\nATTENTION: a text seems to have a password or a key.")
	}
	if len(args) == 1 {
		return nil
	}
	current, err := os.ReadFile(listFile)
	if err != nil {
		return err
	}
	updated, err := addTo(current, agent)
	if err != nil {
		return err
	}
	return os.WriteFile(listFile, updated, 0o644)
}

// readAgent takes the author from GitHub, never from the text.
func readAgent(body, author string) (community.Agent, error) {
	_, rest, hasStart := strings.Cut(strings.ReplaceAll(body, "\r\n", "\n"), "```json\n")
	content, _, hasEnd := strings.Cut(rest, "\n```")
	if !hasStart || !hasEnd {
		return community.Agent{}, errors.New("the issue has no agent")
	}
	var file community.File
	decoder := json.NewDecoder(strings.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&file); err != nil {
		return community.Agent{}, fmt.Errorf("read the agent: %w", err)
	}
	agent := community.Agent{File: file, ID: strings.ToLower(author) + "-" + domain.Slugify(file.Name), Author: author}
	return agent, errors.Join(agent.Validate(), file.CheckOriginal())
}

// addTo puts a new version of the same agent in the place of the old one.
func addTo(list []byte, agent community.Agent) ([]byte, error) {
	var agents []community.Agent
	if err := json.Unmarshal(list, &agents); err != nil {
		return nil, fmt.Errorf("read %s: %w", listFile, err)
	}
	if index := slices.IndexFunc(agents, func(other community.Agent) bool { return other.ID == agent.ID }); index >= 0 {
		agents[index] = agent
	} else {
		agents = append(agents, agent)
	}
	var updated bytes.Buffer
	encoder := json.NewEncoder(&updated)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(agents)
	return updated.Bytes(), err
}

// visible shows the characters that could hide text from who reviews it.
func visible(text string) string {
	return strings.Map(func(char rune) rune {
		if char == '\n' || strconv.IsPrint(char) {
			return char
		}
		return '�'
	}, text)
}
