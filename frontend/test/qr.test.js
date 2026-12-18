const test = require("node:test");
const assert = require("node:assert");
const Q = require("../dist/qr.js");

function bit(x, i) { return (x >>> i) & 1; }

test("size and version follow the text length (level M)", () => {
  assert.strictEqual(Q.encode("A").version, 1);
  assert.strictEqual(Q.encode("A").size, 21);
  assert.strictEqual(Q.encode("https://192.168.1.10:8443/s/abcdefgh").version, 3);
  assert.strictEqual(Q.encode("x".repeat(213)).version, 10);
  assert.throws(() => Q.encode("x".repeat(214)));
});

test("finder patterns, timing and the dark module are in place", () => {
  const q = Q.encode("https://192.168.1.10:8443/s/abcdefgh"), n = q.size, m = q.modules;
  for (const [ox, oy] of [[0, 0], [n - 7, 0], [0, n - 7]]) {
    for (let y = 0; y < 7; y++) for (let x = 0; x < 7; x++) {
      const edge = Math.max(Math.abs(x - 3), Math.abs(y - 3));
      assert.strictEqual(m[oy + y][ox + x], edge !== 2, `finder ${ox},${oy} at ${x},${y}`);
    }
  }
  for (let i = 8; i < n - 8; i++) { assert.strictEqual(m[6][i], i % 2 === 0); assert.strictEqual(m[i][6], i % 2 === 0); }
  assert.strictEqual(m[n - 8][8], true);
});

test("the two format copies agree and are a valid BCH word for level M", () => {
  for (const text of ["A", "hello", "https://10.0.0.5:8443/s/k3m9x7qa", "z".repeat(150)]) {
    const q = Q.encode(text), n = q.size, m = q.modules;
    let a = 0;
    const first = [[8, 0], [8, 1], [8, 2], [8, 3], [8, 4], [8, 5], [8, 7], [8, 8], [7, 8], [5, 8], [4, 8], [3, 8], [2, 8], [1, 8], [0, 8]];
    first.forEach(([x, y], i) => { if (m[y][x]) a |= 1 << i; });
    let b = 0;
    for (let i = 0; i < 8; i++) if (m[8][n - 1 - i]) b |= 1 << i;
    for (let i = 8; i < 15; i++) if (m[n - 15 + i][8]) b |= 1 << i;
    assert.strictEqual(a, b, text);
    const data = (a ^ 0x5412);
    assert.strictEqual(data >>> 13, 0, "level M is bits 00");
    assert.strictEqual((data >>> 10) & 7, q.mask);
    let rem = data >>> 10;
    for (let i = 0; i < 10; i++) rem = (rem << 1) ^ ((rem >>> 9) * 0x537);
    assert.strictEqual(rem, data & 0x3FF);
  }
});

test("versions 7 and up carry version information", () => {
  const q = Q.encode("y".repeat(120)), n = q.size;
  assert.ok(q.version >= 7);
  let bits = 0;
  for (let i = 0; i < 18; i++) if (q.modules[Math.floor(i / 3)][n - 11 + (i % 3)]) bits |= 1 << i;
  assert.strictEqual(bits >>> 12, q.version);
  let rem = q.version;
  for (let i = 0; i < 12; i++) rem = (rem << 1) ^ ((rem >>> 11) * 0x1F25);
  assert.strictEqual(rem, bits & 0xFFF);
});

test("toSVG draws a white square with one dark path", () => {
  const svg = Q.toSVG("hello");
  assert.ok(svg.startsWith("<svg") && svg.includes('fill="#fff"') && svg.includes("<path"));
});
