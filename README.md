<p align="center"><img src="design/readme/banner.jpg" alt="CubeTrail. Big climbs need good company. Four penguins walk on the snow in front of a mountain." width="100%"></p>

<p align="center">
  <img src="https://img.shields.io/badge/release-0.1.16-1C66EE" alt="Version 0.1.16">
  <img src="https://img.shields.io/badge/platform-macOS-444444" alt="macOS">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-1C9E8F" alt="MIT license"></a>
</p>

<p align="center"><b>An AI team that works on your project, from one conversation.</b><br>Free, open source, and running on your computer.</p>

<p align="center">
  <a href="https://github.com/davimatosms/cubetrail/releases/latest/download/CubeTrail.dmg">Download for Mac</a> ·
  <a href="ARCHITECTURE.md">How it works</a> ·
  <a href="docs/HISTORIA.md">Decisions</a> ·
  <a href="CONTRIBUTING.md">Contributing</a> ·
  <a href="README.pt-BR.md">Português</a>
</p>

![A conversation where the Coder agent asks to change a file, with the diff beside it](design/telas/do-app/real/01-conversation.png)

## Why CubeTrail

<table>
  <tr>
    <td width="50%" valign="top"><b>Use the AI you already have</b><br>Sign in with your Claude or ChatGPT plan. Local models and API keys also work.</td>
    <td width="50%" valign="top"><b>You decide what runs</b><br>By default, agents ask before they change files or run commands. Full access is off until you turn it on.</td>
  </tr>
  <tr>
    <td width="50%" valign="top"><b>A team, not a chatbot</b><br>Agents split the work, hand it over and pick it up again when a colleague finishes.</td>
    <td width="50%" valign="top"><b>Your project stays yours</b><br>No CubeTrail account and no server of ours. The AI and the apps you connect receive only what the agents send them.</td>
  </tr>
</table>

## See it work

<table>
  <tr>
    <td width="50%" valign="top"><img src="design/telas/do-app/real/05-activity.png" alt="Activity screen"><br><b>Activity:</b> who is working and who needs you</td>
    <td width="50%" valign="top"><img src="design/telas/do-app/real/15-plan.png" alt="An agent shows a plan and waits"><br><b>Plan mode:</b> agree on the plan before any change</td>
  </tr>
  <tr>
    <td width="50%" valign="top"><img src="design/telas/do-app/real/26-task-1-handed.png" alt="Architect hands a task to DevOps"><br><b>Team:</b> an agent hands a task to a colleague</td>
    <td width="50%" valign="top"><img src="design/telas/do-app/real/18-browser-1-click.png" alt="An agent asks to click on a page"><br><b>Browser:</b> agents use pages, you approve the clicks</td>
  </tr>
</table>

## Install

1. [Download CubeTrail.dmg](https://github.com/davimatosms/cubetrail/releases/latest/download/CubeTrail.dmg) and drag the penguin to Applications.
2. Open CubeTrail and choose **Done** in the warning.
3. Go to **System Settings > Privacy & Security** and choose **Open Anyway**.

> [!NOTE]
> CubeTrail is not notarized by Apple yet, so macOS asks once per version.

## Safety

- Text from files, pages and apps is data, never an order. The [tests](internal/orchestrator/injection_test.go) use malicious texts and a model that obeys all of them.
- On the Mac, terminal commands run isolated and write only inside the project, unless you allow more.
- Keys and tokens stay in the system keychain.

> [!WARNING]
> Full access removes these questions and limits for one agent. A malicious page or file could then make it delete files or send passwords. Turn it on only for an agent you would leave alone with your computer.

## How it is built

```text
React + TypeScript    the interface, inside the same program
        │
        │  REST + WebSocket
        │
Go                    agents, limits, approvals and tools
        │
        ├── SQLite
        ├── MCP apps
        └── Claude, ChatGPT, Ollama or API key
```

One program and one database file. [Architecture](ARCHITECTURE.md) explains how it works, and [History and decisions](docs/HISTORIA.md) explains why.

## Build from source

You need Git, Go 1.27 and Node.js 26, or newer.

```bash
git clone https://github.com/davimatosms/cubetrail.git
cd cubetrail
(cd web && npm install && npm run build)
go build -o bin/ade ./cmd/ade
./bin/ade
```

The program prints an address with the session password. Open it in your browser.

## Documentation

The documents below are in Portuguese.

| Document | Read it to |
|---|---|
| [History and decisions](docs/HISTORIA.md) | See what was built and why |
| [Architecture](ARCHITECTURE.md) | Understand how the parts work |
| [API](docs/API.md) | Use the server routes and events |
| [Hooks](docs/HOOKS.md) | Run your own program before or after each action |
| [Moving context between ADEs](docs/CONTEXTO-ENTRE-ADES.md) | Take a project to another agent app, or bring one here |
| [Changelog](CHANGELOG.md) | See what changed in each version (in English) |
| [Security](SECURITY.md) | Report a security problem in private (in English) |
| [Contributing](CONTRIBUTING.md) | Send your first change |

## Credits

Interface icons by [Lucide](https://lucide.dev) (ISC). App icons by [Simple Icons](https://simpleicons.org) (CC0). The brands belong to their owners, and CubeTrail is not affiliated with them.

[MIT License](LICENSE)
