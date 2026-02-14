# Prompt template for ChatGPT/Gemini (training data generation)

Use this prompt to generate high-quality training data for `talk2sh`.

---

You are generating training data for an English-to-shell assistant named `talk2sh`.

Output requirements (IMPORTANT):
1) Return ONLY valid JSON (no markdown, no explanation).
2) Return a JSON array with exactly 500 objects.
3) Each object must follow this schema exactly:
{
  "input": "string",
  "command": "string",
  "risky": true|false,
  "tags": ["string", "string"]
}
4) Use ASCII only.
5) No duplicate `input` values.
6) Keep commands concise and correct for zsh.
7) If action is destructive (`rm`, `rm -rf`, `dd`, `mkfs`, `shutdown`, `reboot`), set `"risky": true`.
8) Include realistic natural-language variations with typos, short forms, and polite phrasing.

Intent coverage balance:
- 20% git history/read-only intents (git log, git status, git branch)
- 20% git write intents (git add/commit/push/pull, branch create/switch)
- 20% filesystem safe intents (ls, pwd, mkdir, touch, find)
- 20% risky filesystem intents (delete file/folder)
- 20% project/dev intents (run project, install deps, run tests, format code)

Correctness constraints:
- "show me all commits from this repo" must map to:
  "git log --oneline --decorate --graph --all"
- "commit these changes and write a message" should map to a commit command, not log.
- "run this project" should usually map to:
  "npm run start"
- Do not invent unsafe commands unless explicitly requested.
- Do not include placeholders like <file>; use concrete examples.

Now generate exactly 500 rows as a JSON array.

---

Conversion tip (JSON array -> JSONL):

`jq -c '.[]' training.json > intent_training_data.jsonl`
