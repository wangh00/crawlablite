"""Offline checks that both downloadable Skills are shipped and hash-verified."""
import importlib.util
from pathlib import Path
import re
import unittest

ROOT = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location("runtime_builder", ROOT / "scripts/build-runtime-image.py")
builder = importlib.util.module_from_spec(spec)
spec.loader.exec_module(builder)


class SkillPackagingTests(unittest.TestCase):
    def test_all_download_resources_are_verified_in_image(self):
        manifest = {"deployment/backend-fixture/server": "binary", "deployment/frontend-fixture/index.html": "index"}
        for name in ["crawlablite-control", "crawlablite-adapt"]:
            for p in (ROOT / "skills" / name).rglob("*"):
                if p.is_file() and (p.suffix in {".md", ".yaml", ".json"} or p.name == "client.py"):
                    manifest[p.relative_to(ROOT).as_posix()] = builder.sha(p)
        result = builder.image_file_manifest(manifest, "deployment/backend-fixture/server", "deployment/frontend-fixture")
        self.assertEqual(len(result), 10)  # two control + six adapt + binary + index
        for source, digest in manifest.items():
            if source.startswith("skills/"):
                self.assertEqual(result["/app/" + source], digest)

    def test_docker_copies_every_packaged_resource(self):
        dockerfile = (ROOT / "Dockerfile").read_text(encoding="utf-8")
        copies = re.findall(r"^COPY (skills/\S+) (/skills/\S+)$", dockerfile, re.M)
        expected = {"skills/crawlablite-control/SKILL.md", "skills/crawlablite-control/scripts/client.py",
                    "skills/crawlablite-adapt/SKILL.md", "skills/crawlablite-adapt/agents/openai.yaml",
                    *(p.relative_to(ROOT).as_posix() for p in (ROOT / "skills/crawlablite-adapt/references").iterdir())}
        actual = set()
        for source, target in copies:
            self.assertEqual(target, "/" + source)
            path = ROOT / source
            if path.is_dir():
                actual.update(p.relative_to(ROOT).as_posix() for p in path.rglob("*") if p.is_file())
            else:
                actual.add(source)
        self.assertEqual(actual, expected)
        self.assertIn("FROM scratch AS skill-resources", dockerfile)
        self.assertEqual(dockerfile.count("COPY --from=skill-resources /skills/ /app/skills/"), 1)
        self.assertIn("CRAWLABLITE_ADAPT_SKILL_PATH=/app/skills/crawlablite-adapt", dockerfile)
        self.assertIn('"skills/crawlablite-adapt", backend, frontend', (ROOT / "scripts/build-runtime-image.py").read_text())


if __name__ == "__main__":
    unittest.main(verbosity=2)
