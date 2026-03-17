#!/usr/bin/env python3
import argparse
import json
import os
import re
import subprocess
from pathlib import Path
from typing import Any


GENERATED_COMMAND_PATTERN = re.compile(r"^Generated command:\s*(.+)$", re.MULTILINE)


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Evaluate talk2sh app-level command accuracy (rules + strict mode + fallback).")
    parser.add_argument("--binary", default="./bin/talk2sh", help="Path to talk2sh binary")
    parser.add_argument("--eval-file", default="data/eval/ollama_eval_cases.jsonl", help="Eval file (.json or .jsonl)")
    parser.add_argument("--timeout-seconds", type=int, default=15)
    parser.add_argument("--fail-under", type=float, default=0.0, help="Fail if overall exact match under this threshold (0..1)")
    parser.add_argument("--strict-mode", action="store_true", help="Enable TALK2SH_STRICT_MODE=true during evaluation")
    parser.add_argument("--allow-empty", action="store_true", help="Allow cases where command is not generated")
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
    for line in content.splitlines():
        line = line.strip()
        if not line:
            continue
        rows.append(json.loads(line))
    return rows


def normalize_command(command: str) -> str:
    return " ".join(command.strip().replace("'", '"').split())


def extract_generated_command(output: str) -> str:
    match = GENERATED_COMMAND_PATTERN.search(output)
    if not match:
        return ""
    return match.group(1).strip()


def run_case(binary: str, input_text: str, timeout_seconds: int, strict_mode: bool) -> tuple[str, str, bool]:
    environment = os.environ.copy()
    environment["TALK2SH_USE_OLLAMA"] = environment.get("TALK2SH_USE_OLLAMA", "true")
    if strict_mode:
        environment["TALK2SH_STRICT_MODE"] = "true"
    try:
        process = subprocess.run(
            [binary, "--dry-run", input_text],
            capture_output=True,
            text=True,
            timeout=timeout_seconds,
            env=environment,
        )
    except subprocess.TimeoutExpired as timeout_error:
        partial_stdout = timeout_error.stdout or ""
        partial_stderr = timeout_error.stderr or ""
        output = f"{partial_stdout}\n{partial_stderr}".strip()
        return "", output, True
    output = (process.stdout or "") + ("\n" + process.stderr if process.stderr else "")
    return extract_generated_command(output), output, False


def main() -> int:
    arguments = parse_args()
    eval_rows = load_rows(Path(arguments.eval_file))
    if not eval_rows:
        print("ERROR: no eval rows found")
        return 2

    total = len(eval_rows)
    exact_matches = 0
    normalized_matches = 0
    failures: list[str] = []

    for index, row in enumerate(eval_rows, 1):
        input_text = str(row.get("input", "")).strip()
        expected_command = str(row.get("expected_command", "")).strip()
        if not input_text or not expected_command:
            failures.append(f"case {index}: missing input or expected_command")
            continue

        actual_command, raw_output, timed_out = run_case(arguments.binary, input_text, arguments.timeout_seconds, arguments.strict_mode)
        if timed_out:
            failures.append(f"case {index}: timeout for input='{input_text}' after {arguments.timeout_seconds}s output='{raw_output.strip()}'")
            continue
        if not actual_command and not arguments.allow_empty:
            failures.append(f"case {index}: no command generated for input='{input_text}' output='{raw_output.strip()}'")
            continue

        if actual_command == expected_command:
            exact_matches += 1
        if normalize_command(actual_command) == normalize_command(expected_command):
            normalized_matches += 1
        else:
            failures.append(
                f"case {index}: input='{input_text}' expected='{expected_command}' actual='{actual_command}'"
            )

    exact_rate = exact_matches / total
    normalized_rate = normalized_matches / total
    print("=== talk2sh app evaluation report ===")
    print(f"binary: {arguments.binary}")
    print(f"eval_file: {arguments.eval_file}")
    print(f"strict_mode: {arguments.strict_mode}")
    print(f"cases: {total}")
    print(f"exact_match: {exact_matches}/{total} ({exact_rate:.2%})")
    print(f"normalized_match: {normalized_matches}/{total} ({normalized_rate:.2%})")

    if failures:
        print("\n--- failures ---")
        for failure in failures[:50]:
            print(f"- {failure}")
        if len(failures) > 50:
            print(f"... {len(failures)-50} more failures not shown")

    if arguments.fail_under > 0 and normalized_rate < arguments.fail_under:
        print(f"\nFAIL: normalized match {normalized_rate:.2%} < threshold {arguments.fail_under:.2%}")
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
