package tools

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/workspace"
)

const (
	maxLinesPerRead    = 400
	maxLineBytes       = 1 << 20
	maxListedEntries   = 300
	maxSearchMatches   = 100
	maxSearchFileBytes = 1 << 20
	maxMatchRunes      = 200
	binaryProbeBytes   = 8 << 10
)

var errSearchLimit = errors.New("limite de resultados")

// withFiles opens the agent's folder for the duration of one operation.
func withFiles[T any](scope Scope, use func(*workspace.Files) (T, error)) (T, error) {
	var none T
	if scope.Dir == "" {
		return none, ErrNoProject
	}
	files, err := workspace.OpenFiles(scope.Dir)
	if err != nil {
		return none, err
	}
	defer files.Close()
	return use(files)
}

// readCall builds a call that only reads. Files with secrets always need approval.
func readCall(scope Scope, title, name string, run func(ctx context.Context, files *workspace.Files, name string) (string, error)) (Call, error) {
	return withFiles(scope, func(files *workspace.Files) (Call, error) {
		name, err := files.Relative(name)
		if err != nil {
			return Call{}, err
		}
		risk := RiskFollowsPolicy
		if files.HoldsSecret(name) {
			risk = RiskAlwaysAsk
		}
		return Call{
			Title: title + " " + name, Action: domain.ActionReadFiles, Risk: risk, Details: map[string]string{"path": name},
			Run: func(ctx context.Context) (string, error) {
				return withFiles(scope, func(files *workspace.Files) (string, error) {
					if risk != RiskAlwaysAsk && files.HoldsSecret(name) {
						return "", errors.New("o arquivo mudou depois da verificação, tente de novo")
					}
					return run(ctx, files, name)
				})
			},
		}, nil
	})
}

// ReadFile shows part of a text file.
type ReadFile struct{}

// Spec implements Tool.
func (ReadFile) Spec() Spec {
	return Spec{
		Name:    "fs_read",
		Summary: "Lê um arquivo de texto do projeto. Cada linha vem com o número e uma tabulação, que não fazem parte do arquivo",
		Schema: json.RawMessage(`{"type":"object","properties":{
			"path":{"type":"string","description":"Caminho a partir da pasta do projeto"},
			"start_line":{"type":"integer","description":"Primeira linha, a partir de 1"},
			"end_line":{"type":"integer","description":"Última linha"}},"required":["path"]}`),
		Core: true,
	}
}

// Prepare implements Tool.
func (ReadFile) Prepare(_ context.Context, scope Scope, raw json.RawMessage) (Call, error) {
	arguments, err := decodeArguments[struct {
		Path      string `json:"path"`
		StartLine int    `json:"start_line"`
		EndLine   int    `json:"end_line"`
	}](raw)
	if err != nil {
		return Call{}, err
	}
	first := max(arguments.StartLine, 1)
	last := arguments.EndLine
	if last <= 0 {
		last = first + maxLinesPerRead - 1
	}
	if last < first {
		return Call{}, errors.New("end_line vem antes de start_line")
	}
	last = min(last, first+maxLinesPerRead-1)
	return readCall(scope, "Ler", arguments.Path, func(_ context.Context, files *workspace.Files, name string) (string, error) {
		return readLines(files, name, first, last)
	})
}

func readLines(files *workspace.Files, name string, first, last int) (string, error) {
	file, err := openText(files, name)
	if err != nil {
		return "", err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(nil, maxLineBytes)
	var output strings.Builder
	number := 0
	for scanner.Scan() {
		number++
		if number > last {
			fmt.Fprintf(&output, "[há mais linhas: use start_line=%d]\n", number)
			break
		}
		if number >= first {
			fmt.Fprintf(&output, "%d\t%s\n", number, scanner.Text())
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("ler %s: %w", name, err)
	}
	if output.Len() == 0 {
		return fmt.Sprintf("[nada para mostrar: o arquivo tem %d linhas]", number), nil
	}
	return output.String(), nil
}

// openText opens a regular text file, positioned at the beginning.
func openText(files *workspace.Files, name string) (fs.File, error) {
	info, err := files.Stat(name) // Checked first because opening a named pipe would block.
	if err != nil {
		return nil, explainFileError(name, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s não é um arquivo de texto", name)
	}
	file, err := files.Open(name)
	if err != nil {
		return nil, explainFileError(name, err)
	}
	probe := make([]byte, binaryProbeBytes)
	read, err := io.ReadFull(file, probe)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, errors.Join(explainFileError(name, err), file.Close())
	}
	if bytes.IndexByte(probe[:read], 0) >= 0 {
		return nil, errors.Join(fmt.Errorf("%s é um arquivo binário", name), file.Close())
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return file, nil
}

func explainFileError(name string, err error) error {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("%s não existe", name)
	case errors.Is(err, fs.ErrPermission):
		return fmt.Errorf("sem permissão para abrir %s", name)
	default:
		return fmt.Errorf("abrir %s: %w", name, err)
	}
}

// ListFolder shows what is directly inside a folder.
type ListFolder struct{}

// Spec implements Tool.
func (ListFolder) Spec() Spec {
	return Spec{
		Name:    "fs_list",
		Summary: "Lista os arquivos e as pastas de uma pasta do projeto",
		Schema:  json.RawMessage(`{"type":"object","properties":{"path":{"type":"string","description":"Vazio para a pasta principal"}}}`),
		Core:    true,
	}
}

// Prepare implements Tool.
func (ListFolder) Prepare(_ context.Context, scope Scope, raw json.RawMessage) (Call, error) {
	arguments, err := decodeArguments[struct {
		Path string `json:"path"`
	}](raw)
	if err != nil {
		return Call{}, err
	}
	return readCall(scope, "Listar", arguments.Path, func(_ context.Context, files *workspace.Files, name string) (string, error) {
		entries, err := fs.ReadDir(files.FS(), name)
		if err != nil {
			return "", explainFileError(name, err)
		}
		if len(entries) == 0 {
			return "[pasta vazia]", nil
		}
		var output strings.Builder
		for index, entry := range entries {
			if index == maxListedEntries {
				fmt.Fprintf(&output, "[mais %d itens]\n", len(entries)-index)
				break
			}
			output.WriteString(entry.Name())
			if entry.IsDir() {
				output.WriteByte('/')
			}
			output.WriteByte('\n')
		}
		return output.String(), nil
	})
}

// SearchFiles finds lines by regular expression, or files by name.
type SearchFiles struct{}

// Spec implements Tool.
func (SearchFiles) Spec() Spec {
	return Spec{
		Name:    "fs_search",
		Summary: "Procura no projeto por expressão regular, ou lista os arquivos que combinam com um nome. Ignora pastas geradas e arquivos com segredos",
		Schema: json.RawMessage(`{"type":"object","properties":{
			"pattern":{"type":"string","description":"Expressão regular (RE2). Vazio lista os arquivos"},
			"path":{"type":"string","description":"Pasta onde procurar"},
			"file_name":{"type":"string","description":"Filtro do nome do arquivo, como *.go"}}}`),
		Core: true,
	}
}

// Prepare implements Tool.
func (SearchFiles) Prepare(_ context.Context, scope Scope, raw json.RawMessage) (Call, error) {
	arguments, err := decodeArguments[struct {
		Pattern  string `json:"pattern"`
		Path     string `json:"path"`
		FileName string `json:"file_name"`
	}](raw)
	if err != nil {
		return Call{}, err
	}
	if arguments.Pattern == "" && arguments.FileName == "" {
		return Call{}, errors.New("informe pattern, file_name ou os dois")
	}
	expression, err := regexp.Compile(arguments.Pattern)
	if err != nil {
		return Call{}, fmt.Errorf("expressão regular inválida: %w", err)
	}
	if _, err := path.Match(arguments.FileName, ""); err != nil {
		return Call{}, fmt.Errorf("file_name inválido: %w", err)
	}
	return readCall(scope, "Procurar em", arguments.Path, func(ctx context.Context, files *workspace.Files, start string) (string, error) {
		search := fileSearch{files: files, fileName: arguments.FileName}
		if arguments.Pattern != "" {
			search.expression = expression
		}
		return search.run(ctx, start)
	})
}

type fileSearch struct {
	files      *workspace.Files
	fileName   string
	expression *regexp.Regexp // Nil to list the files only.
	output     strings.Builder
	matches    int
}

func (s *fileSearch) run(ctx context.Context, start string) (string, error) {
	err := s.files.WalkSource(start, func(name string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if s.fileName != "" {
			if matched, _ := path.Match(s.fileName, path.Base(name)); !matched {
				return nil
			}
		}
		if s.expression == nil {
			return s.add(name)
		}
		return s.searchFile(name)
	})
	if errors.Is(err, errSearchLimit) {
		s.output.WriteString("[há mais resultados: refine a busca]\n")
	} else if err != nil {
		return "", explainFileError(start, err)
	}
	if s.matches == 0 {
		return "[nenhum resultado]", nil
	}
	return s.output.String(), nil
}

func (s *fileSearch) searchFile(name string) error {
	info, err := s.files.Stat(name)
	if err != nil || info.Size() > maxSearchFileBytes {
		return nil
	}
	content, err := s.files.ReadFile(name)
	if err != nil || bytes.IndexByte(content, 0) >= 0 || !utf8.Valid(content) {
		return nil // Unreadable and binary files simply do not match.
	}
	number := 0
	for line := range strings.Lines(string(content)) {
		number++
		line = strings.TrimRight(line, "\r\n")
		if !s.expression.MatchString(line) {
			continue
		}
		if runes := []rune(line); len(runes) > maxMatchRunes {
			line = string(runes[:maxMatchRunes]) + "…"
		}
		if err := s.add(fmt.Sprintf("%s:%d: %s", name, number, strings.TrimSpace(line))); err != nil {
			return err
		}
	}
	return nil
}

func (s *fileSearch) add(result string) error {
	if s.matches == maxSearchMatches {
		return errSearchLimit
	}
	s.matches++
	s.output.WriteString(result + "\n")
	return nil
}
