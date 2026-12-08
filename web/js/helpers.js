export function nowStamp(locale = 'tr-TR') {
  try {
    return new Date().toLocaleTimeString(locale, { hour12: false });
  } catch {
    return '';
  }
}

export function formatDuration(sec) {
  const s = Math.max(0, Math.floor(Number(sec) || 0));
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  const rem = s % 60;
  const pad = (n) => String(n).padStart(2, '0');
  return h > 0 ? `${pad(h)}:${pad(m)}:${pad(rem)}` : `${pad(m)}:${pad(rem)}`;
}

export function formatBytes(n) {
  const b = Number(n) || 0;
  if (b < 1024) return `${b} B`;
  if (b < 1048576) return `${(b / 1024).toFixed(1)} KB`;
  if (b < 1073741824) return `${(b / 1048576).toFixed(1)} MB`;
  return `${(b / 1073741824).toFixed(2)} GB`;
}

export function maskLanAddr(addr, masked = false) {
  if (!addr || !masked) return addr;
  return String(addr).replace(/^(\d+\.\d+)\.\d+\.\d+/, '$1.•••.•••');
}

export function cleanClientDomain(raw) {
  let d = String(raw || '').trim().toLowerCase();
  d = d.replace(/^https?:\/\//, '').split('/')[0].split(':')[0].replace(/^\*\./, '').replace(/^www\./, '').trim();
  if (!d || d.length > 253) return '';
  if (!/^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+$/.test(d)) return '';
  if (/^\d+\.\d+\.\d+\.\d+$/.test(d)) return '';
  return d;
}

export function cleanAppName(raw) {
  let s = String(raw || '').trim().replace(/^["']+|["']+$/g, '');
  if (!s || s.includes('..')) return '';
  const slashIdx = Math.max(s.lastIndexOf('/'), s.lastIndexOf('\\'));
  if (slashIdx !== -1) s = s.slice(slashIdx + 1);
  s = s.trim().toLowerCase();
  if (!s) return '';
  if (!s.endsWith('.exe')) s += '.exe';
  if (s.length > 128 || !/^[a-z0-9][a-z0-9._-]{0,122}\.exe$/.test(s)) return '';
  return s;
}

export function scrubDiagnosticText(s) {
  return String(s || '')
    .replace(/\b(?:\d{1,3}\.){3}\d{1,3}\b/g, '[IP]')
    .replace(/(?:[0-9a-f]{2}[:-]){5}[0-9a-f]{2}/gi, '[MAC]')
    .replace(/[A-Za-z0-9+/]{38,}={0,2}/g, '[KEY]');
}
