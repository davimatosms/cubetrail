package tools

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/davimatosms/cubetrail/internal/llm"
)

const loadToolName = "load_tool"

// Toolbox holds the tools of one agent during one answer. It is not safe for concurrent use.
type Toolbox struct {
	tools  []Tool
	loaded map[string]bool
}

// NewToolbox returns a toolbox where only the core tools show their schema.
func NewToolbox(available []Tool) *Toolbox {
	return &Toolbox{tools: available, loaded: map[string]bool{}}
}

// Specs returns the tools to send with the next request.
func (b *Toolbox) Specs() []llm.ToolSpec {
	var specs []llm.ToolSpec
	hasHidden := false
	for _, tool := range b.tools {
		spec := tool.Spec()
		if spec.Core || b.loaded[spec.Name] {
			specs = append(specs, llm.ToolSpec{Name: spec.Name, Description: cmp.Or(spec.Description, spec.Summary), Schema: spec.Schema})
		} else {
			hasHidden = true
		}
	}
	if hasHidden {
		specs = append(specs, llm.ToolSpec{
			Name: loadToolName, Description: "Carrega uma ferramenta da lista de ferramentas extras, para poder usá-la em seguida",
			Schema: json.RawMessage(`{"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}`),
		})
	}
	return specs
}

// AllSpecs returns every tool with its schema, for providers that cannot load them later.
func (b *Toolbox) AllSpecs() []llm.ToolSpec {
	var specs []llm.ToolSpec
	for _, tool := range b.tools {
		spec := tool.Spec()
		specs = append(specs, llm.ToolSpec{Name: spec.Name, Description: cmp.Or(spec.Description, spec.Summary), Schema: spec.Schema})
	}
	return specs
}

// Catalog lists, one per line, the tools that must be loaded before use. It does not
// change when tools are loaded, which keeps the prompt cache valid.
func (b *Toolbox) Catalog() string {
	var catalog strings.Builder
	for _, tool := range b.tools {
		if spec := tool.Spec(); !spec.Core {
			fmt.Fprintf(&catalog, "- %s: %s\n", spec.Name, spec.Summary)
		}
	}
	return catalog.String()
}

// Prepare finds the tool and validates its arguments.
func (b *Toolbox) Prepare(ctx context.Context, scope Scope, name string, arguments json.RawMessage) (Call, error) {
	if name == loadToolName {
		return b.prepareLoad(arguments)
	}
	for _, tool := range b.tools {
		if spec := tool.Spec(); spec.Name == name {
			// A model that already knows the schema may skip load_tool.
			b.loaded[name] = true
			return tool.Prepare(ctx, scope, arguments)
		}
	}
	return Call{}, fmt.Errorf("a ferramenta %q não existe", name)
}

func (b *Toolbox) prepareLoad(raw json.RawMessage) (Call, error) {
	arguments, err := decodeArguments[struct {
		Name string `json:"name"`
	}](raw)
	if err != nil {
		return Call{}, err
	}
	for _, tool := range b.tools {
		if tool.Spec().Name == arguments.Name {
			return Call{Title: "Carregar " + arguments.Name, Risk: RiskNone, Run: func(context.Context) (string, error) {
				b.loaded[arguments.Name] = true
				return "Ferramenta pronta para uso.", nil
			}}, nil
		}
	}
	return Call{}, fmt.Errorf("a ferramenta %q não existe", arguments.Name)
}
