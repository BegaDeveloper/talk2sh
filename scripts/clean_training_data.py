#!/usr/bin/env python3
import argparse
import json
import re
from pathlib import Path
from typing import Any


PLACEHOLDER_REPLACEMENTS = {
    "abc1234": "HEAD",
    "branch-name": "feature-branch",
    "container_id": "my-container",
    "/Users/username/Downloads": "~/Downloads",
}

MARKDOWN_LINK_PATTERN = re.compile(r"\[([^\]]+)\]\(([^)]+)\)")
MULTI_SPACE_PATTERN = re.compile(r"\s+")


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Clean talk2sh training data for higher consistency.")
    parser.add_argument("--input", default="tranining-new.json", help="Input training file (.json or .jsonl)")
    parser.add_argument("--output", default="tranining-new.cleaned.json", help="Output cleaned JSON file")
    parser.add_argument("--dedupe", action="store_true", help="Dedupe by normalized input")
    return parser.parse_args()


def load_rows(path: Path) -> list[dict[str, Any]]:
    content = path.read_text(encoding="utf-8").strip()
    if not content:
        return []
    if content.startswith("["):
        rows = json.loads(content)
        if not isinstance(rows, list):
            raise ValueError("JSON file must contain an array")
        return rows
    rows = []
    for line in content.splitlines():
        line = line.strip()
        if not line:
            continue
        rows.append(json.loads(line))
    return rows


def normalize_input(value: str) -> str:
    return " ".join(value.lower().strip().split())


def normalize_command(command: str) -> str:
    fixed = command
    for old, new in PLACEHOLDER_REPLACEMENTS.items():
        fixed = fixed.replace(old, new)

    # Convert markdown links inside command strings to plain URL target.
    fixed = MARKDOWN_LINK_PATTERN.sub(lambda match: match.group(2), fixed)

    # Normalize repeated spaces.
    fixed = MULTI_SPACE_PATTERN.sub(" ", fixed).strip()
    return fixed


def infer_risky(command: str) -> bool:
    lowered = command.lower()
    risky_markers = [
        "rm ",
        "rm -",
        "rmdir ",
        "del ",
        "rmdir /s",
        "git reset --hard",
        "git clean -f",
        "git branch -d",
        "git branch -d ",
        "git push --force",
        "kill -9",
        "taskkill /f",
        "shutdown",
        "reboot",
        "dotnet ef database drop",
    ]
    return any(marker in lowered for marker in risky_markers)


def main() -> int:
    arguments = parse_args()
    input_path = Path(arguments.input)
    output_path = Path(arguments.output)

    rows = load_rows(input_path)
    cleaned: list[dict[str, Any]] = []
    seen_inputs: set[str] = set()
    dropped_duplicates = 0
    changed_commands = 0
    changed_risky = 0

    for row in rows:
        if not isinstance(row, dict):
            continue
        input_value = str(row.get("input", "")).strip()
        command_value = str(row.get("command", "")).strip()
        risky_value = bool(row.get("risky", False))
        tags_value = row.get("tags", [])
        if not isinstance(tags_value, list):
            tags_value = []
        tags_value = [str(tag) for tag in tags_value if str(tag).strip()]

        if not input_value or not command_value:
            continue

        if arguments.dedupe:
            normalized = normalize_input(input_value)
            if normalized in seen_inputs:
                dropped_duplicates += 1
                continue
            seen_inputs.add(normalized)

        normalized_command = normalize_command(command_value)
        if normalized_command != command_value:
            changed_commands += 1

        inferred_risky = infer_risky(normalized_command)
        if inferred_risky != risky_value:
            changed_risky += 1

        cleaned.append(
            {
                "input": input_value,
                "command": normalized_command,
                "risky": inferred_risky,
                "tags": tags_value,
            }
        )

    output_path.write_text(json.dumps(cleaned, indent=2) + "\n", encoding="utf-8")

    print(f"input_rows={len(rows)}")
    print(f"output_rows={len(cleaned)}")
    print(f"changed_commands={changed_commands}")
    print(f"changed_risky={changed_risky}")
    print(f"dropped_duplicates={dropped_duplicates}")
    print(f"wrote={output_path}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
