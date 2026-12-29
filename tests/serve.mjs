import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import http from 'node:http';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const port = Number(process.argv[2] ?? process.env.PORT ?? 3000);
const testsDir = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(testsDir, '..');

const tmpRoot = fs.mkdtempSync(path.join(os.tmpdir(), 'doco-e2e-'));
const docsDir = path.join(tmpRoot, 'docs');
const publicDir = path.join(tmpRoot, 'public');

const siteMeta = `---
name: E2E
index: -1
copy: "© $YEAR E2E"
announcement:
  text: Big news
  link: /other.html
quick_links:
  - text: Repo
    link: /other.html
    icon: code
---
`;

const filler = 'A paragraph to make the page scroll.\n\n'.repeat(30);
const sitePage =
  '---\ntitle: Home\nindex: 1\n---\n\nIntro text.\n\n## First part\n\n' +
  '```sh\n$ echo hello\n```\n\n![picture](assets/pic.svg)\n\n' +
  `${filler}## Second part\n\nThe end.\n\n${filler}`;

const files = {
  '_meta.md': siteMeta,
  'index.md': sitePage,
  'other.md': '---\nindex: 2\n---\n\nNothing about zebras here, only giraffes.\n',
  'guides/_meta.md': '---\ncollapsed: true\n---\n',
  'guides/hidden.md': 'Deep page about giraffes.\n',
  'assets/pic.svg':
    '<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40"><rect width="40" height="40"/></svg>',
};

for (const [rel, content] of Object.entries(files)) {
  const full = path.join(docsDir, rel);
  fs.mkdirSync(path.dirname(full), { recursive: true });
  fs.writeFileSync(full, content);
}

execFileSync('go', ['run', './cmd/doco', '--folder', docsDir, '--output', publicDir, 'build'], {
  cwd: repoRoot,
  stdio: 'inherit',
});

const mimeTypes = {
  '.html': 'text/html; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.md': 'text/markdown; charset=utf-8',
  '.txt': 'text/plain; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.woff2': 'font/woff2',
};

const server = http.createServer((req, res) => {
  const reqPath = decodeURIComponent((req.url ?? '/').split('?')[0]);
  const clean = path.posix.normalize(reqPath === '/' ? '/index.html' : reqPath);
  const full = path.join(publicDir, clean);

  if (!full.startsWith(publicDir + path.sep) || !fs.existsSync(full) || fs.statSync(full).isDirectory()) {
    const notFound = path.join(publicDir, '404.html');
    if (fs.existsSync(notFound)) {
      res.writeHead(404, { 'Content-Type': 'text/html; charset=utf-8' });
      res.end(fs.readFileSync(notFound));
      return;
    }
    res.writeHead(404);
    res.end('Not found');
    return;
  }

  const ext = path.extname(full);
  res.writeHead(200, { 'Content-Type': mimeTypes[ext] ?? 'application/octet-stream' });
  fs.createReadStream(full).pipe(res);
});

const cleanup = () => {
  server.close(() => {
    fs.rmSync(tmpRoot, { recursive: true, force: true });
    process.exit(0);
  });
};

process.on('SIGINT', cleanup);
process.on('SIGTERM', cleanup);

server.listen(port, '127.0.0.1', () => {
  console.log(`Serving E2E fixture site on http://127.0.0.1:${port}`);
});
