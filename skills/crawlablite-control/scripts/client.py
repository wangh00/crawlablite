"""Crawlablite API client. Credentials come only from the execution environment."""
import argparse
import http.client
import json
import os
import re
import sys
import urllib.error
import urllib.parse
import urllib.request

MAX_RESPONSE = 2 * 1024 * 1024
class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        raise RuntimeError('API redirects are disabled to avoid forwarding credentials')

def identifier(value):
    if not re.fullmatch(r'[0-9a-fA-F]{24}', value) or value == '0' * 24:
        raise argparse.ArgumentTypeError('ID must be a nonzero 24-character ObjectID')
    return value.lower()

def validate_args(result):
    if not isinstance(result, list) or any(not isinstance(v, str) for v in result):
        raise argparse.ArgumentTypeError('args must contain strings only')
    if len(result) > 256 or any('\x00' in v for v in result) or sum(len(v.encode('utf-8')) for v in result) > 65536:
        raise argparse.ArgumentTypeError('args exceed 256 items / 64 KiB or contain NUL')
    return list(result)

def argument_array(value):
    try:
        return validate_args(json.loads(value))
    except json.JSONDecodeError as exc:
        raise argparse.ArgumentTypeError('args must be a JSON array') from exc

def parameter_text(value):
    if not isinstance(value, str) or '\x00' in value or len(value.encode('utf-8')) > 65536:
        raise RuntimeError('parameter text exceeds 64 KiB or contains NUL')
    return {'args': [], 'use_args': True} if not value.strip() else {'param': value, 'use_args': False}

def request(method, path, payload=None, query=None):
    base = os.environ.get('CRAWLABLITE_BASE_URL', 'http://127.0.0.1:8080/api').rstrip('/')
    parsed = urllib.parse.urlsplit(base)
    if parsed.scheme not in ('http', 'https') or not parsed.hostname or parsed.username is not None or parsed.query or parsed.fragment:
        raise RuntimeError('Invalid CRAWLABLITE_BASE_URL; use an API root URL without credentials, query or fragment')
    token = os.environ.get('CRAWLABLITE_TOKEN', '').strip()
    if not token:
        raise RuntimeError('Set CRAWLABLITE_TOKEN in the execution environment')
    if any(c in token for c in '\r\n\x00'):
        raise RuntimeError('Invalid credential format')
    url = base + path + ('?' + urllib.parse.urlencode(query) if query else '')
    data = json.dumps(payload, ensure_ascii=False).encode('utf-8') if payload is not None else None
    req = urllib.request.Request(url, data=data, method=method, headers={'Authorization': token, 'Content-Type': 'application/json'})
    opener = urllib.request.build_opener(NoRedirect)
    try:
        with opener.open(req, timeout=15) as response:
            body = response.read(MAX_RESPONSE + 1)
            if len(body) > MAX_RESPONSE:
                raise RuntimeError('API response exceeds 2 MiB; request a smaller page')
            result = json.loads(body)
            if not isinstance(result, dict) or result.get('status') == 'error':
                raise RuntimeError('API returned an unsuccessful or invalid response')
            return result
    except urllib.error.HTTPError as exc:
        detail = exc.read(8192).decode('utf-8', errors='replace').replace(token, '[REDACTED]')
        raise RuntimeError(f'HTTP {exc.code}: {detail}') from exc
    except (urllib.error.URLError, http.client.HTTPException, TimeoutError, ConnectionError) as exc:
        suffix = ' The write may have succeeded; inspect task state before retrying.' if method != 'GET' else ''
        raise RuntimeError('API connection failed.' + suffix) from exc
    # Intentionally no retries: writes may succeed before a response is lost.

def parser():
    p = argparse.ArgumentParser(description='Crawlablite API control')
    sub = p.add_subparsers(dest='action', required=True)
    sub.add_parser('check', help='Read-only connection, identity, permissions and expiry check')
    ls = sub.add_parser('list')
    ls.add_argument('target', choices=['spiders', 'nodes', 'projects', 'tasks'])
    ls.add_argument('--page', type=int, default=1); ls.add_argument('--size', type=int, default=100)
    for action in ['spider', 'task', 'presets']:
        sub.add_parser(action).add_argument('id', type=identifier)
    hints = sub.add_parser('hints', help='Read-only argparse declarations; never executes the entry')
    hints.add_argument('id', type=identifier); hints.add_argument('--cmd')
    for action in ['policy', 'results', 'sync-results']:
        cmd = sub.add_parser(action); cmd.add_argument('id', type=identifier)
        if action == 'results':
            cmd.add_argument('--size', type=int, default=100); cmd.add_argument('--before', type=identifier); cmd.add_argument('--preview', action='store_true')
        if action == 'sync-results':
            cmd.add_argument('--yes', action='store_true')
    logs = sub.add_parser('logs'); logs.add_argument('id', type=identifier)
    logs.add_argument('--page', type=int, default=1); logs.add_argument('--size', type=int, default=200)
    run = sub.add_parser('run'); run.add_argument('id', type=identifier)
    parameters = run.add_mutually_exclusive_group()
    parameters.add_argument('--args', type=argument_array, default=None, help='Explicit argv JSON; [] explicitly clears saved parameters')
    parameters.add_argument('--param', help='Explicit parameter text; empty text clears saved parameters')
    run.add_argument('--preset', help='Exact preset name or ID; only parameters and timeout are applied')
    run.add_argument('--cmd')
    run.add_argument('--mode', choices=['random', 'selected-nodes', 'all-nodes'], default=None, help='Omit to retain crawler configuration')
    run.add_argument('--node', action='append', type=identifier, default=None)
    run.add_argument('--timeout', type=int, default=None); run.add_argument('--yes', action='store_true')
    cancel = sub.add_parser('cancel'); cancel.add_argument('id', type=identifier); cancel.add_argument('--yes', action='store_true')
    return p

def preset_payload(spider_id, choice):
    state = request('GET', f'/spiders/{spider_id}/run-presets').get('data')
    if not isinstance(state, dict) or not isinstance(state.get('presets'), list):
        raise RuntimeError('Invalid preset response')
    matches = [p for p in state['presets'] if isinstance(p, dict) and (p.get('id') == choice or p.get('name') == choice)]
    if len(matches) != 1:
        raise RuntimeError('Preset missing or ambiguous. Read presets and choose an exact name or ID.')
    preset = matches[0]
    timeout = preset.get('timeout_seconds', 0)
    if type(timeout) is not int or not 0 <= timeout <= 604800:
        raise RuntimeError('Invalid preset timeout')
    mode = preset.get('use_args', False)
    if type(mode) is not bool:
        raise RuntimeError('Invalid preset parameter mode')
    payload = {'args': validate_args(preset.get('args', [])), 'use_args': True} if mode else parameter_text(preset.get('param', ''))
    payload['timeout_seconds'] = timeout
    return payload

def execute(opts):
    action = opts.action
    if action in ('run', 'cancel', 'sync-results') and not opts.yes:
        raise RuntimeError('Mutation requires --yes after explicit user authorization')
    if action in ('list', 'logs') and (opts.page < 1 or not 1 <= opts.size <= 1000):
        raise RuntimeError('page must be positive and size must be 1..1000')
    if action == 'check': return request('GET', '/integrations/context')
    if action == 'list': return request('GET', '/' + opts.target, query={'page': opts.page, 'size': opts.size})
    if action in ('spider', 'task'):
        return request('GET', ('/spiders/' if action == 'spider' else '/tasks/') + opts.id)
    if action == 'hints':
        return request('GET', f'/spiders/{opts.id}/argument-hints', query={'cmd': opts.cmd} if opts.cmd is not None else None)
    if action == 'presets': return request('GET', f'/spiders/{opts.id}/run-presets')
    if action == 'logs': return request('GET', f'/tasks/{opts.id}/logs', query={'page': opts.page, 'size': opts.size})
    if action == 'policy': return request('GET', f'/tasks/{opts.id}/result-policy')
    if action == 'sync-results': return request('POST', f'/tasks/{opts.id}/result-sync', {})
    if action == 'results':
        if not 1 <= opts.size <= 1000: raise RuntimeError('size must be 1..1000')
        query = {'size': opts.size}
        if opts.before: query['before_id'] = opts.before
        if opts.preview: query['preview'] = '1'
        return request('GET', f'/tasks/{opts.id}/data-cursor', query=query)
    if action == 'cancel': return request('POST', f'/tasks/{opts.id}/cancel', {})
    if opts.timeout is not None and not 0 <= opts.timeout <= 604800:
        raise RuntimeError('timeout must be 0..604800 seconds')
    if opts.mode == 'selected-nodes' and not opts.node:
        raise RuntimeError('selected-nodes requires --node')
    if opts.node and opts.mode not in (None, 'selected-nodes'):
        raise RuntimeError('--node requires selected-nodes; it cannot be silently ignored')
    payload = preset_payload(opts.id, opts.preset) if opts.preset is not None else {}
    if opts.args is not None:
        payload.pop('param', None); payload.update({'args': opts.args, 'use_args': True})
    elif opts.param is not None:
        payload.pop('args', None); payload.update(parameter_text(opts.param))
    if opts.timeout is not None: payload['timeout_seconds'] = opts.timeout
    mode = opts.mode or ('selected-nodes' if opts.node else None)
    if mode is not None: payload['mode'] = mode
    if opts.node is not None: payload['node_ids'] = opts.node
    if opts.cmd is not None:
        if not opts.cmd.strip() or '\x00' in opts.cmd or len(opts.cmd.encode('utf-8')) > 65536:
            raise RuntimeError('Invalid or oversized command')
        payload['cmd'] = opts.cmd
    # Omitted args/mode/command/nodes retain the crawler configuration.
    return request('POST', f'/spiders/{opts.id}/run', payload)

if __name__ == '__main__':
    if hasattr(sys.stdout, 'reconfigure'): sys.stdout.reconfigure(encoding='utf-8')
    if hasattr(sys.stderr, 'reconfigure'): sys.stderr.reconfigure(encoding='utf-8', errors='replace')
    try:
        print(json.dumps(execute(parser().parse_args()), ensure_ascii=False, indent=2))
    except (RuntimeError, argparse.ArgumentTypeError, json.JSONDecodeError, ValueError) as exc:
        print(str(exc), file=sys.stderr); sys.exit(1)
