package webpage

import (
	"io"
	"net/url"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// skipped has no text for a reader.
var skipped = map[atom.Atom]bool{
	atom.Script: true, atom.Style: true, atom.Noscript: true, atom.Template: true, atom.Svg: true, atom.Iframe: true,
	atom.Nav: true, atom.Footer: true, atom.Form: true, atom.Button: true, atom.Select: true, atom.Head: true,
}

var blocks = map[atom.Atom]string{
	atom.P: "\n\n", atom.Div: "\n", atom.Section: "\n\n", atom.Article: "\n\n", atom.Br: "\n", atom.Tr: "\n", atom.Table: "\n\n",
	atom.Ul: "\n", atom.Ol: "\n", atom.Pre: "\n\n", atom.Blockquote: "\n\n", atom.Li: "\n- ", atom.Td: " | ", atom.Th: " | ",
	atom.H1: "\n\n# ", atom.H2: "\n\n## ", atom.H3: "\n\n### ", atom.H4: "\n\n#### ",
}

// extract returns the title and the readable text, with links in Markdown.
func extract(body io.Reader, base *url.URL) (title, text string, err error) {
	document, err := html.Parse(body)
	if err != nil {
		return "", "", err
	}
	var output strings.Builder
	var walk func(node *html.Node, isPreformatted bool)
	walk = func(node *html.Node, isPreformatted bool) {
		if node.DataAtom == atom.Title && title == "" && node.FirstChild != nil {
			title = strings.Join(strings.Fields(node.FirstChild.Data), " ")
		}
		if node.Type == html.TextNode {
			if isPreformatted {
				output.WriteString(node.Data)
			} else {
				writeCollapsed(&output, node.Data)
			}
			return
		}
		if skipped[node.DataAtom] || isHidden(node) {
			if node.DataAtom == atom.Head {
				for child := range node.ChildNodes() {
					if child.DataAtom == atom.Title {
						walk(child, true)
					}
				}
			}
			return
		}
		if node.DataAtom == atom.Title {
			return
		}
		output.WriteString(blocks[node.DataAtom])
		link := linkTarget(node, base)
		if link != "" {
			output.WriteByte('[')
		}
		for child := range node.ChildNodes() {
			walk(child, isPreformatted || node.DataAtom == atom.Pre)
		}
		if link != "" {
			output.WriteString("](" + link + ")")
		}
		if strings.HasPrefix(blocks[node.DataAtom], "\n") {
			output.WriteByte('\n')
		}
	}
	walk(document, false)
	return title, tidy(output.String()), nil
}

// isHidden catches the simple ways of writing for the agent what a person does not see.
func isHidden(node *html.Node) bool {
	for _, attribute := range node.Attr {
		value := strings.ToLower(strings.ReplaceAll(attribute.Val, " ", ""))
		if attribute.Key == "hidden" || attribute.Key == "aria-hidden" && value == "true" ||
			attribute.Key == "style" && (strings.Contains(value, "display:none") || strings.Contains(value, "visibility:hidden")) {
			return true
		}
	}
	return false
}

func linkTarget(node *html.Node, base *url.URL) string {
	if node.DataAtom != atom.A {
		return ""
	}
	for _, attribute := range node.Attr {
		if attribute.Key != "href" || strings.HasPrefix(attribute.Val, "#") {
			continue
		}
		if target, err := base.Parse(attribute.Val); err == nil && (target.Scheme == "https" || target.Scheme == "http") {
			return target.String()
		}
	}
	return ""
}

func writeCollapsed(output *strings.Builder, text string) {
	words := strings.Join(strings.Fields(text), " ")
	if words == "" {
		if text != "" {
			output.WriteByte(' ')
		}
		return
	}
	if strings.TrimLeft(text, " \t\r\n") != text {
		output.WriteByte(' ')
	}
	output.WriteString(words)
	if strings.TrimRight(text, " \t\r\n") != text {
		output.WriteByte(' ')
	}
}

// tidy removes empty links, spaces at the end of lines and repeated empty lines.
func tidy(text string) string {
	var lines []string
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimRight(line, " \t")
		if strings.TrimSpace(line) == "" || strings.TrimSpace(line) == "-" {
			line = ""
			if len(lines) == 0 || lines[len(lines)-1] == "" {
				continue
			}
		}
		lines = append(lines, line)
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}
