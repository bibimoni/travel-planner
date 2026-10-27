// Render a .drawio file to PNG with the draw.io viewer.
// Usage: node render_drawio.js in.drawio out.png [scale]
const fs = require('fs');
const { chromium } = require('playwright');
(async () => {
  const [inp, out, scale = '2'] = process.argv.slice(2);
  const xml = fs.readFileSync(inp, 'utf8');
  const cfg = JSON.stringify({ xml, toolbar: null, nav: false, resize: false, border: 20 });
  const html = `<!doctype html><html><body style="margin:0;background:#fff">
    <div class="mxgraph" id="g" data-mxgraph='${cfg.replace(/&/g, '&amp;').replace(/'/g, '&#39;')}'></div>
    <script src="https://viewer.diagrams.net/js/viewer-static.min.js"></script></body></html>`;
  const b = await chromium.launch();
  const p = await b.newPage({ deviceScaleFactor: Number(scale), viewport: { width: 2300, height: 1250 } });
  await p.setContent(html, { waitUntil: 'networkidle' });
  await p.waitForSelector('#g svg', { timeout: 30000 });
  const el = await p.$('#g svg');
  await el.screenshot({ path: out });
  await b.close();
})();
