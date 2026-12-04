"""Regenerate isolated Python bindings from this repository's actual gRPC schemas.
Run using a dev venv containing grpcio-tools==1.84.0 / protobuf==7.36.2.
No protoc tools are installed in the production image.
"""
from pathlib import Path
import hashlib
import json
import re
import shutil
import subprocess
import sys

root = Path(__file__).resolve().parents[1]
sources = ["entity/request.proto", "entity/response.proto", "entity/response_code.proto",
           "entity/stream_message.proto", "entity/stream_message_code.proto", "services/task_service.proto"]
proto = root / "sdk/python/proto"
out = root / "sdk/python/crawlablite/_protocol"
out.mkdir(parents=True, exist_ok=True)
manifest = {}
for source in sources:
    src = root / "grpc/proto" / source
    dst = proto / source
    dst.parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(src, dst)
    manifest[source] = hashlib.sha256(src.read_bytes()).hexdigest()
subprocess.run([sys.executable, "-m", "grpc_tools.protoc", "-I" + str(proto),
                "--python_out=" + str(out), "--grpc_python_out=" + str(out), *sources], cwd=proto, check=True)
for directory in (out, out / "entity", out / "services"):
    (directory / "__init__.py").write_text("", encoding="utf-8")
for path in out.rglob("*.py"):
    text = path.read_text(encoding="utf-8")
    text = re.sub(r"from (entity|services) import ", r"from crawlablite._protocol.\1 import ", text)
    path.write_text(text, encoding="utf-8")
(proto / "schema-manifest.json").write_text(json.dumps(manifest, indent=2) + "\n", encoding="utf-8")
print("Generated task protocol bindings from six repository schemas")
