#!/usr/bin/env python3
from __future__ import annotations

import argparse
import re
import sys
from dataclasses import dataclass, field
from pathlib import Path
from typing import Iterable


RESERVED_WORDS = {
    "module",
    "import",
    "external",
    "type",
    "function",
    "intent",
    "assumes",
    "requires",
    "effects",
    "failure",
    "flow",
    "implementation",
    "if",
    "else",
    "for",
    "each",
    "in",
    "fail",
    "return",
    "struct",
    "enum",
    "generated",
    "locked",
    "none",
}

SECTION_NAMES = {
    "intent",
    "assumes",
    "requires",
    "effects",
    "failure",
    "flow",
    "implementation",
}

TYPE_KEYWORDS = {"String", "Int", "Bool", "Unit"}

BUILTIN_QUALIFIERS = {
    "Argv",
    "File",
    "HttpRequest",
    "HttpResponse",
    "Id",
    "Json",
    "Stdout",
    "Stderr",
    "String",
}

MODULE_RE = re.compile(r"^module\s+([A-Za-z_][A-Za-z0-9_\.]*)\s*$")
IMPORT_RE = re.compile(r"^import\s+([A-Za-z_][A-Za-z0-9_\.]*)(\.\*)?\s*$")
EXTERNAL_RE = re.compile(r"^external\s+([A-Za-z_][A-Za-z0-9_]*)\s*,\s*(.+)$")
TYPE_RE = re.compile(r"^type\s+([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.+)$")
FUNCTION_RE = re.compile(
    r"^function\s+([a-zA-Z_][A-Za-z0-9_]*)\s*\((.*)\)\s*->\s*([A-Za-z_][A-Za-z0-9_\.]*)\s*$"
)
SECTION_RE = re.compile(
    r"^(intent|assumes|requires|effects|failure|flow|implementation)(?:\s+(generated|locked))?:\s*$"
)
QUALIFIED_REF_RE = re.compile(r"\b([A-Z][A-Za-z0-9_]*)\s*\.")


@dataclass
class Diagnostic:
    path: Path
    line: int
    severity: str
    message: str

    def render(self) -> str:
        return f"{self.path}:{self.line}: {self.severity}: {self.message}"


@dataclass
class ImportRef:
    module_name: str
    wildcard: bool
    line: int

    @property
    def short_name(self) -> str:
        return self.module_name.split(".")[-1]


@dataclass
class FunctionDef:
    name: str
    line: int
    sections: dict[str, int] = field(default_factory=dict)
    current_section: str | None = None
    section_mode: str | None = None
    effects_none: bool = False


@dataclass
class ClarityFile:
    path: Path
    module_name: str | None = None
    module_line: int = 0
    imports: list[ImportRef] = field(default_factory=list)
    externals: dict[str, int] = field(default_factory=dict)
    types: dict[str, int] = field(default_factory=dict)
    functions: dict[str, FunctionDef] = field(default_factory=dict)
    type_refs: list[tuple[str, int]] = field(default_factory=list)
    line_sections: dict[int, str] = field(default_factory=dict)
    diagnostics: list[Diagnostic] = field(default_factory=list)

    def add_error(self, line: int, message: str) -> None:
        self.diagnostics.append(Diagnostic(self.path, line, "error", message))

    def add_warning(self, line: int, message: str) -> None:
        self.diagnostics.append(Diagnostic(self.path, line, "warning", message))


def is_reserved(name: str) -> bool:
    return name in RESERVED_WORDS


def maybe_record_type_ref(file_info: ClarityFile, type_name: str, line: int) -> None:
    list_match = re.fullmatch(r"List\s*<\s*(.+)\s*>", type_name)
    if list_match:
        maybe_record_type_ref(file_info, list_match.group(1).strip(), line)
        return
    base = type_name.split(".")[-1]
    if base in TYPE_KEYWORDS:
        return
    if not base or not base[0].isupper():
        return
    file_info.type_refs.append((type_name, line))


def parse_file(path: Path) -> ClarityFile:
    info = ClarityFile(path=path)
    lines = path.read_text(encoding="utf-8").splitlines()

    current_function: FunctionDef | None = None
    in_multiline_type = False
    current_type_kind: str | None = None

    for lineno, raw in enumerate(lines, start=1):
        line = raw.rstrip()
        stripped = line.strip()

        if not stripped or stripped.startswith("#"):
            continue

        indent = len(line) - len(line.lstrip(" "))
        if indent % 2 != 0:
            info.add_error(lineno, "indentation must use multiples of 2 spaces")

        if indent == 0:
            current_function = None

            if line == "}":
                in_multiline_type = False
                current_type_kind = None
                continue

            if in_multiline_type:
                continue

            if match := MODULE_RE.match(line):
                module_name = match.group(1)
                if info.module_name is not None:
                    info.add_error(lineno, "multiple module declarations are not allowed")
                info.module_name = module_name
                info.module_line = lineno
                continue

            if match := IMPORT_RE.match(line):
                info.imports.append(
                    ImportRef(
                        module_name=match.group(1),
                        wildcard=bool(match.group(2)),
                        line=lineno,
                    )
                )
                continue

            if match := EXTERNAL_RE.match(line):
                external_name = match.group(1)
                if is_reserved(external_name):
                    info.add_error(lineno, f"external name '{external_name}' must not be a reserved word")
                if external_name in info.externals:
                    info.add_error(lineno, f"duplicate external '{external_name}'")
                info.externals[external_name] = lineno
                continue

            if match := TYPE_RE.match(line):
                type_name = match.group(1)
                if is_reserved(type_name):
                    info.add_error(lineno, f"type name '{type_name}' must not be a reserved word")
                if type_name in info.types:
                    info.add_error(lineno, f"duplicate type '{type_name}'")
                info.types[type_name] = lineno
                rhs = match.group(2).strip()
                if rhs and rhs.split()[0]:
                    head = rhs.split()[0]
                    if head not in {"struct", "enum"}:
                        maybe_record_type_ref(info, head, lineno)
                if rhs.startswith("struct {") or rhs.startswith("enum {"):
                    in_multiline_type = True
                    current_type_kind = "struct" if rhs.startswith("struct {") else "enum"
                continue

            if match := FUNCTION_RE.match(line):
                func_name = match.group(1)
                if is_reserved(func_name):
                    info.add_error(lineno, f"function name '{func_name}' must not be a reserved word")
                if func_name in info.functions:
                    info.add_error(lineno, f"duplicate function '{func_name}'")
                fn = FunctionDef(name=func_name, line=lineno)
                info.functions[func_name] = fn
                current_function = fn
                params = match.group(2).strip()
                maybe_record_type_ref(info, match.group(3).strip(), lineno)
                if params:
                    for chunk in split_csv(params):
                        if ":" not in chunk:
                            info.add_error(lineno, f"invalid parameter declaration '{chunk}'")
                            continue
                        param_name = chunk.split(":", 1)[0].strip()
                        param_type = chunk.split(":", 1)[1].strip()
                        if is_reserved(param_name):
                            info.add_error(
                                lineno, f"parameter name '{param_name}' must not be a reserved word"
                            )
                        maybe_record_type_ref(info, param_type, lineno)
                continue

            if stripped in {"{", "}"}:
                continue

            info.add_error(lineno, f"unknown top-level statement: {stripped}")
            continue

        if current_function is None:
            if in_multiline_type and current_type_kind == "struct" and indent >= 2 and ":" in stripped:
                field_type = stripped.split(":", 1)[1].strip().rstrip(",")
                maybe_record_type_ref(info, field_type, lineno)
            if SECTION_RE.match(stripped):
                info.add_error(lineno, "function sections must appear inside a function block")
            continue

        if indent == 2:
            match = SECTION_RE.match(stripped)
            if not match:
                info.add_error(lineno, f"unknown function section or malformed section header: {stripped}")
                continue

            section_name = match.group(1)
            section_mode = match.group(2)
            if section_name in current_function.sections:
                info.add_error(
                    lineno,
                    f"duplicate section '{section_name}' in function '{current_function.name}'",
                )
            current_function.sections[section_name] = lineno
            current_function.current_section = section_name
            current_function.section_mode = section_mode
            current_function.effects_none = False
            info.line_sections[lineno] = section_name
            continue

        if indent >= 4:
            if current_function.current_section is None:
                info.add_error(lineno, "function body content must belong to a declared section")
                continue
            info.line_sections[lineno] = current_function.current_section
            if current_function.current_section == "effects":
                if stripped == "none":
                    current_function.effects_none = True
                elif current_function.effects_none:
                    info.add_error(lineno, "effects: none must not be mixed with other effect entries")
            continue

    if info.module_name is None:
        info.add_error(1, "file must declare exactly one module")

    for fn in info.functions.values():
        for required in ("intent", "effects", "flow", "implementation"):
            if required not in fn.sections:
                info.add_error(fn.line, f"function '{fn.name}' is missing required section '{required}'")

    return info


def split_csv(text: str) -> list[str]:
    return [chunk.strip() for chunk in text.split(",") if chunk.strip()]


def build_visible_symbols(file_info: ClarityFile, by_module: dict[str, ClarityFile]) -> tuple[set[str], set[str]]:
    module_aliases: set[str] = set()
    visible_names: set[str] = set(TYPE_KEYWORDS)
    visible_names |= set(file_info.types.keys())
    visible_names |= set(file_info.functions.keys())
    visible_names |= set(file_info.externals.keys())
    visible_names |= BUILTIN_QUALIFIERS

    if file_info.module_name:
        module_aliases.add(file_info.module_name.split(".")[-1])

    for imp in file_info.imports:
        target = by_module.get(imp.module_name)
        if imp.wildcard:
            if target is not None:
                visible_names |= set(target.types.keys())
                visible_names |= set(target.functions.keys())
        else:
            module_aliases.add(imp.short_name)

    return module_aliases, visible_names


def validate_cross_file(files: list[ClarityFile]) -> list[Diagnostic]:
    diagnostics: list[Diagnostic] = []
    by_module = {file.module_name: file for file in files if file.module_name}

    for file in files:
        if file.module_name and by_module.get(file.module_name) is not file:
            diagnostics.append(
                Diagnostic(file.path, file.module_line, "error", f"duplicate module '{file.module_name}'")
            )

        for imp in file.imports:
            if imp.module_name not in by_module:
                diagnostics.append(
                    Diagnostic(file.path, imp.line, "error", f"imported module '{imp.module_name}' does not exist")
                )

        module_aliases, visible_names = build_visible_symbols(file, by_module)
        for type_name, line in file.type_refs:
            base = type_name.split(".")[-1]
            qualifier = type_name.split(".", 1)[0] if "." in type_name else None
            if qualifier and qualifier not in module_aliases and qualifier not in visible_names:
                diagnostics.append(
                    Diagnostic(
                        file.path,
                        line,
                        "error",
                        f"type reference '{type_name}' is not resolved by imports or local declarations",
                    )
                )
                continue
            if not qualifier and base not in visible_names:
                diagnostics.append(
                    Diagnostic(
                        file.path,
                        line,
                        "error",
                        f"type reference '{type_name}' is not resolved by local declarations or wildcard imports",
                    )
                )

        for lineno, raw in enumerate(file.path.read_text(encoding="utf-8").splitlines(), start=1):
            section = file.line_sections.get(lineno)
            if section not in {"assumes", "requires", "failure", "implementation"}:
                continue
            for qualifier in QUALIFIED_REF_RE.findall(raw):
                if qualifier in module_aliases or qualifier in visible_names:
                    continue
                diagnostics.append(
                    Diagnostic(
                        file.path,
                        lineno,
                        "warning",
                        (
                            f"qualified reference '{qualifier}.' is not resolved by local declarations, "
                            "wildcard imports, plain imports, or known builtins"
                        ),
                    )
                )

    return diagnostics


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


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description="Check Clarity files for syntax, structure, and simple reference issues.")
    parser.add_argument("paths", nargs="*", default=["examples"], help="Files or directories to check")
    args = parser.parse_args(argv)

    roots = [Path(item) for item in args.paths]
    files = collect_files(roots)
    if not files:
        print("no .clarity files found", file=sys.stderr)
        return 1

    parsed = [parse_file(path) for path in files]
    diagnostics: list[Diagnostic] = []
    for file in parsed:
        diagnostics.extend(file.diagnostics)
    diagnostics.extend(validate_cross_file(parsed))

    diagnostics.sort(key=lambda item: (str(item.path), item.line, item.severity, item.message))
    for diagnostic in diagnostics:
        print(diagnostic.render())

    return 1 if any(d.severity == "error" for d in diagnostics) else 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
