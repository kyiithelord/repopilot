"""Command-line entry point for local, offline analysis."""

import argparse
import json
import sys
from pathlib import Path

from .core import AnalysisLimits, analyze


def main() -> int:
    parser = argparse.ArgumentParser(prog="repopilot", description="Analyze a local source directory without executing its code")
    parser.add_argument("command", choices=["analyze", "docs"])
    parser.add_argument("source", type=Path)
    parser.add_argument("--output", type=Path, help="write to a file instead of stdout")
    parser.add_argument("--max-files", type=int, default=2000)
    parser.add_argument("--max-file-bytes", type=int, default=1_000_000)
    parser.add_argument("--max-total-bytes", type=int, default=32_000_000)
    parser.add_argument("--repository-key", help="stable import identity (internal protocol)")
    parser.add_argument("--snapshot-ref", help="immutable commit or snapshot ID (internal protocol)")
    args = parser.parse_args()
    try:
        result = analyze(args.source, AnalysisLimits(args.max_files, args.max_file_bytes, args.max_total_bytes),
                         repository_key=args.repository_key, snapshot_ref=args.snapshot_ref)
        content = json.dumps(result, indent=2, ensure_ascii=False) + "\n" if args.command == "analyze" else result["onboarding_markdown"]
        if args.output:
            args.output.write_text(content, encoding="utf-8")
        else:
            sys.stdout.write(content)
        return 0
    except (OSError, ValueError) as exc:
        print(f"repopilot: {exc}", file=sys.stderr)
        return 2


if __name__ == "__main__":
    raise SystemExit(main())
