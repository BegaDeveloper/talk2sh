#!/usr/bin/env python3
import argparse
import json
import re
import sys
from collections import Counter, defaultdict
from pathlib import Path
from typing import Any


DANGEROUS_COMMAND_PATTERNS = [
    re.compile(r"(^|\s)rm(\s|$)"),
    re.compile(r"(^|\s)rmdir(\s|$)"),
    re.compile(r"(^|\s)unlink(\s|$)"),
    re.compile(r"(^|\s)dd(\s|$)"),
    re.compile(r"mkfs"),
    re.compile(r"shutdown"),
    re.compile(r"reboot"),
    re.compile(r"kill\s+-9"),
    re.compile(r"git\s+reset\s+--hard"),
]

PLACEHOLDER_PATTERNS = [
    re.compile(r"\babc1234\b", re.IGNORECASE),
    re.compile(r"\bbranch-name\b", re.IGNORECASE),
    re.compile(r"\bcontainer_id\b", re.IGNORECASE),
    re.compile(r"\bsearch_term\b", re.IGNORECASE),
    re.compile(r"\bfilename\b", re.IGNORECASE),
    re.compile(r"\[https?://", re.IGNORECASE),
]


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Validate talk2sh training data quality.")
    parser.add_argument(
        "--input",
        default="data/training/intent_training_data.jsonl",
        help="Path to training file (.jsonl or .json array).",
    )
    parser.add_argument(
        "--strict",
        action="store_true",
        help="Exit with non-zero status when warnings exist.",
    )
    parser.add_argument(
        "--max-warnings",
        type=int,
        default=30,
        help="Maximum warning lines to print.",
    )
    return parser.parse_args()


def load_rows(path: Path) -> list[dict[str, Any]]:
    content = path.read_text(encoding="utf-8").strip()
    if not content:
        return []

    if content.startswith("["):
        payload = json.loads(content)
        if not isinstance(payload, list):
            raise ValueError("JSON file must contain an array.")
        return payload

    rows = []
    for line_number, line in enumerate(content.splitlines(), 1):
        line = line.strip()
        if not line:
            continue
        try:
            item = json.loads(line)
        except json.JSONDecodeError as error:
            raise ValueError(f"invalid JSON at line {line_number}: {error}") from error
        rows.append(item)
    return rows


def normalize_input(value: str) -> str:
    return " ".join(value.lower().split())


def looks_risky(command: str) -> bool:
    lowered = command.lower().strip()
    return any(pattern.search(lowered) for pattern in DANGEROUS_COMMAND_PATTERNS)


def validate_rows(rows: list[dict[str, Any]]) -> tuple[list[str], list[str], Counter]:
    errors: list[str] = []
    warnings: list[str] = []
    tag_counts: Counter = Counter()
    seen_inputs: dict[str, list[int]] = defaultdict(list)

    for index, row in enumerate(rows, 1):
        if not isinstance(row, dict):
            errors.append(f"row {index}: item is not an object")
            continue

        required_keys = {"input", "command", "risky", "tags"}
        missing = required_keys - set(row.keys())
        if missing:
            errors.append(f"row {index}: missing keys {sorted(missing)}")
            continue

        input_value = row["input"]
        command_value = row["command"]
        risky_value = row["risky"]
        tags_value = row["tags"]

        if not isinstance(input_value, str) or not input_value.strip():
            errors.append(f"row {index}: input must be a non-empty string")
        if not isinstance(command_value, str) or not command_value.strip():
            errors.append(f"row {index}: command must be a non-empty string")
        if not isinstance(risky_value, bool):
            errors.append(f"row {index}: risky must be boolean")
        if not isinstance(tags_value, list) or not all(isinstance(tag, str) and tag for tag in tags_value):
            errors.append(f"row {index}: tags must be a non-empty string array")

        if isinstance(tags_value, list):
            tag_counts.update(tags_value)

        if isinstance(input_value, str):
            seen_inputs[normalize_input(input_value)].append(index)

        if isinstance(command_value, str):
            if command_value.count("&&") >= 2:
                warnings.append(f"row {index}: command chains many steps: {command_value}")
            for pattern in PLACEHOLDER_PATTERNS:
                if pattern.search(command_value):
                    warnings.append(f"row {index}: command may contain placeholder value: {command_value}")
                    break

        if isinstance(command_value, str) and isinstance(risky_value, bool):
            risk_detected = looks_risky(command_value)
            if risk_detected and not risky_value:
                warnings.append(f"row {index}: risky=false but command looks risky: {command_value}")
            if not risk_detected and risky_value:
                warnings.append(f"row {index}: risky=true but command seems non-destructive: {command_value}")

    for normalized_input, line_indexes in seen_inputs.items():
        if len(line_indexes) > 1:
            warnings.append(
                f"duplicate input '{normalized_input}' appears on rows {line_indexes[:6]}{'...' if len(line_indexes) > 6 else ''}"
            )

    return errors, warnings, tag_counts


def main() -> int:
    arguments = parse_args()
    input_path = Path(arguments.input)

    if not input_path.exists():
        print(f"ERROR: input file does not exist: {input_path}")
        return 2

    try:
        rows = load_rows(input_path)
    except Exception as error:  # noqa: BLE001
        print(f"ERROR: failed to read training file: {error}")
        return 2

    errors, warnings, tag_counts = validate_rows(rows)

    print("=== training data report ===")
    print(f"file: {input_path}")
    print(f"rows: {len(rows)}")
    print(f"errors: {len(errors)}")
    print(f"warnings: {len(warnings)}")
    if tag_counts:
        print("top tags:", ", ".join(f"{tag}={count}" for tag, count in tag_counts.most_common(10)))

    if errors:
        print("\n--- errors ---")
        for error in errors:
            print(f"- {error}")

    if warnings:
        print("\n--- warnings ---")
        for warning in warnings[: arguments.max_warnings]:
            print(f"- {warning}")
        hidden = len(warnings) - min(len(warnings), arguments.max_warnings)
        if hidden > 0:
            print(f"... {hidden} more warnings not shown")

    if errors:
        return 1
    if arguments.strict and warnings:
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
