import json
import os
import tempfile
import unittest
from pathlib import Path

from repopilot import AnalysisLimits, analyze


FIXTURE = Path(__file__).resolve().parents[3] / "examples" / "four-languages"


class AnalyzerTests(unittest.TestCase):
    def test_four_language_fixture_has_source_backed_graph(self):
        result = analyze(FIXTURE)
        graph = result["graph"]
        self.assertEqual(graph["schema_version"], "1.0.0")
        self.assertEqual({f["language"] for f in result["files"]}, {"python", "go", "javascript", "typescript"})
        symbols = {(n["type"], n["name"]) for n in graph["nodes"]}
        self.assertIn(("class", "Greeter"), symbols)
        self.assertIn(("method", "hello"), symbols)
        self.assertIn(("interface", "RequestContext"), symbols)
        self.assertIn(("function", "boot"), symbols)
        self.assertIn(("method", "Hello"), symbols)
        self.assertTrue(any(e["type"] == "IMPORTS" for e in graph["edges"]))
        ids = {n["id"] for n in graph["nodes"]}
        self.assertEqual(len(ids), len(graph["nodes"]))
        for edge in graph["edges"]:
            self.assertIn(edge["source"], ids)
            self.assertIn(edge["target"], ids)
        for node in graph["nodes"]:
            evidence = node["evidence"]
            self.assertGreaterEqual(evidence["end_line"], evidence["start_line"])
            self.assertFalse(Path(evidence["path"]).is_absolute())
        self.assertIn("app.py:1", result["onboarding_markdown"])

    def test_snapshot_is_deterministic_and_changes_with_source(self):
        with tempfile.TemporaryDirectory() as folder:
            source = Path(folder) / "main.py"
            source.write_text("def one():\n    pass\n")
            first = analyze(folder)
            self.assertEqual(first, analyze(folder))
            source.write_text("def two():\n    pass\n")
            second = analyze(folder)
            self.assertNotEqual(first["graph"]["snapshot_id"], second["graph"]["snapshot_id"])

    def test_ignore_sensitive_binary_and_symlink(self):
        with tempfile.TemporaryDirectory() as folder, tempfile.TemporaryDirectory() as outside:
            root = Path(folder)
            (root / ".gitignore").write_text("ignored.py\n")
            (root / "ignored.py").write_text("def ignored(): pass\n")
            (root / ".env").write_text("SECRET=abc\n")
            (root / "binary.py").write_bytes(b"\x00\x01")
            (root / ".private").mkdir()
            (root / ".private" / "secret.py").write_text("SECRET = 'do not index'\n")
            (Path(outside) / "escape.py").write_text("def secret(): pass\n")
            (root / "escape.py").symlink_to(Path(outside) / "escape.py")
            result = analyze(root)
            self.assertEqual(result["files"], [])
            reasons = {entry["path"]: entry["reason"] for entry in result["skipped"]}
            self.assertEqual(reasons["ignored.py"], "gitignore")
            self.assertEqual(reasons[".env"], "sensitive filename")
            self.assertEqual(reasons["binary.py"], "binary file")
            self.assertEqual(reasons["escape.py"], "symlink")

    def test_limits_return_labeled_partial_repository(self):
        with tempfile.TemporaryDirectory() as folder:
            root = Path(folder)
            (root / "a.py").write_text("a = 1\n")
            (root / "b.py").write_text("b = 2\n")
            result = analyze(root, AnalysisLimits(max_files=1))
            self.assertEqual([file["path"] for file in result["files"]], ["a.py"])
            self.assertEqual(result["coverage"]["limit_reason"], "file_limit")
            self.assertFalse(result["coverage"]["complete"])
            self.assertIn("Partial analysis", result["onboarding_markdown"])
            byte_limited = analyze(root, AnalysisLimits(max_total_bytes=6))
            self.assertEqual(byte_limited["coverage"]["limit_reason"], "byte_limit")
            self.assertEqual(len(byte_limited["files"]), 1)

    def test_input_is_never_executed(self):
        with tempfile.TemporaryDirectory() as folder:
            root = Path(folder)
            marker = root / "EXECUTED"
            (root / "main.py").write_text(f"from pathlib import Path\nPath({str(marker)!r}).write_text('bad')\n")
            analyze(root)
            self.assertFalse(marker.exists())

    def test_literal_local_import_resolves_to_file(self):
        with tempfile.TemporaryDirectory() as folder:
            root = Path(folder)
            (root / "package").mkdir()
            (root / "package" / "main.py").write_text("from .helpers import answer\n")
            (root / "package" / "helpers.py").write_text("def answer(): return 42\n")
            (root / "front.ts").write_text("import { answer } from './helper';\n")
            (root / "helper.ts").write_text("export function answer() { return 42; }\n")
            graph = analyze(root)["graph"]
            by_id = {node["id"]: node for node in graph["nodes"]}
            links = [(by_id[e["source"]]["name"], by_id[e["target"]]["name"], e["evidence"]["resolution"])
                     for e in graph["edges"] if e["type"] == "IMPORTS"]
            self.assertIn(("package/main.py", "package/helpers.py", "resolved"), links)
            self.assertIn(("front.ts", "helper.ts", "resolved"), links)


if __name__ == "__main__":
    unittest.main()
