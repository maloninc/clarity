#!/usr/bin/env python3
from __future__ import annotations

import argparse
import json
import re
import sys
from collections import defaultdict
from dataclasses import dataclass, field
from pathlib import Path


MODULE_RE = re.compile(r"^module\s+([A-Za-z_][A-Za-z0-9_\.]*)\s*$")
EXTERNAL_RE = re.compile(r"^external\s+([A-Za-z_][A-Za-z0-9_]*)\s*,\s*(.+)$")


@dataclass
class ExternalUse:
    path: str
    module: str | None
    line: int
    description: str


@dataclass
class ExternalSummary:
    name: str
    descriptions: set[str] = field(default_factory=set)
    uses: list[ExternalUse] = field(default_factory=list)


def collect_files(paths: list[Path]) -> list[Path]:
    results: list[Path] = []
    for path in paths:
        if path.is_dir():
            results.extend(sorted(path.rglob("*.clarity")))
        elif path.suffix == ".clarity":
            results.append(path)
    unique: dict[Path, None] = {}
    for path in results:
        unique[path] = None
    return list(unique.keys())


def scan_file(path: Path) -> tuple[str | None, list[tuple[int, str, str]]]:
    module_name: str | None = None
    externals: list[tuple[int, str, str]] = []

    for lineno, raw in enumerate(path.read_text(encoding="utf-8").splitlines(), start=1):
        line = raw.strip()
        if not line or line.startswith("#"):
            continue
        if module_name is None and (match := MODULE_RE.match(line)):
            module_name = match.group(1)
            continue
        if match := EXTERNAL_RE.match(line):
            externals.append((lineno, match.group(1), match.group(2).strip()))

    return module_name, externals


def build_summary(paths: list[Path]) -> dict[str, ExternalSummary]:
    summary: dict[str, ExternalSummary] = {}

    for path in paths:
        module_name, externals = scan_file(path)
        for lineno, name, description in externals:
            item = summary.setdefault(name, ExternalSummary(name=name))
            item.descriptions.add(description)
            item.uses.append(
                ExternalUse(
                    path=str(path),
                    module=module_name,
                    line=lineno,
                    description=description,
                )
            )

    return dict(sorted(summary.items(), key=lambda pair: pair[0]))


def render_markdown(summary: dict[str, ExternalSummary]) -> str:
    lines: list[str] = ["# Clarity External Dependencies", ""]
    if not summary:
        lines.append("No `external` declarations found.")
        return "\n".join(lines)

    for name, item in summary.items():
        lines.append(f"## {name}")
        lines.append("")
        if len(item.descriptions) == 1:
            lines.append(f"- Description: {next(iter(item.descriptions))}")
        else:
            lines.append("- Descriptions:")
            for description in sorted(item.descriptions):
                lines.append(f"  - {description}")
        lines.append(f"- Used by: {len(item.uses)} file(s)")
        lines.append("")
        lines.append("| Module | File | Line | Description |")
        lines.append("| --- | --- | ---: | --- |")
        for use in sorted(item.uses, key=lambda value: (value.module or "", value.path, value.line)):
            module = use.module or "(no module)"
            lines.append(f"| {module} | {use.path} | {use.line} | {use.description} |")
        lines.append("")

    return "\n".join(lines)


def render_json(summary: dict[str, ExternalSummary]) -> str:
    payload = {}
    for name, item in summary.items():
        payload[name] = {
            "descriptions": sorted(item.descriptions),
            "uses": [
                {
                    "module": use.module,
                    "path": use.path,
                    "line": use.line,
                    "description": use.description,
                }
                for use in sorted(item.uses, key=lambda value: (value.module or "", value.path, value.line))
            ],
        }
    return json.dumps(payload, ensure_ascii=False, indent=2)


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(
        description="Collect external dependency declarations from Clarity files."
    )
    parser.add_argument("paths", nargs="*", default=["examples"], help="Files or directories to scan")
    parser.add_argument("--format", choices=("markdown", "json"), default="markdown")
    args = parser.parse_args(argv)

    files = collect_files([Path(item) for item in args.paths])
    if not files:
        print("no .clarity files found", file=sys.stderr)
        return 1

    summary = build_summary(files)
    if args.format == "json":
        print(render_json(summary))
    else:
        print(render_markdown(summary))
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
