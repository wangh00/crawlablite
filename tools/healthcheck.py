import json
import urllib.request
with urllib.request.urlopen('http://127.0.0.1:8080/api/health', timeout=4) as response:
    if json.load(response).get('status') != 'ok':
        raise SystemExit(1)
