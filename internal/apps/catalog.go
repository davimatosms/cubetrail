package apps

// Ways to connect an app of the catalog.
const (
	AccessLogin     = "login"      // The browser is enough.
	AccessCode      = "code"       // The user pastes a code of CubeTrail on the page of the app.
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
	// Steps is what the user prepares in the app before connecting.
	Steps []SetupStep `json:"steps,omitempty"`
	// ContentURL is where the user chooses what CubeTrail can open, after connecting.
	ContentURL string `json:"content_url,omitempty"`

	// scopes narrows what the login asks for. Empty asks for what the server suggests.
	scopes []string
}

// SetupStep is one thing to do outside CubeTrail. URL is optional.
type SetupStep struct {
	Text string `json:"text"`
	URL  string `json:"url,omitempty"`
}

var googleSteps = []SetupStep{
	{Text: "Open the personal setup of Google Cloud and follow it with the account you want to connect.", URL: "https://console.cloud.google.com/auth/overview/personal?apis=ws,wsmcp&clientType=desktop&isAgent=true"},
	{Text: "Copy the Client ID and the Client secret it gives you, and paste them below."},
}

var slackSteps = []SetupStep{
	{Text: "Create an app in your Slack workspace. An administrator may have to approve it.", URL: "https://api.slack.com/apps?new_app=1"},
	{Text: "In Agents, turn on Slack Model Context Protocol (MCP) Server."},
	{Text: "In OAuth & Permissions, add http://127.0.0.1 to Redirect URLs and choose the user scopes.", URL: "https://docs.slack.dev/ai/slack-mcp-server/"},
	{Text: "In Basic Information, copy the Client ID and the Client Secret, and paste them below."},
}

const (
	githubURL   = "https://api.githubcopilot.com/mcp/"
	googleDocs  = "https://developers.google.com/workspace/guides/configure-mcp-servers"
	googleNote  = "Google asks each person to create their own access. You do this once."
	googleScope = "https://www.googleapis.com/auth/"
)

// Catalog has only addresses published by the maker of each app. Checked on 2026-12-23:
// every address on the internet answered and its login metadata was read.
func Catalog() []CatalogApp {
	return []CatalogApp{
		{
			Name: "GitHub", URL: githubURL, Access: []string{AccessCode, AccessToken},
			ContentURL: "https://github.com/apps/" + githubAppName + "/installations/new",
			Docs:       "https://docs.github.com/en/copilot/how-tos/provide-context/use-mcp/set-up-the-github-mcp-server",
		},
		{
			Name: "Google Calendar", URL: "https://calendarmcp.googleapis.com/mcp/v1", Access: []string{AccessOwnClient}, Note: googleNote, Steps: googleSteps, Docs: googleDocs,
			scopes: []string{googleScope + "calendar.calendarlist.readonly", googleScope + "calendar.events.freebusy", googleScope + "calendar.events"},
		},
		{
			Name: "Slack", URL: "https://mcp.slack.com/mcp", Access: []string{AccessOwnClient},
			Note: "Slack only accepts apps created inside your own workspace.", Steps: slackSteps,
			Docs: "https://docs.slack.dev/ai/slack-mcp-server/connect-to-harnesses",
		},
		{Name: "Notion", URL: "https://mcp.notion.com/mcp", Access: []string{AccessLogin}, Docs: "https://developers.notion.com/docs/mcp"},
		{
			Name: "Trello", URL: "https://mcp.trello.com/v1", Access: []string{AccessLogin},
			Docs: "https://support.atlassian.com/trello/docs/connect-trello-to-ai-assistants-with-trello-mcp/",
		},
		{
			Name: "Google Drive", URL: "https://drivemcp.googleapis.com/mcp/v1", Access: []string{AccessOwnClient}, Note: googleNote, Steps: googleSteps, Docs: googleDocs,
			scopes: []string{googleScope + "drive.readonly", googleScope + "drive.file"},
		},
		{
			Name: "Gmail", URL: "https://gmailmcp.googleapis.com/mcp/v1", Access: []string{AccessOwnClient}, Note: googleNote, Steps: googleSteps, Docs: googleDocs,
			scopes: []string{googleScope + "gmail.readonly", googleScope + "gmail.compose", googleScope + "gmail.modify"},
		},
		{
			Name: "Figma", URL: "http://127.0.0.1:3845/mcp", Access: []string{AccessNone},
			Note: "Enable the MCP server in the Figma desktop app. Figma's online server only accepts programs it has approved.",
			Docs: "https://developers.figma.com/docs/figma-mcp-server/local-server-installation/",
		},
		{
			Name: "Jira", URL: "https://mcp.atlassian.com/v2/mcp", Access: []string{AccessLogin}, Note: "The same Atlassian server also covers Confluence.",
			Docs: "https://support.atlassian.com/atlassian-rovo-mcp-server/docs/configuring-oauth-2-1",
		},
		{Name: "Linear", URL: "https://mcp.linear.app/mcp", Access: []string{AccessLogin}, Docs: "https://linear.app/docs/mcp"},
		{Name: "Sentry", URL: "https://mcp.sentry.dev/mcp", Access: []string{AccessLogin}, Docs: "https://docs.sentry.io/ai/mcp/"},
		{Name: "Stripe", URL: "https://mcp.stripe.com", Access: []string{AccessLogin}, Docs: "https://docs.stripe.com/mcp"},
		{Name: "Vercel", URL: "https://mcp.vercel.com", Access: []string{AccessLogin}, Docs: "https://vercel.com/docs/agent-resources/vercel-mcp"},
		{Name: "Airtable", URL: "https://mcp.airtable.com/mcp", Access: []string{AccessLogin}, Docs: "https://support.airtable.com/docs/using-the-airtable-mcp-server"},
		{Name: "Supabase", URL: "https://mcp.supabase.com/mcp", Access: []string{AccessLogin}, Docs: "https://supabase.com/docs/guides/ai-tools/mcp"},
		{Name: "Miro", URL: "https://mcp.miro.com", Access: []string{AccessLogin}, Docs: "https://developers.miro.com/docs/connecting-to-miro-mcp"},
		{Name: "Zapier", URL: "https://mcp.zapier.com/api/mcp/mcp", Access: []string{AccessLogin}, Docs: "https://docs.zapier.com/mcp/home"},
		{Name: "Dropbox", URL: "https://mcp.dropbox.com/mcp", Access: []string{AccessLogin}, Docs: "https://help.dropbox.com/integrations/connect-dropbox-mcp-server"},
		{Name: "Neon", URL: "https://mcp.neon.tech/mcp", Access: []string{AccessLogin}, Docs: "https://neon.com/docs/ai/neon-mcp-server"},
		{Name: "Intercom", URL: "https://mcp.intercom.com/mcp", Access: []string{AccessLogin}, Docs: "https://developers.intercom.com/docs/guides/mcp"},
		{Name: "GitLab", URL: "https://gitlab.com/api/v4/mcp", Access: []string{AccessLogin}, Docs: "https://docs.gitlab.com/user/model_context_protocol/mcp_server/"},
		{Name: "Cloudflare", URL: "https://mcp.cloudflare.com/mcp", Access: []string{AccessLogin}, Docs: "https://developers.cloudflare.com/agents/model-context-protocol/cloudflare/servers-for-cloudflare/"},
		{Name: "ClickUp", URL: "https://mcp.clickup.com/mcp", Access: []string{AccessLogin}, Docs: "https://developer.clickup.com/docs/connect-an-ai-assistant-to-clickups-mcp-server"},
		{Name: "Hugging Face", URL: "https://huggingface.co/mcp", Access: []string{AccessNone, AccessToken}, Note: "Without a sign-in it only reaches public content. Paste a Hugging Face token to include yours.", Docs: "https://huggingface.co/docs/hub/agents-mcp"},
		{Name: "Webflow", URL: "https://mcp.webflow.com/mcp", Access: []string{AccessLogin}, Docs: "https://developers.webflow.com/mcp/reference/getting-started"},
		{Name: "Todoist", URL: "https://ai.todoist.net/mcp", Access: []string{AccessLogin}, Docs: "https://developer.todoist.com/api/v1/"},
		{Name: "PayPal", URL: "https://mcp.paypal.com/mcp", Access: []string{AccessLogin}, Docs: "https://developer.paypal.com/ai-tools/mcp-server"},
		{Name: "Confluence", URL: "https://mcp.atlassian.com/v2/mcp", Access: []string{AccessLogin}, Note: "The same Atlassian server also covers Jira.", Docs: "https://support.atlassian.com/atlassian-rovo-mcp-server/docs/configuring-oauth-2-1"},
		{Name: "Netlify", URL: "https://netlify-mcp.netlify.app/mcp", Access: []string{AccessLogin}, Docs: "https://docs.netlify.com/build/build-with-ai/netlify-mcp-server/"},
		{Name: "PostHog", URL: "https://mcp.posthog.com/mcp", Access: []string{AccessLogin}, Docs: "https://posthog.com/docs/model-context-protocol"},
		{Name: "Postman", URL: "https://mcp.postman.com/mcp", Access: []string{AccessLogin}, Docs: "https://learning.postman.com/docs/reference/postman-api/postman-mcp-server/overview/"},
		{Name: "Prisma", URL: "https://mcp.prisma.io/mcp", Access: []string{AccessLogin}, Docs: "https://www.prisma.io/docs/ai/tools/mcp-server"},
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
