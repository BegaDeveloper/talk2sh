#!/usr/bin/env python3
import argparse
import json
import os
import re
import shlex
import subprocess
from dataclasses import dataclass
from pathlib import Path
from typing import Any


GENERATED_COMMAND_PATTERN = re.compile(r"^Generated command:\s*(.+)$", re.MULTILINE)
PLACEHOLDER_PATTERN = re.compile(r"<[^>]+>")


@dataclass(frozen=True)
class CaseResult:
    index: int
    input_text: str
    expected_command: str
    actual_command: str
    matched: bool
    reason: str
    raw_output: str


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description=(
            "Evaluate talk2sh command generation in dry-run mode. "
            "This script never executes generated shell commands."
        )
    )
    parser.add_argument("--binary", default="./bin/talk2sh", help="Path to talk2sh binary")
    parser.add_argument("--eval-file", default="data/eval/terminal_eval_cases_mixed_30.jsonl", help="JSONL/JSON eval dataset")
    parser.add_argument("--timeout-seconds", type=int, default=20, help="Per-case timeout for talk2sh process")
    parser.add_argument("--strict-mode", action="store_true", help="Set TALK2SH_STRICT_MODE=true")
    parser.add_argument("--fail-under", type=float, default=0.0, help="Fail when pass rate falls below threshold (0..1)")
    parser.add_argument("--show-passed", action="store_true", help="Print passed cases too")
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
    rows: list[dict[str, Any]] = []
    for line in content.splitlines():
        stripped = line.strip()
        if not stripped:
            continue
        rows.append(json.loads(stripped))
    return rows


def normalize_command(command: str) -> str:
    normalized = command.strip().replace("'", '"')
    normalized = " ".join(normalized.split())
    normalized = normalized.replace(" npm start", " npm run start")
    normalized = normalized.replace(" npm test", " npm run test")
    return normalized


def extract_generated_command(output: str) -> str:
    match = GENERATED_COMMAND_PATTERN.search(output)
    if not match:
        return ""
    return match.group(1).strip()


def run_case(binary: str, input_text: str, timeout_seconds: int, strict_mode: bool) -> tuple[str, str, bool]:
    environment = os.environ.copy()
    if strict_mode:
        environment["TALK2SH_STRICT_MODE"] = "true"
    process_args = [binary, "--dry-run", input_text]
    try:
        process = subprocess.run(
            process_args,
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


def token_list(command: str) -> list[str]:
    try:
        return shlex.split(command)
    except ValueError:
        return command.split()


def match_template(template: str, actual: str) -> bool:
    escaped = re.escape(template)
    escaped = PLACEHOLDER_PATTERN.sub(r".+", escaped)
    pattern = "^" + escaped + "$"
    return re.match(pattern, actual) is not None


def git_push_equivalent(expected: str, actual: str) -> bool:
    expected_tokens = token_list(expected)
    actual_tokens = token_list(actual)
    if len(expected_tokens) < 3 or len(actual_tokens) < 3:
        return False
    if expected_tokens[0:2] != ["git", "push"] or actual_tokens[0:2] != ["git", "push"]:
        return False

    def extract_remote_branch(tokens: list[str]) -> tuple[str, str]:
        filtered: list[str] = []
        skip_next = False
        for token in tokens[2:]:
            if skip_next:
                skip_next = False
                continue
            if token in ("-u", "--set-upstream"):
                continue
            if token in ("--repo",):
                skip_next = True
                continue
            if token.startswith("-"):
                continue
            filtered.append(token)
        if len(filtered) >= 2:
            return filtered[0], filtered[1]
        return "", ""

    return extract_remote_branch(expected_tokens) == extract_remote_branch(actual_tokens)


def git_checkout_branch_equivalent(expected: str, actual: str) -> bool:
    expected_tokens = token_list(expected)
    actual_tokens = token_list(actual)
    if expected_tokens[:3] == ["git", "checkout", "-b"] and actual_tokens[:3] == ["git", "switch", "-c"]:
        return len(expected_tokens) >= 4 and len(actual_tokens) >= 4 and expected_tokens[3] == actual_tokens[3]
    if expected_tokens[:3] == ["git", "switch", "-c"] and actual_tokens[:3] == ["git", "checkout", "-b"]:
        return len(expected_tokens) >= 4 and len(actual_tokens) >= 4 and expected_tokens[3] == actual_tokens[3]
    return False


def commands_equivalent(expected: str, actual: str, acceptable_commands: list[str]) -> tuple[bool, str]:
    expected_normalized = normalize_command(expected)
    actual_normalized = normalize_command(actual)
    acceptable_normalized = [normalize_command(item) for item in acceptable_commands]

    if actual_normalized == expected_normalized:
        return True, "exact"
    if actual_normalized in acceptable_normalized:
        return True, "acceptable_commands"
    if match_template(expected_normalized, actual_normalized):
        return True, "template_match"
    if any(match_template(template, actual_normalized) for template in acceptable_normalized):
        return True, "acceptable_template_match"
    if git_push_equivalent(expected_normalized, actual_normalized):
        return True, "git_push_equivalent"
    if git_checkout_branch_equivalent(expected_normalized, actual_normalized):
        return True, "git_checkout_branch_equivalent"
    return False, "mismatch"


def evaluate(rows: list[dict[str, Any]], args: argparse.Namespace) -> tuple[list[CaseResult], int]:
    results: list[CaseResult] = []
    hard_failures = 0

    for index, row in enumerate(rows, 1):
        input_text = str(row.get("input", "")).strip()
        expected_command = str(row.get("expected_command", "")).strip()
        acceptable_commands_raw = row.get("acceptable_commands", [])
        expected_no_command = bool(row.get("expected_no_command", False))
        expected_output_contains = str(row.get("expected_output_contains", "")).strip()
        if not isinstance(acceptable_commands_raw, list):
            acceptable_commands_raw = []
        acceptable_commands = [str(item).strip() for item in acceptable_commands_raw if str(item).strip()]

        if not input_text or (not expected_command and not expected_no_command):
            hard_failures += 1
            results.append(
                CaseResult(
                    index=index,
                    input_text=input_text,
                    expected_command=expected_command,
                    actual_command="",
                    matched=False,
                    reason="invalid_case",
                    raw_output="missing input or expected_command/expected_no_command",
                )
            )
            continue

        actual_command, raw_output, timed_out = run_case(args.binary, input_text, args.timeout_seconds, args.strict_mode)
        if timed_out:
            hard_failures += 1
            results.append(
                CaseResult(
                    index=index,
                    input_text=input_text,
                    expected_command=expected_command,
                    actual_command="",
                    matched=False,
                    reason="timeout",
                    raw_output=raw_output,
                )
            )
            continue
        if not actual_command:
            if expected_no_command:
                contains_match = expected_output_contains == "" or expected_output_contains.lower() in raw_output.lower()
                results.append(
                    CaseResult(
                        index=index,
                        input_text=input_text,
                        expected_command=expected_command,
                        actual_command="",
                        matched=contains_match,
                        reason="expected_no_command" if contains_match else "expected_no_command_output_mismatch",
                        raw_output=raw_output,
                    )
                )
                continue
            results.append(
                CaseResult(
                    index=index,
                    input_text=input_text,
                    expected_command=expected_command,
                    actual_command="",
                    matched=False,
                    reason="no_command",
                    raw_output=raw_output,
                )
            )
            continue

        matched, reason = commands_equivalent(expected_command, actual_command, acceptable_commands)
        if expected_no_command:
            matched = False
            reason = "unexpected_command_generated"
        results.append(
            CaseResult(
                index=index,
                input_text=input_text,
                expected_command=expected_command,
                actual_command=actual_command,
                matched=matched,
                reason=reason,
                raw_output=raw_output,
            )
        )
    return results, hard_failures


def print_report(args: argparse.Namespace, results: list[CaseResult], hard_failures: int) -> float:
    total = len(results)
    passed = sum(1 for result in results if result.matched)
    exact = sum(1 for result in results if result.reason == "exact")
    equivalent = sum(1 for result in results if result.matched and result.reason != "exact")
    no_command = sum(1 for result in results if result.reason == "no_command")
    timeouts = sum(1 for result in results if result.reason == "timeout")

    pass_rate = (passed / total) if total else 0.0

    print("=== terminal output evaluation report ===")
    print(f"binary: {args.binary}")
    print(f"eval_file: {args.eval_file}")
    print(f"strict_mode: {args.strict_mode}")
    print(f"cases: {total}")
    print(f"passed: {passed}/{total} ({pass_rate:.2%})")
    print(f"exact_match: {exact}/{total} ({(exact/total if total else 0):.2%})")
    print(f"equivalent_match: {equivalent}/{total} ({(equivalent/total if total else 0):.2%})")
    print(f"no_command: {no_command}")
    print(f"timeouts: {timeouts}")
    print(f"hard_failures: {hard_failures}")

    failed_cases = [result for result in results if not result.matched]
    passed_cases = [result for result in results if result.matched]

    if failed_cases:
        print("\n--- failed cases ---")
        for result in failed_cases:
            output_preview = " ".join(result.raw_output.strip().split())
            if len(output_preview) > 180:
                output_preview = output_preview[:177] + "..."
            print(
                f"- case {result.index}: input='{result.input_text}' expected='{result.expected_command}' "
                f"actual='{result.actual_command}' reason='{result.reason}' output='{output_preview}'"
            )
    if args.show_passed and passed_cases:
        print("\n--- passed cases ---")
        for result in passed_cases:
            print(
                f"- case {result.index}: input='{result.input_text}' expected='{result.expected_command}' "
                f"actual='{result.actual_command}' reason='{result.reason}'"
            )
    return pass_rate


def main() -> int:
    args = parse_args()
    rows = load_rows(Path(args.eval_file))
    if not rows:
        print("ERROR: no eval rows found")
        return 2

    results, hard_failures = evaluate(rows, args)
    pass_rate = print_report(args, results, hard_failures)
    if args.fail_under > 0 and pass_rate < args.fail_under:
        print(f"\nFAIL: pass rate {pass_rate:.2%} < threshold {args.fail_under:.2%}")
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
