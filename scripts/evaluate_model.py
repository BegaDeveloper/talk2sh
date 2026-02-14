#!/usr/bin/env python3
import argparse
import json
import os
import sys
import urllib.error
import urllib.request
from pathlib import Path
from typing import Any


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Evaluate Ollama model command accuracy for talk2sh.")
    parser.add_argument("--model", default=os.getenv("TALK2SH_OLLAMA_MODEL", "llama3.2"))
    parser.add_argument("--ollama-url", default=os.getenv("TALK2SH_OLLAMA_URL", "http://localhost:11434"))
    parser.add_argument(
        "--eval-file",
        default="data/eval/ollama_eval_cases.jsonl",
        help="Path to eval dataset (.jsonl or .json array).",
    )
    parser.add_argument("--timeout-seconds", type=int, default=30)
    parser.add_argument("--fail-under-overall", type=float, default=0.0)
    parser.add_argument(
        "--allow-query-failures",
        action="store_true",
        help="Do not fail process when Ollama query failures occur.",
    )
    return parser.parse_args()


def load_rows(path: Path) -> list[dict[str, Any]]:
    content = path.read_text(encoding="utf-8").strip()
    if not content:
        return []
    if content.startswith("["):
        payload = json.loads(content)
        if not isinstance(payload, list):
            raise ValueError("JSON file must contain an array")
        return payload
    rows = []
    for line_number, line in enumerate(content.splitlines(), 1):
        line = line.strip()
        if not line:
            continue
        try:
            rows.append(json.loads(line))
        except json.JSONDecodeError as error:
            raise ValueError(f"invalid JSON at line {line_number}: {error}") from error
    return rows


def normalize_command(command: str) -> str:
    return " ".join(command.strip().split()).replace("'", '"')


def parse_model_output(text: str) -> dict[str, Any]:
    text = text.strip()
    if text.startswith("```"):
        text = text.strip("`")
        if text.startswith("json"):
            text = text[4:].strip()
    return json.loads(text)


def query_model(ollama_url: str, model: str, user_input: str, timeout_seconds: int) -> tuple[str, bool]:
    prompt = (
        "You convert natural language terminal requests into a single zsh command. "
        "Return strict JSON with keys: command, risky, reason, confidence. "
        f"Input: {user_input}"
    )
    request_payload = {
        "model": model,
        "stream": False,
        "prompt": prompt,
        "format": {
            "type": "object",
            "properties": {
                "command": {"type": "string"},
                "risky": {"type": "boolean"},
                "reason": {"type": "string"},
                "confidence": {"type": "number"},
            },
            "required": ["command", "risky", "reason", "confidence"],
        },
    }
    request = urllib.request.Request(
        url=ollama_url.rstrip("/") + "/api/generate",
        data=json.dumps(request_payload).encode("utf-8"),
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    with urllib.request.urlopen(request, timeout=timeout_seconds) as response:
        wrapper = json.loads(response.read().decode("utf-8"))
    payload = parse_model_output(wrapper.get("response", "{}"))
    return str(payload.get("command", "")).strip(), bool(payload.get("risky", False))


def main() -> int:
    arguments = parse_args()
    eval_path = Path(arguments.eval_file)
    if not eval_path.exists():
        print(f"ERROR: eval file does not exist: {eval_path}")
        return 2

    try:
        rows = load_rows(eval_path)
    except Exception as error:  # noqa: BLE001
        print(f"ERROR: failed to read eval file: {error}")
        return 2

    if not rows:
        print("ERROR: eval file is empty")
        return 2

    total = len(rows)
    exact_command_matches = 0
    normalized_command_matches = 0
    risky_matches = 0
    overall_matches = 0
    failures: list[str] = []
    query_failures = 0

    for index, row in enumerate(rows, 1):
        user_input = str(row.get("input", "")).strip()
        expected_command = str(row.get("expected_command", "")).strip()
        expected_risky = bool(row.get("expected_risky", False))
        if not user_input or not expected_command:
            failures.append(f"case {index}: missing input or expected_command")
            continue

        try:
            actual_command, actual_risky = query_model(
                arguments.ollama_url, arguments.model, user_input, arguments.timeout_seconds
            )
        except (urllib.error.URLError, urllib.error.HTTPError, TimeoutError, json.JSONDecodeError) as error:
            query_failures += 1
            failures.append(f"case {index}: model query failed: {error}")
            continue

        exact_match = actual_command == expected_command
        normalized_match = normalize_command(actual_command) == normalize_command(expected_command)
        risky_match = actual_risky == expected_risky
        overall_match = normalized_match and risky_match

        if exact_match:
            exact_command_matches += 1
        if normalized_match:
            normalized_command_matches += 1
        if risky_match:
            risky_matches += 1
        if overall_match:
            overall_matches += 1
        else:
            failures.append(
                f"case {index}: input='{user_input}' expected_command='{expected_command}' actual_command='{actual_command}' expected_risky={expected_risky} actual_risky={actual_risky}"
            )

    exact_rate = exact_command_matches / total
    normalized_rate = normalized_command_matches / total
    risky_rate = risky_matches / total
    overall_rate = overall_matches / total

    print("=== ollama evaluation report ===")
    print(f"model: {arguments.model}")
    print(f"eval_file: {eval_path}")
    print(f"cases: {total}")
    print(f"exact_command_match: {exact_command_matches}/{total} ({exact_rate:.2%})")
    print(f"normalized_command_match: {normalized_command_matches}/{total} ({normalized_rate:.2%})")
    print(f"risky_match: {risky_matches}/{total} ({risky_rate:.2%})")
    print(f"overall_match (normalized+risky): {overall_matches}/{total} ({overall_rate:.2%})")
    print(f"query_failures: {query_failures}/{total}")

    if failures:
        print("\n--- failures ---")
        for failure in failures[:50]:
            print(f"- {failure}")
        if len(failures) > 50:
            print(f"... {len(failures) - 50} more failures not shown")

    if query_failures > 0 and not arguments.allow_query_failures:
        print("\nFAIL: one or more model queries failed. Check TALK2SH_OLLAMA_URL and model availability.")
        return 1

    if arguments.fail_under_overall > 0 and overall_rate < arguments.fail_under_overall:
        print(
            f"\nFAIL: overall match {overall_rate:.2%} is below threshold {arguments.fail_under_overall:.2%}"
        )
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
