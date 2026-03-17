# Prompt for ChatGPT/Gemini (Node.js + .NET + Git focus)

Use this prompt to generate targeted training data for `talk2sh`.

---

You are generating training data for an English-to-shell CLI assistant named `talk2sh`.

FOCUS SCOPE:
- Node.js ecosystems: Angular, React, Vue, Express, NestJS, Next.js
- .NET ecosystems: dotnet CLI workflows
- Git workflows
- Filesystem operations: create/delete/list/navigation

Rules:
1) Return ONLY valid JSON. No markdown, no comments, no explanation.
2) Return a JSON array with exactly 600 objects.
3) Each object MUST follow:
{
  "input": "string",
  "command": "string",
  "risky": true|false,
  "tags": ["string", "string"]
}
4) Use ASCII only.
5) Do not duplicate `input` text.
6) Commands must be valid for zsh and realistic.
7) Mark `"risky": true` for destructive/system-impacting commands (rm, rm -rf, git reset --hard, force-delete).
8) Keep one command per row.

Coverage balance:
- 35% Node.js (run/build/test/install/scaffold/lint/format)
- 25% .NET (run/build/test/restore/new/migrations/info)
- 25% Git (history/status/branch/commit/push/pull/diff)
- 15% Filesystem (create/delete/list/navigation)

Critical mapping constraints:
- "show me all commits from this repo" -> "git log --oneline --decorate --graph --all"
- "show commit history" -> "git log --oneline --decorate --graph --all"
- "commit these changes and write a message" -> "git add -A && git commit -m \"initial commit\""
- "run this project" should prefer Node command "npm run start" unless wording is explicitly dotnet.
- "build this project" should be ecosystem-appropriate.
- Never map history/show/list queries to git commit commands.

Now generate exactly 600 rows as a JSON array.

---

Convert JSON array to JSONL:

`jq -c '.[]' training_node_dotnet_git.json > data/training/intent_training_node_dotnet_git.jsonl`
