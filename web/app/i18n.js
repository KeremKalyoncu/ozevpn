import tr from './tr.js';
import en from './en.js';

export const TEXT = { tr, en };

export function t(lang, key, vars = {}) {
  const text = (TEXT[lang] || TEXT.tr)[key] ?? key;
  return text.replace(/\{(\w+)\}/g, (all, name) => vars[name] ?? all);
}
