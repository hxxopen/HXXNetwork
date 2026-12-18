
const fs = require('fs');
function canonicalize(x) {
  if (x === null || typeof x === 'boolean' || typeof x === 'string' || typeof x === 'number') {
    if (typeof x === 'number' && !Number.isFinite(x)) throw new Error('I-JSON forbids NaN/Infinity');
    return JSON.stringify(x);
  }
  if (Array.isArray(x)) return '[' + x.map(canonicalize).join(',') + ']';
  if (typeof x === 'object') {
    const keys = Object.keys(x).sort(); // ECMAScript UTF-16 code-unit order, as required by JCS
    return '{' + keys.map(k => JSON.stringify(k) + ':' + canonicalize(x[k])).join(',') + '}';
  }
  throw new Error('unsupported JSON value');
}
const req = JSON.parse(fs.readFileSync(0,'utf8'));
if (req.op === 'canonicalize') {
  process.stdout.write(canonicalize(req.value));
} else if (req.op === 'number') {
  const b = Buffer.from(req.hex,'hex');
  const n = b.readDoubleBE(0);
  if (!Number.isFinite(n)) throw new Error('non-finite');
  process.stdout.write(JSON.stringify(n));
} else {
  throw new Error('unknown op');
}
