# Changelog

What changed in each version published on [cubetrail.vercel.app](https://cubetrail.vercel.app).

## Next version

- Dress your penguins. Combine hats, glasses, scarves, outfits and something to hold, pick the color of each piece, or start from a ready look. Your current agents look the same until you change them.
- Five new penguin colors: classic, orange, gold, mint and blush.
- Connect GitHub without creating a token: copy a code, paste it on GitHub and approve. Then choose which repositories it can open.
- Plugins shows first the apps that connect in one click. Google and Slack show the steps to prepare.
- In Manage, decide whether an app can be read without asking for approval.
- Fixed: around the camera, an agent created while CubeTrail was open did not appear until you opened the app again.

## 0.1.16 (January 1, 2027)

- Community: in New agent, find agents made by other people and add one to your team after reading what it does. Share yours from its settings. You send it on GitHub, and it appears after a review.
- Three new agents to start from: Researcher, which reads to the end and cites its sources, Marketing, which plans campaigns and writes posts, and Data analyst, which explains the numbers in CSV files. Each one comes with its own penguin and ready requests.
- Fixed: the card of a task passed to another agent stayed on "Sent" when the colleague answered by mentioning who asked.
- Import context: coming from another app, start a conversation from its HANDOFF.md. You read the text first, possible keys are hidden, and the agent compares it with your project before anything changes.
- Ask from any app on the Mac: Option + Shift + Space opens a field over what you are doing. Write or dictate, choose the agent and press Enter. Esc takes you back. Change the keys or turn it off in Settings.
- Undo the files an answer changed: a button below the answer shows what happens to each file before you confirm. Files that changed again later stay as they are, and what commands changed does not go back.
- A new first use, inside the camp: choose the project folder, connect your AI and pick your team. Architect, Coder, Reviewer and DevOps come selected, and all of them are created at once.
- The first conversation suggests three requests that only read your project. A click fills the message, and you decide when to send it.
- Work on more than one project. Switch at the top of the sidebar: each project has its own conversations and shared memory, and your agents are the same in all of them. A dot tells you when another project is waiting for you.
- Agents keep working in the project where the conversation started, even while you look at another one.
- "Always allow" is now worth only in the project where you clicked it. What you set to "Never" is still worth everywhere.
- If a project folder is moved or deleted, CubeTrail tells you and helps you find it. Your conversations stay.
- Everything you already have goes to the project you were using.

## 0.1.15 (December 30, 2026)

- Conversations show only the messages. What the agent did is now one line at the end of each answer, such as "6 steps": click it to see every command and its result. It also says when a step failed. Approvals and files stay in view.

## 0.1.14 (December 30, 2026)

- Every agent now has a round 3D portrait, like the ones on the site, in the list, conversations, Activity and the strip around the camera. The face shows what the agent is doing, and the eyes move. With Reduce motion on, it stays still.
- Dictate a message on macOS 26 or later: click the microphone, speak in English or Portuguese, and the text appears in the field for you to review. Nothing is sent by itself, and the audio is not saved and does not leave your Mac. macOS asks once to let "CubeTrail Dictation" use the microphone.

## 0.1.13 (December 30, 2026)

- Export context also hides passwords and keys written in a sentence or in a table row, such as "the password is ...". It cannot recognize every key, so read the text before you share it.
- Agents with a folder of their own can use newer versions of Git, such as 2.56, in protected mode.
- In the browser, more kinds of editors, such as code editors, only tell agents whether they are filled. A page can still repeat what you typed in its title or in other parts of it, and agents read those.
- In the browser, an agent types only in the field you approved. If that field does not take the text, it stops.
- In the browser, agents can read and use pages with links inside SVG pictures, such as charts and maps. Before, reading these pages failed.
- In the browser, agents read the parts of a long page that are drawn only when you scroll to them, and leave out the text of closed sections.
- In the browser, clicking and typing no longer fail in some unusual forms.
- An agent goes on by itself when a background command ends, with the result or the error. Before, it had to keep checking.
- The Tab key reaches every button and link in the Mac app, starting from the first setup screen. Before, it stopped only at text fields and lists.
- Keyboard focus stays in place when you move between setup steps, send the first message, stop an answer, answer an approval or close a file change.
- When you choose the project folder, the keyboard stays on the button after the window closes, and an old error goes away when you type the path instead.

## 0.1.12 (December 28, 2026)

- Export context, in the conversation menu, writes a HANDOFF.md so another app can continue the work. You read and edit it before saving, and closing asks before losing the text. In very long conversations, the beginning may be left out.
- Clicking restart twice no longer starts two updates at the same time.
- In the browser, agents no longer receive what is written in rich text editors, only whether they are filled.
- Automatic summaries read the whole answers from you, colleagues and subtasks, which agents cannot get again.
- Restarting to update while an agent is answering keeps what it already wrote.
- With the keyboard, updating the app no longer loses your place.

## 0.1.11 (December 28, 2026)

- The new version notice works, and has its own card in the sidebar. It now asks the CubeTrail site. In 0.1.10 and earlier it never appeared, so update by hand once.
- The Mac app updates itself: click the card to download, then restart. It waits for your agents and refuses a file that we did not sign.
- Long conversations use fewer tokens. In our test, automatic summaries read 81% fewer and wrote 43% fewer. [How we measured](docs/ESTUDO-TOKENS.md) (in Portuguese).
- In the browser, agents see whether a field is filled, never what is in it.
- The model menu no longer covers the message field, and the field stays on one line in a narrow window.

## 0.1.10 (December 27, 2026)

- Full access lets an agent work until it finishes, without asking for anything.

## 0.1.9 (December 27, 2026)

- Full access, for one agent at a time.
- Choose the model, by type and version, inside the conversation.
- Simple questions use a lighter model of your plan.
- Fewer tokens per message with Claude, and tools that load only when needed.
- Agents continue by themselves at the token limit, and when a colleague finishes a task.
- Commands that mention a password file always ask, unless the agent has full access.

## 0.1.7 (December 26, 2026)

- The penguin shows what each agent is doing.
- The 3D camp, with the whole team, in Activity.
- An island around the Mac camera shows who is working and who is waiting for you.
- Approve or reject with the keyboard.
- A guided first use, new empty screens and a setting to turn animations off.

## 0.1.6 (December 26, 2026)

- Times in the 24-hour format.

## 0.1.5 (December 26, 2026)

- You create your first agent from a template.
- See how much of your plan is used, in Activity.
- Tasks between agents appear in the conversation of the agent that receives them.

## 0.1.4 (December 25, 2026)

- Claude and ChatGPT come before local models.

## 0.1.3 (December 25, 2026)

- The model menu lists the models of Claude and of your API keys.

## 0.1.2 (December 25, 2026)

- Automatic mode uses your connected account when no local model is installed.

## 0.1.1 (December 25, 2026)

- The installer window has its own design.

## 0.1.0 (December 25, 2026)

- First installer for Mac.
