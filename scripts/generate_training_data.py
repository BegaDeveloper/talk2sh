#!/usr/bin/env python3
import json
import random
from pathlib import Path


OUTPUT = Path("data/training/intent_training_data.jsonl")
TARGET_COUNT = 1500
RANDOM_SEED = 42


RISKY_KEYWORDS = {"rm", "rmdir", "unlink", "dd", "mkfs", "shutdown", "reboot"}


BASE_EXAMPLES = [
    ("run this project", "npm run start", False, ["project", "run", "node"]),
    ("start this project", "npm run start", False, ["project", "run", "node"]),
    ("show me all commits from this repo", "git log --oneline --decorate --graph --all", False, ["git", "history"]),
    ("list commit history", "git log --oneline --decorate --graph --all", False, ["git", "history"]),
    ("show latest 20 commits", "git log --oneline -n 20", False, ["git", "history"]),
    ("show git status", "git status", False, ["git", "status"]),
    ("commit these changes with message initial commit", "git add -A && git commit -m \"initial commit\"", False, ["git", "commit"]),
    ("commit current changes with message fix parser", "git add -A && git commit -m \"fix parser\"", False, ["git", "commit"]),
    ("push current branch", "git push", False, ["git", "push"]),
    ("pull latest changes", "git pull --rebase", False, ["git", "pull"]),
    ("create folder demo", "mkdir -p demo", False, ["filesystem", "create"]),
    ("create file notes.txt", "touch notes.txt", False, ["filesystem", "create"]),
    ("delete file temp.txt", "rm -f temp.txt", True, ["filesystem", "delete"]),
    ("remove folder build", "rm -rf build", True, ["filesystem", "delete"]),
    ("list files", "ls -la", False, ["filesystem", "list"]),
    ("where am i", "pwd", False, ["filesystem", "navigation"]),
    ("find TODO comments", "rg \"TODO\" .", False, ["search", "rg"]),
    ("install dependencies", "npm install", False, ["node", "install"]),
    ("run tests", "npm test", False, ["test", "node"]),
    ("format go code", "gofmt -w .", False, ["go", "format"]),
    ("show open ports", "lsof -i -P | grep LISTEN", False, ["network", "debug"]),
]


PREFIXES = ["", "please", "quickly", "can you", "for this repo", "right now"]
SUFFIXES = ["", "please", "for me", "in this repository", "in current folder"]


FOLDER_NAMES = ["demo", "build", "dist", "tmp", "assets", "logs", "cache", "output"]
FILE_NAMES = ["notes.txt", "temp.txt", "app.log", "draft.md", "todo.txt", "index.js", "main.go"]
COMMIT_MESSAGES = [
    "initial commit",
    "fix parser",
    "update readme",
    "refactor command routing",
    "add tests",
    "improve safety checks",
]


def is_risky(command: str) -> bool:
    lowered = command.lower()
    return any(keyword in lowered for keyword in RISKY_KEYWORDS)


def vary_text(base_input: str) -> str:
    prefix = random.choice(PREFIXES).strip()
    suffix = random.choice(SUFFIXES).strip()
    text = base_input
    if prefix:
        text = f"{prefix} {text}"
    if suffix:
        text = f"{text} {suffix}"
    return " ".join(text.split())


def generate_dynamic_examples() -> list[dict]:
    rows = []

    for folder in FOLDER_NAMES:
        rows.append({
            "input": f"create folder {folder}",
            "command": f"mkdir -p {folder}",
            "risky": False,
            "tags": ["filesystem", "create"],
        })
        rows.append({
            "input": f"delete folder {folder}",
            "command": f"rm -rf {folder}",
            "risky": True,
            "tags": ["filesystem", "delete"],
        })

    for file_name in FILE_NAMES:
        rows.append({
            "input": f"create file {file_name}",
            "command": f"touch {file_name}",
            "risky": False,
            "tags": ["filesystem", "create"],
        })
        rows.append({
            "input": f"delete file {file_name}",
            "command": f"rm -f {file_name}",
            "risky": True,
            "tags": ["filesystem", "delete"],
        })

    for message in COMMIT_MESSAGES:
        rows.append({
            "input": f"commit these changes with message {message}",
            "command": f"git add -A && git commit -m \"{message}\"",
            "risky": False,
            "tags": ["git", "commit"],
        })

    history_variants = [
        "show all commits",
        "show me commit history",
        "list commits in this repo",
        "show git history",
        "show recent commits",
    ]
    for variant in history_variants:
        rows.append({
            "input": variant,
            "command": "git log --oneline --decorate --graph --all",
            "risky": False,
            "tags": ["git", "history"],
        })

    return rows


def build_rows() -> list[dict]:
    random.seed(RANDOM_SEED)
    rows: list[dict] = []

    for base_input, command, risky, tags in BASE_EXAMPLES:
        rows.append({"input": base_input, "command": command, "risky": risky, "tags": tags})

    rows.extend(generate_dynamic_examples())

    while len(rows) < TARGET_COUNT:
        base_input, command, risky, tags = random.choice(BASE_EXAMPLES)

        if "create folder" in base_input or "remove folder" in base_input:
            folder = random.choice(FOLDER_NAMES)
            base_input = base_input.replace("demo", folder).replace("build", folder)
            command = command.replace("demo", folder).replace("build", folder)

        if "create file" in base_input or "delete file" in base_input:
            file_name = random.choice(FILE_NAMES)
            base_input = base_input.replace("notes.txt", file_name).replace("temp.txt", file_name)
            command = command.replace("notes.txt", file_name).replace("temp.txt", file_name)

        if "message" in base_input:
            message = random.choice(COMMIT_MESSAGES)
            base_input = f"commit these changes with message {message}"
            command = f"git add -A && git commit -m \"{message}\""

        varied_input = vary_text(base_input)
        rows.append({
            "input": varied_input,
            "command": command,
            "risky": risky or is_risky(command),
            "tags": tags,
        })

    return rows[:TARGET_COUNT]


def main() -> None:
    OUTPUT.parent.mkdir(parents=True, exist_ok=True)
    rows = build_rows()
    with OUTPUT.open("w", encoding="utf-8") as file:
        for row in rows:
            file.write(json.dumps(row, ensure_ascii=True) + "\n")
    print(f"Wrote {len(rows)} rows to {OUTPUT}")


if __name__ == "__main__":
    main()
