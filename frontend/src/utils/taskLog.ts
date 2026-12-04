// Presentation only. The server's bounded log window and raw download stay intact.
export const taskLogLevels = ['TRACE', 'DEBUG', 'INFO', 'SUCCESS', 'WARNING', 'ERROR', 'CRITICAL', 'OTHER'] as const;
export type TaskLogLevel = typeof taskLogLevels[number];
export interface TaskLogEntry {
  level: TaskLogLevel;
  lines: string[];
  raw: string;
  sourceLine: number;
}

const levelPattern = 'TRACE|DEBUG|INFO|SUCCESS|WARNING|WARN|ERROR|CRITICAL|FATAL|PANIC';
const loguru = new RegExp(`^\\d{4}-\\d{2}-\\d{2}[ T]\\d{2}:\\d{2}:\\d{2}[^|]*\\|\\s*(${levelPattern})\\s*\\|`, 'i');
const prefix = new RegExp(`^(?:\\[(${levelPattern})\\]|(${levelPattern})(?=[:\\s]))(?:\\s|:|$)`, 'i');
const dated = new RegExp(`^(?:\\[)?\\d{4}[-/]\\d{2}[-/]\\d{2}[ T]\\d{2}:\\d{2}:\\d{2}(?:[.,]\\d+)?(?:Z|[+-]\\d{2}:?\\d{2})?(?:\\])?\\s+(?:[-|]\\s*)?(?:\\[(${levelPattern})\\]|(${levelPattern})(?=[:\\s|]))(?:\\s|:|\\||$)`, 'i');
const standard = new RegExp(`^\\d{4}-\\d{2}-\\d{2}[ T]\\d{2}:\\d{2}:\\d{2}(?:[.,]\\d+)?(?:Z|[+-]\\d{2}:?\\d{2})? - [^\\r\\n]{1,160}? - (${levelPattern}) - `, 'i');

export function cleanLogText(text: string): string {
  return text
    // Strip OSC hyperlinks/title sequences and ANSI CSI; never interpret HTML.
    .replace(/\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)/g, '')
    .replace(/(?:\x1b\[|\x9b)[0-?]*[ -/]*[@-~]/g, '')
    .replace(/[\x00-\x08\x0b\x0c\x0e-\x1f\x7f]/g, '')
    .replace(/\r$/gm, '');
}

function levelOf(value: unknown): TaskLogLevel {
  if (value && typeof value === 'object') value = (value as {name?: unknown}).name;
  if (typeof value !== 'string') return 'OTHER';
  const name = value.toUpperCase();
  if (name === 'WARN') return 'WARNING';
  if (name === 'FATAL' || name === 'PANIC') return 'CRITICAL';
  return taskLogLevels.includes(name as TaskLogLevel) ? name as TaskLogLevel : 'OTHER';
}

function header(line: string): {level: TaskLogLevel; text: string} | undefined {
  const text = cleanLogText(line);
  if (text.trimStart().startsWith('{')) {
    try {
      const json = JSON.parse(text);
      const r = json?.record && typeof json.record === 'object' ? json.record : json;
      const level = levelOf(r?.level ?? r?.levelname ?? r?.severity);
      const message = r?.message ?? r?.msg;
      if (level !== 'OTHER' && typeof message === 'string') {
        // Loguru's text includes its formatted traceback. Keep it, not a partial
        // reconstruction from record.exception (which may only contain metadata).
        if (json.record && typeof json.text === 'string' && json.text) {
          return {level, text: cleanLogText(json.text).replace(/\n$/, '')};
        }
        const time = r.timestamp ?? r.time ?? r.ts;
        const stamp = typeof time === 'string' ? time : typeof time?.repr === 'string' ? time.repr : '';
        const name = typeof r.name === 'string' ? r.name : typeof r.logger === 'string' ? r.logger : '';
        const exception = typeof r.exception === 'string' ? r.exception : typeof r.error?.stack === 'string' ? r.error.stack : '';
        return {level, text: cleanLogText(`${stamp ? stamp + ' | ' : ''}${level} | ${name ? name + ' - ' : ''}${message}${exception ? '\n' + exception : ''}`)};
      }
    } catch { /* Partial/invalid JSON remains plain text, never drops output. */ }
  }
  for (const pattern of [loguru, prefix, dated, standard]) {
    const match = text.match(pattern);
    if (match) return {level: levelOf(match[1] || match[2]), text};
  }
  return undefined;
}

const tracebackStart = /^(?:Traceback \(most recent call last\):|\s*\+ Exception Group Traceback)/;
const tracebackLine = /^(?:\s|[│└├╰╭┌┐┘┬┴─>^~]|During handling of the above exception|The above exception was the direct cause|[\w.]+(?:Error|Exception|Warning|Interrupt|Exit|Group)(?::|$))/;

export function parseTaskLog(content: string): TaskLogEntry[] {
  if (!content) return [];
  const result: TaskLogEntry[] = [];
  let traceback = false;
  for (const [i, raw] of content.split('\n').entries()) {
    const parsed = header(raw), text = cleanLogText(raw), previous = result[result.length - 1];
    if (parsed) {
      result.push({level: parsed.level, lines: parsed.text.split('\n'), raw, sourceLine: i + 1});
      traceback = false;
    } else if (tracebackStart.test(text)) {
      if (previous && ['ERROR', 'CRITICAL'].includes(previous.level)) {
        previous.lines.push(text); previous.raw += '\n' + raw;
      } else result.push({level: 'ERROR', lines: [text], raw, sourceLine: i + 1});
      traceback = true;
    } else if (traceback && previous && (text === '' || tracebackLine.test(text))) {
      previous.lines.push(text); previous.raw += '\n' + raw;
    } else {
      // print()/unrecognized output does not inherit the preceding log's level.
      result.push({level: 'OTHER', lines: [text], raw, sourceLine: i + 1});
      traceback = false;
    }
  }
  return result;
}

export function filterTaskLog(entries: TaskLogEntry[], level = 'ALL', keyword = ''): TaskLogEntry[] {
  const query = keyword.trim().toLocaleLowerCase();
  return entries.filter(entry => (level === 'ALL' || entry.level === level)
    && (!query || entry.lines.join('\n').toLocaleLowerCase().includes(query)));
}

export function taskLogView(entries: TaskLogEntry[]) {
  const lines: string[] = [], levels: TaskLogLevel[] = [];
  let chars = 0, clipped = false;
  outer: for (const entry of entries) for (const line of entry.lines) {
    if (lines.length >= 4000 || chars + line.length > 512 * 1024) {clipped = true; break outer;}
    lines.push(line); levels.push(entry.level); chars += line.length + 1;
  }
  return {text: lines.join('\n'), levels, clipped};
}
