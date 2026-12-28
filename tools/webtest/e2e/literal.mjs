// A value as JavaScript source. JSON alone is not safe inside a script: "</script>" and the
// U+2028/U+2029 line separators would end the string early.
export default (value) => JSON.stringify(value)
  .replace(/[<>/\u2028\u2029]/g, (c) => `\\u${c.charCodeAt(0).toString(16).padStart(4, '0')}`);
