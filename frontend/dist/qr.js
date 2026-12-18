"use strict";
// A small QR code encoder: byte mode, error correction level M, versions 1 to 10 (up to 213 bytes).
// It exists because the app may not download a QR library (LCS-D21); it is checked against a real
// decoder in the step 4 work (see docs/baseline/lanterncast.sourcecode.md) and by structure tests.
(function (root) {
  // Level M: total codewords, error correction codewords per block, and [blocks, data codewords]
  // groups, for versions 1 to 10.
  var TABLE = [
    null,
    { total: 26, ecc: 10, groups: [[1, 16]] },
    { total: 44, ecc: 16, groups: [[1, 28]] },
    { total: 70, ecc: 26, groups: [[1, 44]] },
    { total: 100, ecc: 18, groups: [[2, 32]] },
    { total: 134, ecc: 24, groups: [[2, 43]] },
    { total: 172, ecc: 16, groups: [[4, 27]] },
    { total: 196, ecc: 18, groups: [[4, 31]] },
    { total: 242, ecc: 22, groups: [[2, 38], [2, 39]] },
    { total: 292, ecc: 22, groups: [[3, 36], [2, 37]] },
    { total: 346, ecc: 26, groups: [[4, 43], [1, 44]] }
  ];
  var ALIGN = [null, [], [6, 18], [6, 22], [6, 26], [6, 30], [6, 34], [6, 22, 38], [6, 24, 42], [6, 26, 46], [6, 28, 50]];

  function dataCapacity(v) { return TABLE[v].groups.reduce(function (a, g) { return a + g[0] * g[1]; }, 0); }

  function utf8(text) {
    if (typeof TextEncoder !== "undefined") { return Array.prototype.slice.call(new TextEncoder().encode(text)); }
    return Array.prototype.slice.call(Buffer.from(text, "utf8"));
  }

  function bit(x, i) { return ((x >>> i) & 1) !== 0; }

  function gfMul(x, y) {
    var z = 0;
    for (var i = 7; i >= 0; i--) { z = (z << 1) ^ ((z >>> 7) * 0x11D); z ^= ((y >>> i) & 1) * x; }
    return z & 0xFF;
  }
  function rsDivisor(degree) {
    var result = [];
    for (var i = 0; i < degree - 1; i++) { result.push(0); }
    result.push(1);
    var root = 1;
    for (var k = 0; k < degree; k++) {
      for (var j = 0; j < result.length; j++) {
        result[j] = gfMul(result[j], root);
        if (j + 1 < result.length) { result[j] ^= result[j + 1]; }
      }
      root = gfMul(root, 0x02);
    }
    return result;
  }
  function rsRemainder(data, divisor) {
    var result = divisor.map(function () { return 0; });
    data.forEach(function (b) {
      var factor = b ^ result.shift();
      result.push(0);
      divisor.forEach(function (coef, i) { result[i] ^= gfMul(coef, factor); });
    });
    return result;
  }

  // dataCodewords builds the bit stream: mode 0100, length, bytes, terminator, padding.
  function dataCodewords(bytes, v) {
    var bits = [];
    var put = function (val, n) { for (var i = n - 1; i >= 0; i--) { bits.push((val >>> i) & 1); } };
    put(4, 4);
    put(bytes.length, v < 10 ? 8 : 16);
    bytes.forEach(function (b) { put(b, 8); });
    var cap = dataCapacity(v) * 8;
    put(0, Math.min(4, cap - bits.length));
    while (bits.length % 8 !== 0) { bits.push(0); }
    for (var pad = 0xEC; bits.length < cap; pad ^= 0xEC ^ 0x11) { put(pad, 8); }
    var out = [];
    for (var i = 0; i < bits.length; i += 8) {
      var x = 0;
      for (var j = 0; j < 8; j++) { x = (x << 1) | bits[i + j]; }
      out.push(x);
    }
    return out;
  }

  function interleave(data, v) {
    var t = TABLE[v];
    var div = rsDivisor(t.ecc);
    var blocks = [], eccs = [], pos = 0;
    t.groups.forEach(function (g) {
      for (var i = 0; i < g[0]; i++) {
        var d = data.slice(pos, pos + g[1]);
        pos += g[1];
        blocks.push(d);
        eccs.push(rsRemainder(d, div));
      }
    });
    var out = [];
    var maxData = Math.max.apply(null, blocks.map(function (b) { return b.length; }));
    for (var i = 0; i < maxData; i++) { blocks.forEach(function (b) { if (i < b.length) { out.push(b[i]); } }); }
    for (var e = 0; e < t.ecc; e++) { eccs.forEach(function (b) { out.push(b[e]); }); }
    return out;
  }

  function Grid(v) {
    this.v = v;
    this.size = 17 + 4 * v;
    var n = this.size;
    this.m = []; this.fn = [];
    for (var y = 0; y < n; y++) { this.m.push(new Array(n).fill(false)); this.fn.push(new Array(n).fill(false)); }
  }
  Grid.prototype.set = function (x, y, dark) { this.m[y][x] = dark; this.fn[y][x] = true; };

  Grid.prototype.drawFunctions = function () {
    var n = this.size, v = this.v, self = this;
    for (var i = 0; i < n; i++) { this.set(6, i, i % 2 === 0); this.set(i, 6, i % 2 === 0); }
    var finder = function (cx, cy) {
      for (var dy = -4; dy <= 4; dy++) {
        for (var dx = -4; dx <= 4; dx++) {
          var d = Math.max(Math.abs(dx), Math.abs(dy)), x = cx + dx, y = cy + dy;
          if (x >= 0 && x < n && y >= 0 && y < n) { self.set(x, y, d !== 2 && d !== 4); }
        }
      }
    };
    finder(3, 3); finder(n - 4, 3); finder(3, n - 4);
    var pos = ALIGN[v], last = pos.length - 1;
    for (var a = 0; a < pos.length; a++) {
      for (var b = 0; b < pos.length; b++) {
        if ((a === 0 && b === 0) || (a === 0 && b === last) || (a === last && b === 0)) { continue; }
        for (var dy = -2; dy <= 2; dy++) {
          for (var dx = -2; dx <= 2; dx++) { this.set(pos[a] + dx, pos[b] + dy, Math.max(Math.abs(dx), Math.abs(dy)) !== 1); }
        }
      }
    }
    this.drawFormat(0); // reserve the format areas
    if (v >= 7) {
      var rem = v;
      for (var k = 0; k < 12; k++) { rem = (rem << 1) ^ ((rem >>> 11) * 0x1F25); }
      var bits = (v << 12) | rem;
      for (var j = 0; j < 18; j++) {
        var bt = bit(bits, j), p = n - 11 + (j % 3), q = Math.floor(j / 3);
        this.set(p, q, bt); this.set(q, p, bt);
      }
    }
  };

  // drawFormat writes the 15 format bits for level M (bits 00) and the given mask, twice, and the dark module.
  Grid.prototype.drawFormat = function (mask) {
    var n = this.size;
    var data = (0 << 3) | mask, rem = data;
    for (var i = 0; i < 10; i++) { rem = (rem << 1) ^ ((rem >>> 9) * 0x537); }
    var bits = ((data << 10) | rem) ^ 0x5412;
    for (var a = 0; a <= 5; a++) { this.set(8, a, bit(bits, a)); }
    this.set(8, 7, bit(bits, 6)); this.set(8, 8, bit(bits, 7)); this.set(7, 8, bit(bits, 8));
    for (var b = 9; b < 15; b++) { this.set(14 - b, 8, bit(bits, b)); }
    for (var c = 0; c < 8; c++) { this.set(n - 1 - c, 8, bit(bits, c)); }
    for (var d = 8; d < 15; d++) { this.set(8, n - 15 + d, bit(bits, d)); }
    this.set(8, n - 8, true);
  };

  Grid.prototype.drawCodewords = function (data) {
    var n = this.size, i = 0;
    for (var right = n - 1; right >= 1; right -= 2) {
      if (right === 6) { right = 5; }
      for (var vert = 0; vert < n; vert++) {
        for (var j = 0; j < 2; j++) {
          var x = right - j, upward = ((right + 1) & 2) === 0, y = upward ? n - 1 - vert : vert;
          if (!this.fn[y][x] && i < data.length * 8) { this.m[y][x] = bit(data[i >>> 3], 7 - (i & 7)); i++; }
        }
      }
    }
  };

  var MASKS = [
    function (x, y) { return (x + y) % 2 === 0; },
    function (x, y) { return y % 2 === 0; },
    function (x, y) { return x % 3 === 0; },
    function (x, y) { return (x + y) % 3 === 0; },
    function (x, y) { return (Math.floor(x / 3) + Math.floor(y / 2)) % 2 === 0; },
    function (x, y) { return ((x * y) % 2) + ((x * y) % 3) === 0; },
    function (x, y) { return (((x * y) % 2) + ((x * y) % 3)) % 2 === 0; },
    function (x, y) { return (((x + y) % 2) + ((x * y) % 3)) % 2 === 0; }
  ];

  Grid.prototype.applyMask = function (k) {
    for (var y = 0; y < this.size; y++) { for (var x = 0; x < this.size; x++) { if (!this.fn[y][x] && MASKS[k](x, y)) { this.m[y][x] = !this.m[y][x]; } } }
  };

  Grid.prototype.penalty = function () {
    var n = this.size, m = this.m, p = 0, x, y, run, i;
    var lines = [];
    for (y = 0; y < n; y++) { lines.push(m[y].slice()); }
    for (x = 0; x < n; x++) { var col = []; for (y = 0; y < n; y++) { col.push(m[y][x]); } lines.push(col); }
    lines.forEach(function (line) {
      run = 1;
      for (i = 1; i <= n; i++) {
        if (i < n && line[i] === line[i - 1]) { run++; } else { if (run >= 5) { p += 3 + (run - 5); } run = 1; }
      }
      // 1:1:3:1:1 with four light modules on either side
      for (i = 0; i + 11 <= n; i++) {
        var s = "";
        for (var q = 0; q < 11; q++) { s += line[i + q] ? "1" : "0"; }
        if (s === "10111010000" || s === "00001011101") { p += 40; }
      }
    });
    for (y = 0; y < n - 1; y++) { for (x = 0; x < n - 1; x++) { if (m[y][x] === m[y][x + 1] && m[y][x] === m[y + 1][x] && m[y][x] === m[y + 1][x + 1]) { p += 3; } } }
    var dark = 0;
    for (y = 0; y < n; y++) { for (x = 0; x < n; x++) { if (m[y][x]) { dark++; } } }
    var total = n * n;
    p += (Math.ceil(Math.abs(dark * 20 - total * 10) / total) - 1) * 10;
    return p;
  };

  // encode returns {version, size, modules} (modules[y][x] is true for a dark module) or throws when
  // the text is longer than 213 bytes.
  function encode(text) {
    var bytes = utf8(String(text));
    var v = 1;
    for (; v <= 10; v++) {
      var need = 4 + (v < 10 ? 8 : 16) + bytes.length * 8;
      if (need <= dataCapacity(v) * 8) { break; }
    }
    if (v > 10) { throw new Error("text too long for the QR code"); }
    var all = interleave(dataCodewords(bytes, v), v);
    var base = new Grid(v);
    base.drawFunctions();
    base.drawCodewords(all);
    var best = null, bestScore = Infinity;
    for (var k = 0; k < 8; k++) {
      var g = new Grid(v);
      g.m = base.m.map(function (r) { return r.slice(); });
      g.fn = base.fn;
      g.applyMask(k);
      g.drawFormat(k);
      var score = g.penalty();
      if (score < bestScore) { bestScore = score; best = g; best.mask = k; }
    }
    return { version: v, size: best.size, mask: best.mask, modules: best.m };
  }

  // toSVG draws the code as one path on a white square with a 4 module quiet zone.
  function toSVG(text, opts) {
    var q = encode(text), border = 4, d = [];
    for (var y = 0; y < q.size; y++) { for (var x = 0; x < q.size; x++) { if (q.modules[y][x]) { d.push("M" + (x + border) + "," + (y + border) + "h1v1h-1z"); } } }
    var dim = q.size + border * 2;
    var label = (opts && opts.label) || "QR code of the speaker link";
    return '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ' + dim + " " + dim + '" shape-rendering="crispEdges" role="img" aria-label="' + label + '"><rect width="100%" height="100%" fill="#fff"/><path d="' + d.join("") + '" fill="#1c1f26"/></svg>';
  }

  root.LCQR = { encode: encode, toSVG: toSVG };
  if (typeof module !== "undefined" && module.exports) { module.exports = root.LCQR; }
})(typeof window !== "undefined" ? window : globalThis);
