import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { chromium } from 'playwright';
import assert from 'node:assert/strict';
import { createServer } from 'node:net';
import { fileURLToPath } from 'node:url';
import { spawn } from 'node:child_process';
import { rm, mkdtemp, writeFile } from 'node:fs/promises';

async function freePort() {
  const server = createServer();
  await new Promise((resolve, reject) => {
    server.once('error', reject);
    server.listen(0, '127.0.0.1', resolve);
  });
  const { port } = server.address();
  await new Promise(resolve => server.close(resolve));
  return port;
}

async function waitForProxy(origin, next) {
  for (let attempt = 0; attempt < 80; attempt++) {
    if (next.exitCode !== null)
      throw new Error('Next.js exited before startup');
    const response = await fetch(`${origin}/_matrix/client/versions`, {
      signal: AbortSignal.timeout(3000),
    }).catch(() => null);
    if (response?.ok) return;
    await new Promise(resolve => setTimeout(resolve, 500));
  }
  throw new Error('Next.js did not proxy the Matrix versions endpoint');
}

async function openRoom(browser, origin, email, roomPath) {
  const context = await browser.newContext({
    viewport: { width: 1440, height: 920 },
  });
  const response = await context.request.post(`${origin}/api/v1/auth/login`, {
    data: { email, password: 'Password1' },
  });
  assert.equal(response.status(), 200, 'Gin login succeeds');
  await context.addCookies([{ value: '1', url: origin, name: 'ht_session' }]);
  const page = await context.newPage();
  page.on('pageerror', error =>
    process.stderr.write(`Browser error: ${error.message}\n`)
  );
  await page.goto(`${origin}${roomPath}`, {
    timeout: 60_000,
    waitUntil: 'domcontentloaded',
  });
  await page
    .getByRole('textbox', { name: 'Nhắn tin cho nhóm' })
    .waitFor({ timeout: 60_000 });
  return page;
}

async function main() {
  const env = process.env;
  const cdp = env.TEST_CHROMIUM_CDP;
  const port = Number(env.TEST_NEXT_PORT) || (await freePort());
  const origin = `http://localhost:${port}`;
  const roomPath = `/trips/${env.MATRIX_E2E_TRIP_ID}/itinerary?chat=1`;
  const fixtures = await mkdtemp(join(tmpdir(), 'harmotrek-browser-e2e-'));
  const fonts = join(fixtures, 'fonts.cjs');
  await writeFile(
    fonts,
    "module.exports = new Proxy({}, { get: () => '@font-face { font-family: Inter; src: local(Arial); }' });"
  );
  const next = spawn(
    process.execPath,
    [
      fileURLToPath(import.meta.resolve('next/dist/bin/next')),
      'dev',
      '--webpack',
      '--hostname',
      cdp ? '0.0.0.0' : '127.0.0.1',
      '--port',
      String(port),
    ],
    {
      stdio: 'inherit',
      env: {
        ...env,
        WATCHPACK_POLLING: 'true',
        NEXT_TELEMETRY_DISABLED: '1',
        NEXT_PUBLIC_API_URL: '/api/v1',
        NEXT_PUBLIC_API_MOCKING: 'off',
        NEXT_PUBLIC_MATRIX_HOMESERVER_URL: '',
        NEXT_FONT_GOOGLE_MOCKED_RESPONSES: fonts,
      },
    }
  );

  let browser;
  try {
    await waitForProxy(origin, next);
    browser = cdp
      ? await chromium.connectOverCDP(cdp)
      : await chromium.launch({
          headless: true,
          executablePath: env.TEST_CHROMIUM_EXECUTABLE || undefined,
        });
    const alice = await openRoom(
      browser,
      origin,
      env.MATRIX_E2E_ALICE,
      roomPath
    );
    const bob = await openRoom(browser, origin, env.MATRIX_E2E_BOB, roomPath);
    const composer = alice.getByRole('textbox', { name: 'Nhắn tin cho nhóm' });
    const groupText = 'Tin nhắn gửi từ trình duyệt qua Matrix';
    const received = bob.getByText(groupText, { exact: true });
    await composer.fill(groupText);
    await composer.press('Enter');
    await received.waitFor({ timeout: 15_000 });
    await bob.reload({ waitUntil: 'domcontentloaded' });
    await received.waitFor({ timeout: 30_000 });
    process.stdout.write(
      'Browser received the Matrix message live and after reload\n'
    );

    const privateQuestion = 'Câu hỏi AI từ tab riêng trong trình duyệt';
    await alice.getByRole('button', { name: 'Hỏi HarmoTrek AI' }).click();
    await alice.getByRole('tab', { name: 'HarmoTrek AI' }).waitFor();
    await alice
      .getByRole('textbox', { name: 'Hỏi HarmoTrek AI' })
      .fill(privateQuestion);
    await alice.getByRole('button', { name: 'Gửi cho HarmoTrek AI' }).click();
    const answer = alice.getByText(env.MATRIX_E2E_AI_ANSWER, { exact: true });
    await answer.waitFor({ timeout: 15_000 });
    await alice.getByRole('tab', { name: 'Nhóm' }).click();
    await composer.waitFor();
    assert.equal(
      await alice.getByText(privateQuestion, { exact: true }).isVisible(),
      false
    );
    assert.equal(await answer.isVisible(), false);
    await bob.getByRole('button', { name: 'Hỏi HarmoTrek AI' }).click();
    await bob.getByText(/nhờ HarmoTrek AI gợi ý lịch trình/).waitFor();
    assert.equal(
      await bob.getByText(env.MATRIX_E2E_AI_ANSWER, { exact: true }).count(),
      0
    );
    process.stdout.write(
      'Browser kept the AI answer out of group chat and the other member’s private tab\n'
    );
  } finally {
    await browser?.close();
    next.kill();
    await rm(fixtures, { force: true, recursive: true });
  }
}

main().catch(error => {
  process.stderr.write(`${error.stack}\n`);
  process.exitCode = 1;
});
