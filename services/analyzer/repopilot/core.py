"""Bounded, read-only source analysis. Imported code is never executed."""

from __future__ import annotations

import hashlib
import os
import posixpath
import re
from dataclasses import dataclass
from pathlib import Path
from typing import Any

import pathspec
from tree_sitter import Language, Parser
import tree_sitter_go
import tree_sitter_javascript
import tree_sitter_python
import tree_sitter_typescript

SCHEMA_VERSION = "1.0.0"
EXTENSIONS = {
    ".py": "python", ".js": "javascript", ".jsx": "javascript",
    ".mjs": "javascript", ".cjs": "javascript", ".ts": "typescript",
    ".tsx": "tsx", ".go": "go",
}
SKIP_DIRS = {
    ".git", ".hg", ".svn", "node_modules", "vendor", "dist", "build",
    "coverage", ".venv", "venv", "__pycache__", ".next", "target", ".tox",
}
SENSITIVE_NAMES = {".env", ".npmrc", ".pypirc", "id_rsa", "id_ed25519", "credentials", "secrets.json"}
SENSITIVE_SUFFIXES = {".pem", ".key", ".p12", ".pfx", ".crt"}
DECLARATIONS = {
    "python": {"function_definition": "function", "class_definition": "class"},
    "javascript": {"function_declaration": "function", "class_declaration": "class", "method_definition": "method"},
    "typescript": {"function_declaration": "function", "class_declaration": "class", "method_definition": "method", "interface_declaration": "interface"},
    "tsx": {"function_declaration": "function", "class_declaration": "class", "method_definition": "method", "interface_declaration": "interface"},
    "go": {"function_declaration": "function", "method_declaration": "method", "type_spec": "class"},
}


@dataclass(frozen=True)
class AnalysisLimits:
    max_files: int = 2000
    max_file_bytes: int = 1_000_000
    max_total_bytes: int = 32_000_000

    def __post_init__(self) -> None:
        if min(self.max_files, self.max_file_bytes, self.max_total_bytes) < 1:
            raise ValueError("analysis limits must be positive")


def _id(*parts: str) -> str:
    digest = hashlib.sha256("\x00".join(parts).encode("utf-8")).hexdigest()[:24]
    return digest


def _evidence(path: str, start: int, end: int, language: str, method: str = "tree-sitter", resolution: str = "resolved", confidence: str = "high") -> dict[str, Any]:
    return {"path": path, "start_line": start, "end_line": end, "language": language,
            "method": method, "resolution": resolution, "confidence": confidence}


def _safe_name(name: str) -> bool:
    lower = name.lower()
    return lower in SENSITIVE_NAMES or lower.startswith(".env.") or Path(lower).suffix in SENSITIVE_SUFFIXES


def _parser(language: str) -> Parser:
    if language == "python":
        grammar = tree_sitter_python.language()
    elif language == "javascript":
        grammar = tree_sitter_javascript.language()
    elif language == "typescript":
        grammar = tree_sitter_typescript.language_typescript()
    elif language == "tsx":
        grammar = tree_sitter_typescript.language_tsx()
    elif language == "go":
        grammar = tree_sitter_go.language()
    else:
        raise ValueError(f"unsupported language: {language}")
    return Parser(Language(grammar))


def _gitignore(root: Path) -> pathspec.GitIgnoreSpec:
    source = root / ".gitignore"
    if not source.is_file() or source.is_symlink():
        return pathspec.GitIgnoreSpec.from_lines([])
    # Ignore files are input data. A large ignore file should not consume unbounded memory.
    try:
        if source.stat().st_size > 100_000:
            return pathspec.GitIgnoreSpec.from_lines([])
        return pathspec.GitIgnoreSpec.from_lines(source.read_text(encoding="utf-8", errors="replace").splitlines())
    except OSError:
        return pathspec.GitIgnoreSpec.from_lines([])


def discover(root: Path, limits: AnalysisLimits) -> tuple[list[tuple[str, str, bytes]], list[dict[str, str]], str | None]:
    """Return supported source files, skipped files, and any reached repository limit."""
    if root.is_symlink() or not root.is_dir():
        raise ValueError("source must be an existing non-symlink directory")
    root = root.resolve(strict=True)
    ignore = _gitignore(root)
    files: list[tuple[str, str, bytes]] = []
    skipped: list[dict[str, str]] = []
    total = 0
    for current, directories, names in os.walk(root, topdown=True, followlinks=False):
        base = Path(current)
        directories[:] = sorted(d for d in directories if d not in SKIP_DIRS and not d.startswith(".")
                                and not (base / d).is_symlink()
                                and not ignore.match_file((base / d).relative_to(root).as_posix() + "/"))
        for name in sorted(names):
            path = base / name
            rel = path.relative_to(root).as_posix()
            if path.is_symlink():
                skipped.append({"path": rel, "reason": "symlink"})
                continue
            if _safe_name(name):
                skipped.append({"path": rel, "reason": "sensitive filename"})
                continue
            if ignore.match_file(rel):
                skipped.append({"path": rel, "reason": "gitignore"})
                continue
            language = EXTENSIONS.get(path.suffix.lower())
            if not language:
                continue
            if len(files) >= limits.max_files:
                return files, skipped, "file_limit"
            try:
                size = path.stat().st_size
                if not path.is_file() or size > limits.max_file_bytes:
                    skipped.append({"path": rel, "reason": "oversized or non-regular file"})
                    continue
                if total + size > limits.max_total_bytes:
                    return files, skipped, "byte_limit"
                data = path.read_bytes()
            except OSError as exc:
                skipped.append({"path": rel, "reason": f"read error: {type(exc).__name__}"})
                continue
            # Recheck after reading in case the file grew during scanning.
            if len(data) > limits.max_file_bytes:
                skipped.append({"path": rel, "reason": "oversized file"})
                continue
            if total + len(data) > limits.max_total_bytes:
                return files, skipped, "byte_limit"
            if b"\x00" in data:
                skipped.append({"path": rel, "reason": "binary file"})
                continue
            try:
                data.decode("utf-8")
            except UnicodeDecodeError:
                skipped.append({"path": rel, "reason": "non-UTF-8 file"})
                continue
            total += len(data)
            files.append((rel, language, data))
    return files, skipped, None


def _node_text(node: Any, data: bytes) -> str:
    return data[node.start_byte:node.end_byte].decode("utf-8", errors="replace")


def _import_targets(node: Any, language: str, data: bytes) -> list[str]:
    source = _node_text(node, data)
    if language == "python":
        match = re.match(r"\s*from\s+([\w.]+)\s+import\b", source)
        if match:
            return [match.group(1)]
        match = re.match(r"\s*import\s+(.+)", source, re.S)
        if match:
            return [part.strip().split()[0] for part in match.group(1).split(",") if part.strip()]
    elif language in {"javascript", "typescript", "tsx"}:
        match = re.search(r"\bfrom\s*['\"]([^'\"]+)['\"]|\bimport\s*['\"]([^'\"]+)['\"]", source)
        if match:
            return [match.group(1) or match.group(2)]
    elif language == "go":
        match = re.search(r'"([^"\n]+)"', source)
        if match:
            return [match.group(1)]
    return []


def _extract(path: str, language: str, data: bytes, file_id: str, nodes: list[dict[str, Any]], edges: list[dict[str, Any]], node_ids: set[str]) -> None:
    root = _parser(language).parse(data).root_node
    stack = [(root, False, False)]
    while stack:
        current, inside_class, inside_function = stack.pop()
        decl_type = DECLARATIONS[language].get(current.type)
        if decl_type:
            if language == "python" and current.type == "function_definition" and inside_class and not inside_function:
                decl_type = "method"
            name_node = current.child_by_field_name("name")
            if name_node is None and current.type == "type_spec":
                name_node = next((child for child in current.named_children if child.type == "type_identifier"), None)
            if name_node is not None:
                name = _node_text(name_node, data)
                if current.type == "type_spec":
                    body = current.child_by_field_name("type")
                    if body and body.type == "interface_type":
                        decl_type = "interface"
                    elif body and body.type != "struct_type":
                        decl_type = "module"
                start, end = current.start_point.row + 1, current.end_point.row + 1
                evidence = _evidence(path, start, end, language)
                entity_id = _id("symbol", path, decl_type, name, str(start))
                nodes.append({"id": entity_id, "type": decl_type, "name": name, "evidence": evidence})
                node_ids.add(entity_id)
                edges.append({"id": _id("defines", file_id, entity_id), "type": "DEFINES", "source": file_id, "target": entity_id, "evidence": evidence})
        is_import = (language == "python" and current.type in {"import_statement", "import_from_statement"}) or \
                    (language in {"javascript", "typescript", "tsx"} and current.type == "import_statement") or \
                    (language == "go" and current.type == "import_spec")
        if is_import:
            for target in _import_targets(current, language, data):
                evidence = _evidence(path, current.start_point.row + 1, current.end_point.row + 1,
                                     language, resolution="unresolved", confidence="medium")
                dep_id = _id("dependency", language, target)
                if dep_id not in node_ids:
                    nodes.append({"id": dep_id, "type": "module", "name": target, "evidence": evidence})
                    node_ids.add(dep_id)
                edges.append({"id": _id("imports", file_id, dep_id, str(current.start_byte)), "type": "IMPORTS",
                              "source": file_id, "target": dep_id, "evidence": evidence})
        child_in_class = inside_class or (language == "python" and current.type == "class_definition")
        child_in_function = inside_function or (language == "python" and current.type == "function_definition")
        stack.extend((child, child_in_class, child_in_function) for child in reversed(current.named_children))


def _onboarding(files: list[tuple[str, str, bytes]], nodes: list[dict[str, Any]], limit_reason: str | None) -> str:
    counts: dict[str, int] = {}
    for _, language, _ in files:
        counts[language] = counts.get(language, 0) + 1
    lines = ["# Repository onboarding", "", "## Source inventory", ""]
    if limit_reason:
        lines.extend([f"**Partial analysis:** stopped at the configured {limit_reason.replace('_', ' ')}. Findings below cover only the analyzed files.", ""])
    lines.extend(f"- {language}: {count} source file(s)" for language, count in sorted(counts.items()))
    lines.extend(["", "## Suggested reading order", ""])
    entry_names = {"main.py", "app.py", "index.js", "index.ts", "main.go", "server.go"}
    prioritized = sorted(files, key=lambda item: (Path(item[0]).name not in entry_names, item[0]))[:20]
    for path, _, _ in prioritized:
        lines.append(f"- `{path}:1`")
    if not prioritized:
        lines.append("No supported source files were found.")
    symbols = [n for n in nodes if n["type"] in {"class", "interface", "function", "method"}]
    lines.extend(["", "## Extracted symbols", ""])
    for item in symbols[:30]:
        ev = item["evidence"]
        lines.append(f"- {item['type']} `{item['name']}` — `{ev['path']}:{ev['start_line']}`")
    if not symbols:
        lines.append("No supported declarations were found.")
    lines.extend(["", "These findings come from static syntax analysis. Reading order is a suggestion; runtime behavior and installation steps have not been verified.", ""])
    return "\n".join(lines)


def _resolve_import(source_path: str, target: str, language: str, file_ids: dict[str, str]) -> str | None:
    """Resolve only literal imports that identify a unique file in this snapshot."""
    parent = posixpath.dirname(source_path)
    stem: str | None = None
    if language == "python":
        dots = len(target) - len(target.lstrip("."))
        if dots:
            base = parent
            for _ in range(dots - 1):
                base = posixpath.dirname(base)
            stem = posixpath.normpath(posixpath.join(base, target[dots:].replace(".", "/")))
        else:
            stem = target.replace(".", "/")
        candidates = [stem + ".py", posixpath.join(stem, "__init__.py")]
    elif language in {"javascript", "typescript", "tsx"} and target.startswith("."):
        stem = posixpath.normpath(posixpath.join(parent, target))
        candidates = [stem] + [stem + ext for ext in (".js", ".jsx", ".mjs", ".cjs", ".ts", ".tsx")]
        candidates += [posixpath.join(stem, "index" + ext) for ext in (".js", ".jsx", ".ts", ".tsx")]
    else:
        return None
    matches = {file_ids[candidate] for candidate in candidates if candidate in file_ids}
    return next(iter(matches)) if len(matches) == 1 else None


def analyze(source: str | Path, limits: AnalysisLimits | None = None,
            repository_key: str | None = None, snapshot_ref: str | None = None) -> dict[str, Any]:
    root = Path(source)
    limits = limits or AnalysisLimits()
    files, skipped, limit_reason = discover(root, limits)
    digest = hashlib.sha256()
    for path, _, data in files:
        digest.update(path.encode("utf-8") + b"\x00" + hashlib.sha256(data).digest())
    content_sha256 = digest.hexdigest()
    snapshot_id = snapshot_ref or content_sha256
    repository_id = _id("repository", repository_key or str(root.resolve()))
    analysis_id = _id(repository_id, snapshot_id, SCHEMA_VERSION)
    repo_node_id = _id("repository", repository_id)
    nodes: list[dict[str, Any]] = [{"id": repo_node_id, "type": "repository", "name": root.name,
                                    "evidence": _evidence("", 0, 0, "", method="repository")}]
    node_ids = {repo_node_id}
    edges: list[dict[str, Any]] = []
    file_inventory: list[dict[str, Any]] = []
    for path, language, data in files:
        file_id = _id("file", path)
        evidence = _evidence(path, 1, data.count(b"\n") + 1, language, method="repository")
        nodes.append({"id": file_id, "type": "file", "name": path, "evidence": evidence})
        node_ids.add(file_id)
        edges.append({"id": _id("contains", repo_node_id, file_id), "type": "CONTAINS",
                      "source": repo_node_id, "target": file_id, "evidence": evidence})
        file_inventory.append({"path": path, "language": language, "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()})
        _extract(path, language, data, file_id, nodes, edges, node_ids)
    file_ids = {_file["path"]: _id("file", _file["path"]) for _file in file_inventory}
    node_by_id = {node["id"]: node for node in nodes}
    for edge in edges:
        if edge["type"] != "IMPORTS":
            continue
        target_node = node_by_id[edge["target"]]
        resolved = _resolve_import(edge["evidence"]["path"], target_node["name"],
                                   edge["evidence"]["language"], file_ids)
        if resolved:
            edge["target"] = resolved
            edge["evidence"]["resolution"] = "resolved"
            edge["evidence"]["confidence"] = "high"
    referenced = {edge["target"] for edge in edges}
    nodes = [node for node in nodes if node["type"] != "module" or node["id"] in referenced]
    graph = {"schema_version": SCHEMA_VERSION, "repository_id": repository_id,
             "analysis_id": analysis_id, "snapshot_id": snapshot_id, "nodes": nodes, "edges": edges}
    coverage = {"complete": limit_reason is None, "limit_reason": limit_reason,
                "analyzed_files": len(files), "analyzed_bytes": sum(len(data) for _, _, data in files)}
    return {"graph": graph, "files": file_inventory, "skipped": skipped, "content_sha256": content_sha256,
            "coverage": coverage, "onboarding_markdown": _onboarding(files, nodes, limit_reason),
            "limits": {"max_files": limits.max_files, "max_file_bytes": limits.max_file_bytes,
                       "max_total_bytes": limits.max_total_bytes}}
