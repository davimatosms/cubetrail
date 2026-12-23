package apps

// Ways to connect an app of the catalog.
const (
	AccessLogin     = "login"      // The browser is enough.
	AccessOwnClient = "own_client" // The user creates an OAuth client in the app first.
	AccessToken     = "token"      // The user pastes a token created in the app.
	AccessNone      = "none"       // The server is on this computer and asks for nothing.
)

// CatalogApp is an app whose maker runs the MCP server.
type CatalogApp struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	// Access lists the ways that work, the simplest first.
	Access []string `json:"access"`
	Note   string   `json:"note,omitempty"`
	Docs   string   `json:"docs"` // Where the maker publishes the address.

	// scopes narrows what the login asks for. Empty asks for what the server suggests.
	scopes []string
}

const (
	googleDocs  = "https://developers.google.com/workspace/guides/configure-mcp-servers"
	googleNote  = "O Google exige um projeto seu no Google Cloud, com o serviço MCP ativado e um cliente OAuth."
	googleScope = "https://www.googleapis.com/auth/"
)

// Catalog has only addresses published by the maker of each app. Checked on 2026-12-23:
// every address on the internet answered and its login metadata was read.
func Catalog() []CatalogApp {
	return []CatalogApp{
		{
			Name: "GitHub", URL: "https://api.githubcopilot.com/mcp/", Access: []string{AccessToken, AccessOwnClient},
			Note: "Cole um token de acesso pessoal criado no GitHub, só com as permissões que os agentes precisam.",
			Docs: "https://docs.github.com/en/copilot/how-tos/provide-context/use-mcp/set-up-the-github-mcp-server",
		},
		{
			Name: "Google Calendar", URL: "https://calendarmcp.googleapis.com/mcp/v1", Access: []string{AccessOwnClient}, Note: googleNote, Docs: googleDocs,
			scopes: []string{googleScope + "calendar.calendarlist.readonly", googleScope + "calendar.events.freebusy", googleScope + "calendar.events"},
		},
		{
			Name: "Slack", URL: "https://mcp.slack.com/mcp", Access: []string{AccessOwnClient},
			Note: "Crie um app interno no Slack, ative o servidor MCP nele e cadastre http://127.0.0.1 como endereço de retorno.",
			Docs: "https://docs.slack.dev/ai/slack-mcp-server/connect-to-harnesses",
		},
		{Name: "Notion", URL: "https://mcp.notion.com/mcp", Access: []string{AccessLogin}, Docs: "https://developers.notion.com/docs/mcp"},
		{
			Name: "Trello", URL: "https://mcp.trello.com/v1", Access: []string{AccessLogin},
			Docs: "https://support.atlassian.com/trello/docs/connect-trello-to-ai-assistants-with-trello-mcp/",
		},
		{
			Name: "Google Drive", URL: "https://drivemcp.googleapis.com/mcp/v1", Access: []string{AccessOwnClient}, Note: googleNote, Docs: googleDocs,
			scopes: []string{googleScope + "drive.readonly", googleScope + "drive.file"},
		},
		{
			Name: "Gmail", URL: "https://gmailmcp.googleapis.com/mcp/v1", Access: []string{AccessOwnClient}, Note: googleNote, Docs: googleDocs,
			scopes: []string{googleScope + "gmail.readonly", googleScope + "gmail.compose", googleScope + "gmail.modify"},
		},
		{
			Name: "Figma", URL: "http://127.0.0.1:3845/mcp", Access: []string{AccessNone},
			Note: "Ative o servidor MCP no app do Figma para computador. O servidor online do Figma só aceita programas aprovados por ele.",
			Docs: "https://developers.figma.com/docs/figma-mcp-server/local-server-installation/",
		},
		{
			Name: "Jira", URL: "https://mcp.atlassian.com/v2/mcp", Access: []string{AccessLogin}, Note: "O mesmo servidor da Atlassian atende o Confluence.",
			Docs: "https://support.atlassian.com/atlassian-rovo-mcp-server/docs/configuring-oauth-2-1",
		},
		{Name: "Linear", URL: "https://mcp.linear.app/mcp", Access: []string{AccessLogin}, Docs: "https://linear.app/docs/mcp"},
	}
}

// loginScopes chooses what to ask for, given what the server suggests.
func loginScopes(address string, suggested []string) []string {
	for _, app := range Catalog() {
		if app.URL == address && len(app.scopes) > 0 {
			return app.scopes
		}
	}
	return suggested
}
