#!/usr/bin/env python3
import json
import random
from pathlib import Path


OUTPUT = Path("data/training/intent_training_node_dotnet_git.jsonl")
TARGET_COUNT = 800
RANDOM_SEED = 1337


def base_examples() -> list[tuple[str, str, bool, list[str]]]:
    return [
        ("run this project", "npm run start", False, ["node", "run"]),
        ("build this project", "npm run build", False, ["node", "build"]),
        ("test this project", "npm test", False, ["node", "test"]),
        ("install dependencies for this project", "npm install", False, ["node", "install"]),
        ("create a new nest project api", "npx @nestjs/cli new api", False, ["node", "scaffold", "nest"]),
        ("create a new next app web", "npx create-next-app@latest web", False, ["node", "scaffold", "nextjs"]),
        ("create a new react app dashboard", "npx create-react-app dashboard", False, ["node", "scaffold", "react"]),
        ("create a new vue app client", "npm create vue@latest client", False, ["node", "scaffold", "vue"]),
        ("create angular app portal", "npx @angular/cli new portal", False, ["node", "scaffold", "angular"]),
        ("run node app in dev mode", "npm run dev", False, ["node", "run"]),
        ("lint this node project", "npm run lint", False, ["node", "lint"]),
        ("format this node project", "npm run format", False, ["node", "format"]),
        ("check node version", "node -v", False, ["node", "info"]),
        ("run dotnet project", "dotnet run", False, ["dotnet", "run"]),
        ("build dotnet project", "dotnet build", False, ["dotnet", "build"]),
        ("test dotnet project", "dotnet test", False, ["dotnet", "test"]),
        ("restore dotnet dependencies", "dotnet restore", False, ["dotnet", "install"]),
        ("create a new dotnet webapi project api", "dotnet new webapi -n api", False, ["dotnet", "scaffold"]),
        ("create a new dotnet console project app", "dotnet new console -n app", False, ["dotnet", "scaffold"]),
        ("run dotnet migrations update", "dotnet ef database update", True, ["dotnet", "database"]),
        ("check dotnet sdk versions", "dotnet --list-sdks", False, ["dotnet", "info"]),
        ("show me all commits from this repo", "git log --oneline --decorate --graph --all", False, ["git", "history"]),
        ("show commit history", "git log --oneline --decorate --graph --all", False, ["git", "history"]),
        ("list branches", "git branch -a", False, ["git", "history"]),
        ("show git status", "git status", False, ["git", "status"]),
        ("commit these changes and write a message", "git add -A && git commit -m \"initial commit\"", False, ["git", "write"]),
        ("push current branch", "git push", False, ["git", "write"]),
        ("pull latest changes", "git pull --rebase", False, ["git", "write"]),
        ("create new branch feature-auth", "git checkout -b feature-auth", False, ["git", "write"]),
        ("show staged changes", "git diff --cached", False, ["git", "history"]),
        ("delete file temp.txt", "rm -f temp.txt", True, ["filesystem", "delete"]),
        ("delete folder build", "rm -rf build", True, ["filesystem", "delete"]),
        ("create folder logs", "mkdir -p logs", False, ["filesystem", "create"]),
        ("create file notes.txt", "touch notes.txt", False, ["filesystem", "create"]),
        ("list files", "ls -la", False, ["filesystem", "list"]),
        ("where am i", "pwd", False, ["filesystem", "navigation"]),
    ]


PREFIXES = ["", "please", "quickly", "can you", "for this repo", "now"]
SUFFIXES = ["", "please", "for me", "in this project", "in current folder"]

PROJECT_NAMES = ["api", "web", "dashboard", "portal", "backend", "frontend"]
FILES = ["temp.txt", "notes.txt", "draft.md", "debug.log", "old.txt"]
FOLDERS = ["build", "dist", "tmp", "cache", "logs", "coverage"]
COMMIT_MESSAGES = ["initial commit", "fix parser", "update readme", "add tests", "refactor service"]


def vary_text(value: str) -> str:
    prefix = random.choice(PREFIXES).strip()
    suffix = random.choice(SUFFIXES).strip()
    if prefix:
        value = f"{prefix} {value}"
    if suffix:
        value = f"{value} {suffix}"
    return " ".join(value.split())


def expand(base_input: str, command: str) -> tuple[str, str]:
    if "project api" in base_input:
        name = random.choice(PROJECT_NAMES)
        return base_input.replace("api", name), command.replace("api", name)
    if "project app" in base_input:
        name = random.choice(PROJECT_NAMES)
        return base_input.replace("app", name), command.replace("app", name)
    if "delete file temp.txt" in base_input or "create file notes.txt" in base_input:
        filename = random.choice(FILES)
        return base_input.replace("temp.txt", filename).replace("notes.txt", filename), command.replace("temp.txt", filename).replace("notes.txt", filename)
    if "delete folder build" in base_input or "create folder logs" in base_input:
        folder = random.choice(FOLDERS)
        return base_input.replace("build", folder).replace("logs", folder), command.replace("build", folder).replace("logs", folder)
    if "commit these changes and write a message" in base_input:
        message = random.choice(COMMIT_MESSAGES)
        return f"commit these changes with message {message}", f"git add -A && git commit -m \"{message}\""
    return base_input, command


def main() -> None:
    random.seed(RANDOM_SEED)
    rows: list[dict] = []
    base = base_examples()

    while len(rows) < TARGET_COUNT:
        input_value, command_value, risky, tags = random.choice(base)
        input_value, command_value = expand(input_value, command_value)
        row = {
            "input": vary_text(input_value),
            "command": command_value,
            "risky": risky,
            "tags": tags,
        }
        rows.append(row)

    OUTPUT.parent.mkdir(parents=True, exist_ok=True)
    with OUTPUT.open("w", encoding="utf-8") as file:
        for row in rows:
            file.write(json.dumps(row, ensure_ascii=True) + "\n")
    print(f"Wrote {len(rows)} rows to {OUTPUT}")


if __name__ == "__main__":
    main()
