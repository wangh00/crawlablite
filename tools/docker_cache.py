"""Exact-ID BuildKit cleanup helpers. Never prune images, containers or volumes."""
import json
import re
import subprocess

# These describe this repository's builds, not arbitrary source.local caches.
PROJECT_DESCRIPTION = re.compile(
    r"crawlablite|deployment/frontend-v0\.2\.|"
    r"\[(?:crawlablite-[\w-]+|runtime-prebuilt(?:-binary|-ui)?)\s",
    re.I,
)


def docker(*args, capture=True):
    return subprocess.check_output(["docker", *args], text=True) if capture else subprocess.check_call(["docker", *args])


def records():
    return [json.loads(line) for line in docker("buildx", "du", "--builder", "default", "--format", "json").splitlines() if line.strip()]


def owned(row):
    return bool(PROJECT_DESCRIPTION.search(row.get("Description", "")))


def prune_exact(ids):
    ids = sorted(set(ids))
    if not ids:
        return {"requested": [], "removed": [], "output": ""}
    assert all(re.fullmatch(r"[a-z0-9]{8,64}", x) for x in ids), "Invalid cache ID"
    before = {x["ID"]: x for x in records()}
    for id_ in ids:
        row = before[id_]
        assert row.get("Reclaimable") is True and owned(row), "Unowned/in-use cache"
    selector = "id~=^(" + "|".join(ids) + ")$"
    output = docker("buildx", "prune", "--builder", "default", "--all", "--force", "--filter", selector)
    after = {x["ID"]: x for x in records()}
    removed = set(before) - set(after)
    assert removed <= set(ids), "Unexpected cache removal; inspect evidence before continuing"
    return {"requested": ids, "removed": sorted(removed), "output": output}
