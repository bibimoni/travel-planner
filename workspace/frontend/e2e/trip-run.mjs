/**
 * The journey so far as real people, each in their own browser, against the stack of
 * `tools/e2e-stack.sh up`. Run it with `pnpm e2e`.
 *
 * `screen` steps use the web app. `http` steps have no screen served by Gin yet, so the signed-in
 * person sends the request through Nginx instead: replace each one when its screen arrives.
 */
import { join } from 'node:path';
import { chromium } from 'playwright';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { execFileSync } from 'node:child_process';
import { rmSync, mkdirSync, readFileSync } from 'node:fs';

const workspace = fileURLToPath(new URL('../..', import.meta.url));
const shots = join(workspace, '.e2e/screenshots');
const settings = Object.fromEntries(
  readFileSync(join(workspace, '.e2e/env'), 'utf8')
    .split('\n')
    .filter(line => line.startsWith('E2E_'))
    .map(line => line.split('='))
);
const origin = `http://localhost:${settings.E2E_HTTP_PORT}`;
const mail = `http://localhost:${settings.E2E_MAIL_PORT}`;
const run = Date.now().toString(36);
const password = 'Password1';
const trackingSettings = '/me/tracking-settings';
/** The solver waits up to plans.suggest_timeout (60 s) and the client call gives up at 75 s. */
const SOLVER_WAIT_MS = 80_000;
/** Matrix sync of the hội thoại after it opens. */
const CHAT_SYNC_WAIT_MS = 40_000;
const DAY_MS = 24 * 60 * 60 * 1000;
/** Nginx caps /api/v1/auth/ at 10 a minute, burst 20, per address (config/nginx/conf.d/harmotrek.conf). */
const OPEN_PACE_MS = 6_500;
/** How long Synapse takes to answer after a start or a restart. */
const SYNAPSE_WAIT_MS = 90_000;
/** The app's default query staleTime (shared/lib/queryClient.ts): older lists are read again anyway. */
const LIVE_STALE_WINDOW_MS = 60_000;

const compose = (...args) =>
  execFileSync(join(workspace, 'tools/e2e-stack.sh'), args, {
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'pipe'],
  });

let stepNumber = 0;
const openClock = { last: 0 };
/** Wait for a slot before a document load: Nginx caps auth refreshes per address. */
const paceOpen = async () => {
  const wait = Math.max(0, openClock.last + OPEN_PACE_MS - Date.now());
  await new Promise(done => setTimeout(done, wait));
  openClock.last = Date.now();
};
async function step(kind, title, action) {
  const started = Date.now();
  const label = `${String(++stepNumber).padStart(2, '0')} [${kind}] ${title}`;
  try {
    const result = await action();
    console.log(`ok   ${label} (${Date.now() - started} ms)`);
    return result;
  } catch (error) {
    console.log(`FAIL ${label} (${Date.now() - started} ms)`);
    throw error;
  }
}
const screen = (title, action) => step('screen', title, action);
const http = (title, action) => step('http', title, action);
const operator = (title, action) => step('operator', title, action);

async function until(what, check, timeout = 30_000) {
  const deadline = Date.now() + timeout;
  let last;
  while (Date.now() < deadline) {
    try {
      const result = await check();
      if (result) return result;
    } catch (error) {
      last = error;
    }
    await new Promise(resolve => setTimeout(resolve, 500));
  }
  throw new Error(`Timed out waiting for ${what}`, { cause: last });
}

class Person {
  constructor(name, context, page) {
    this.name = name;
    this.page = page;
    this.context = context;
    // No `-` or `+`: the profile form refuses to save the username it derives from such an e-mail.
    this.email = `${name.split(' ').at(-1).toLowerCase()}_${run}@example.com`;
    // The access token lives only in the page's memory, so take it from the page's own requests.
    page.on('request', request => {
      const header = request.headers().authorization;
      if (header && request.url().startsWith(`${origin}/api/v1/`))
        this.authorization = header;
    });
    page.on('pageerror', error =>
      console.log(`     ${name}'s browser: ${error.message}`)
    );
  }

  static async arrive(browser, name) {
    const context = await browser.newContext({
      locale: 'vi-VN',
      timezoneId: 'Asia/Ho_Chi_Minh',
      viewport: { width: 1440, height: 920 },
    });
    return new Person(name, context, await context.newPage());
  }

  button(name) {
    return this.page.getByRole('button', { name, exact: true });
  }

  async open(path) {
    await paceOpen();
    return this.page.goto(origin + path);
  }

  async reload() {
    await paceOpen();
    return this.page.reload();
  }

  shot(name) {
    return this.page.screenshot({ path: join(shots, `${name}.png`) });
  }

  /** One request to Gin as this person; answers the raw body. */
  async fetch(method, path, body, expected = 200) {
    const response = await this.context.request.fetch(
      `${origin}/api/v1${path}`,
      {
        method,
        data: body,
        timeout: 90_000,
        headers: { authorization: this.authorization },
      }
    );
    const text = await response.text();
    assert.equal(response.status(), expected, `${method} ${path}: ${text}`);
    return text;
  }

  /** The same, for the `data` of the wrapper. */
  async call(...request) {
    const text = await this.fetch(...request);
    return text ? JSON.parse(text).data : undefined;
  }

  /** Sign in to Synapse the way the web app does (ADR 0002). */
  async openChat() {
    const { token } = await this.call('POST', '/matrix/login-token');
    const session = await this.matrix('POST', '/login', {
      token,
      type: 'org.matrix.login.jwt',
    });
    this.matrixToken = session.access_token;
    this.matrixId = session.user_id;
  }

  async matrix(method, path, body, expected = 200) {
    const response = await this.context.request.fetch(
      `${origin}/_matrix/client/v3${path}`,
      {
        method,
        data: body,
        headers: this.matrixToken
          ? { authorization: `Bearer ${this.matrixToken}` }
          : {},
      }
    );
    const text = await response.text();
    assert.equal(response.status(), expected, `${method} ${path}: ${text}`);
    return JSON.parse(text);
  }

  say(room, text, expected) {
    return this.matrix(
      'PUT',
      `/rooms/${encodeURIComponent(room)}/send/m.room.message/${crypto.randomUUID()}`,
      { body: text, msgtype: 'm.text' },
      expected
    );
  }

  async hears(room, text) {
    const { chunk } = await this.matrix(
      'GET',
      `/rooms/${encodeURIComponent(room)}/messages?dir=b&limit=50`
    );
    return chunk.some(event => event.content.body?.includes(text));
  }

  /** What Synapse shows this person: the room's name and its people by display name. */
  async room(room) {
    const path = `/rooms/${encodeURIComponent(room)}`;
    const { joined } = await this.matrix('GET', `${path}/joined_members`);
    const { name } = await this.matrix('GET', `${path}/state/m.room.name`);
    return {
      name,
      people: Object.entries(joined)
        .filter(([id]) => !id.startsWith('@harmotrek-server:'))
        .map(([, member]) => member.display_name)
        .sort(),
    };
  }
}

async function registrationCode(email) {
  return until(`the code sent to ${email}`, async () => {
    const query = encodeURIComponent(`to:${email}`);
    const found = await fetch(`${mail}/api/v1/search?query=${query}`);
    const [message] = (await found.json()).messages;
    if (!message) return null;
    const full = await fetch(`${mail}/api/v1/message/${message.ID}`);
    return (await full.json()).Text.match(/\b\d{6}\b/)?.[0];
  });
}

async function register(person) {
  const { page } = person;
  await person.open('/register');
  await page.getByLabel('Email').fill(person.email);
  await page.getByRole('checkbox').check();
  await person.button('Gửi mã xác minh').click();
  await page.waitForURL('**/register/sent**');
  await page
    .locator('input[autocomplete=one-time-code]')
    .pressSequentially(await registrationCode(person.email));
  await person.button('Xác nhận mã').click();
  await page.waitForURL('**/register/password**');
  await page.locator('input[name=password]').fill(password);
  await page.locator('input[name=confirmPassword]').fill(password);
  await person.button('Tạo tài khoản').click();
  await page.waitForURL('**/onboarding/**');
}

async function rename(person, name) {
  await person.open('/profile/info');
  await person.page.getByLabel('Họ và tên').fill(name);
  await person.button('Lưu thay đổi').click();
  await person.page.getByText('Đã lưu thông tin cá nhân.').waitFor();
  person.name = name;
}

async function createTrip(
  person,
  name,
  start = '2030-05-10',
  end = '2030-05-11'
) {
  const { page } = person;
  await person.open('/trips/new');
  await page.getByLabel('Tên chuyến đi').fill(name);
  await page.getByLabel('Ngày đi').fill(start);
  await page.getByLabel('Ngày về').fill(end);
  await person.button('Tạo chuyến đi').click();
  await page.waitForURL(/\/trips\/[0-9a-f-]{36}/);
  return page.url().match(/\/trips\/([0-9a-f-]{36})/)[1];
}

async function invite(leader, guest, tripId) {
  const { candidates } = await leader.call(
    'QUERY',
    `/trips/${tripId}/invite-candidates`,
    { q: guest.email, source: 'search' }
  );
  assert.equal(candidates.length, 1, 'the search finds exactly the guest');
  await leader.call(
    'POST',
    `/trips/${tripId}/invitations`,
    { user_ids: [candidates[0].user_id] },
    201
  );
}

async function accept(guest, tripId) {
  const invitations = await guest.call('GET', '/me/invitations');
  const invitation = invitations.find(({ trip_id }) => trip_id === tripId);
  assert.ok(invitation, 'the guest sees the invitation');
  await guest.call('POST', `/invitations/${invitation.id}/accept`);
}

/** Everyone confirms their khai báo: gợi ý phương án is not offered before that. */
async function declareAll(tripId, ...people) {
  for (const person of people)
    await person.call('PUT', `/trips/${tripId}/requirements/me`, {
      status: 'confirmed',
    });
}

const memberNames = async (person, tripId) =>
  (await person.call('GET', `/trips/${tripId}`)).members
    .map(member => member.display_name)
    .sort();

const answers = path => async () => (await fetch(origin + path)).ok;

/** The lịch trình and its calendar file say nothing about the chuyến đi to this person. */
async function seesNoItinerary(person, tripId) {
  for (const route of ['live', 'itinerary.ics']) {
    const path = `/trips/${tripId}/${route}`;
    const answer = JSON.parse(await person.fetch('GET', path, undefined, 404));
    assert.equal(answer.code, 'TRIP_NOT_FOUND');
    assert.equal(answer.data, undefined);
  }
}

const dialog = p => p.page.getByRole('dialog');
const alert = p => p.page.getByRole('alertdialog');
const main = p => p.page.getByRole('main');
const btn = (where, name) => where.getByRole('button', { name, exact: true });
const snap = (person, label) =>
  person.shot(`${String(stepNumber).padStart(2, '0')}-${label}`);

/** Open the suggest form (UC-07-0001) with days, start, budget and places; answers the dialog. */
async function suggestForm(
  p,
  tripId,
  { days, start, visit, avoid, budget, count = 1 }
) {
  await p.open(`/trips/${tripId}/itinerary/suggest`);
  const d = dialog(p);
  await d.getByLabel('Số ngày').waitFor();
  if (start) await d.getByLabel('Ngày bắt đầu').fill(start);
  if (days) await d.getByLabel('Số ngày').fill(String(days));
  await d.getByLabel(/^Ngân sách/).fill(String(budget));
  if (visit || avoid) {
    // The two places declared as ưu tiên: one is skipped, the other required.
    const levels = d.getByLabel(/^Mức ưu tiên của/);
    await levels.nth(1).waitFor();
    if (avoid) await levels.nth(0).selectOption('avoid');
    if (visit) await levels.nth(1).selectOption('visit');
  }
  if (count > 1) await btn(d, String(count)).click();
  return d;
}

/** Fill and submit the suggest form; answers what the browser sent and the results region. */
async function askSolver(p, tripId, options) {
  const d = await suggestForm(p, tripId, options);
  await snap(p, 'suggest-form');
  const asked = p.page.waitForRequest(r => r.url().endsWith('/plans/suggest'));
  await btn(d, 'Gợi ý phương án').click();
  const payload = (await asked).postDataJSON();
  const region = p.page.getByRole('region', { name: 'Gợi ý cho riêng bạn' });
  await region.waitFor({ timeout: SOLVER_WAIT_MS });
  await snap(p, 'suggest-results');
  return { region, payload };
}

/** "Báo trễ, đổi kế hoạch" (UC-08-0003): report, pick an alternative and send it. */
async function sendProposal(p, { note = '', shots = [] } = {}) {
  await p.page
    .getByRole('button', { name: /Báo trễ|đổi kế hoạch/ })
    .first()
    .click();
  const d = dialog(p);
  const select = d.locator('select').first();
  await select.waitFor();
  await select.selectOption(
    await select.locator('option').last().getAttribute('value')
  );
  if (note) await d.locator('textarea').fill(note);
  if (shots[0]) await snap(p, shots[0]);
  await d.getByRole('button', { name: /Tìm phương án/ }).click();
  const options = d.getByRole('radio');
  await options.first().waitFor();
  await options.first().click();
  if (shots[1]) await snap(p, shots[1]);
  await btn(d, 'Gửi đề xuất cho nhóm').click();
  await d.getByText('Đã gửi đề xuất cho nhóm').waitFor();
  if (shots[2]) await snap(p, shots[2]);
  await btn(d, 'Xong').click();
}

/** An makes a member Phó nhóm from tab Thông tin. */
async function makeDeputy(an, tripId, name) {
  await an.open(`/trips/${tripId}/members`);
  const row = main(an).getByRole('listitem').filter({ hasText: name });
  await row.getByRole('button', { name: 'Vai trò' }).click();
  const d = dialog(an);
  await d.getByRole('radio', { name: /^Phó nhóm/ }).click();
  await snap(an, 'role-dialog');
  await btn(d, 'Xác nhận đổi vai trò').click();
  await an.page.getByText('Đã đổi vai trò.').waitFor();
  await row.getByText('Phó nhóm').waitFor();
}

async function journey(an, binh) {
  await screen('An registers with the code from the e-mail', async () => {
    await register(an);
    await snap(an, 'an-registered');
  });
  await screen('Bình registers in another browser', async () => {
    await register(binh);
    await snap(binh, 'binh-registered');
  });
  await screen('both set their display names', async () => {
    await rename(an, 'Nguyễn An');
    await rename(binh, 'Trần Bình');
    await snap(binh, 'binh-profile');
  });

  const tripName = `Hà Nội mùa thu ${run}`;
  const tripId = await screen('An creates a chuyến đi', async () => {
    const id = await createTrip(an, tripName);
    await an.page.getByText(tripName).first().waitFor();
    await snap(an, 'an-trip');
    return id;
  });
  const trip = `/trips/${tripId}`;
  await http('An finds Bình by e-mail and invites them', () =>
    invite(an, binh, tripId)
  );
  await screen('Bình is told about the invitation', async () => {
    await binh.open('/home');
    await binh.page.getByRole('button', { name: /^Thông báo/ }).click();
    await binh.page.getByText(tripName).first().waitFor();
    await snap(binh, 'binh-invited');
  });
  await http('Bình accepts and both are in the nhóm', async () => {
    await accept(binh, tripId);
    assert.deepEqual(await memberNames(an, tripId), ['Nguyễn An', 'Trần Bình']);
  });
  await screen('An makes Bình Phó nhóm', () =>
    makeDeputy(an, tripId, 'Trần Bình')
  );

  const room = await http('both open the hội thoại on Synapse', async () => {
    await an.openChat();
    await binh.openChat();
    const { room_id } = await an.call('POST', `${trip}/matrix/join`);
    const joined = await binh.call('POST', `${trip}/matrix/join`);
    assert.deepEqual(joined, { room_id, read_only: false });
    assert.deepEqual(await an.room(room_id), {
      name: tripName,
      people: ['Nguyễn An', 'Trần Bình'],
    });
    await binh.say(room_id, 'Chào An!');
    assert.ok(await an.hears(room_id, 'Chào An!'), 'An reads the message');
    return room_id;
  });

  await screen('the suggest button waits for every khai báo', async () => {
    const suggest = () =>
      main(binh).getByRole('button', { name: 'Gợi ý phương án' }).first();
    await declareAll(tripId, binh);
    await binh.open(`${trip}/itinerary`);
    await suggest().waitFor();
    assert.ok(await suggest().isDisabled(), 'An has not declared yet');
    await snap(binh, 'suggest-blocked');
    const places = await an.call('GET', '/map/places');
    await an.call('PUT', `${trip}/requirements/me`, {
      status: 'confirmed',
      shared_fields: ['preferred_place_ids'],
      preferred_place_ids: places
        .filter(place => !place.base)
        .slice(0, 2)
        .map(place => place.id),
    });
    await binh.open(`${trip}/itinerary`);
    await suggest().waitFor();
    assert.ok(await suggest().isEnabled(), 'everyone has declared');
  });

  const firstName = 'Bờ hồ';
  await screen(
    'Bình asks for two phương án through the suggest form',
    async () => {
      const { payload } = await askSolver(binh, tripId, {
        days: 2,
        count: 2,
        visit: true,
        avoid: true,
        budget: 2_000_000,
      });
      assert.deepEqual(
        [
          payload.days,
          payload.budget_vnd,
          payload.plan_count,
          payload.start_date,
        ],
        [2, 2_000_000, 2, '2030-05-10']
      );
      assert.equal(
        payload.avoid?.length,
        1,
        'a place to avoid reaches the solver'
      );
      assert.equal(
        payload.must_visit?.length,
        1,
        'a place to visit reaches the solver'
      );
      assert.match(binh.page.url(), /results/);
    }
  );
  await screen(
    'Bình reloads and the solver suggestions are still there',
    async () => {
      const region = binh.page.getByRole('region', {
        name: 'Gợi ý cho riêng bạn',
      });
      const before = await region.getByRole('listitem').allTextContents();
      assert.equal(
        before.length,
        2,
        'the solver offered two plans before the reload'
      );
      await binh.reload();
      const again = binh.page.getByRole('region', {
        name: 'Gợi ý cho riêng bạn',
      });
      await again.waitFor();
      await until(
        'the same two suggestions after the reload',
        async () =>
          (await again.getByRole('listitem').count()) === before.length
      );
      assert.deepEqual(
        await again.getByRole('listitem').allTextContents(),
        before,
        'the remembered ids bring the same plans back'
      );
      await snap(binh, 'suggestions-reloaded');
    }
  );
  await screen('Bình keeps the phương án', async () => {
    const region = binh.page.getByRole('region', {
      name: 'Gợi ý cho riêng bạn',
    });
    const offered = await region
      .getByRole('button', { name: 'Giữ phương án' })
      .count();
    assert.ok(offered >= 2, 'the solver offers the two phương án asked for');
    const names = [firstName, 'Phố nghề'];
    for (let i = 0; i < offered; i++) {
      const name = names[i] ?? `Phương án ${i + 1}`;
      await region
        .getByRole('button', { name: 'Giữ phương án' })
        .first()
        .click();
      const d = dialog(binh);
      await d.getByLabel('Tên phương án').fill(name);
      await btn(d, 'Giữ cho cả nhóm').click();
      await main(binh)
        .getByRole('listitem')
        .filter({ hasText: name })
        .first()
        .waitFor();
      await d.waitFor({ state: 'detached' });
    }
    assert.equal(
      await btn(main(binh), 'Chốt phương án').count(),
      0,
      'chốt is not offered to a Phó nhóm'
    );
    await main(binh)
      .getByRole('heading', { name: `Phương án đã giữ · ${offered}` })
      .waitFor();
    await snap(binh, 'kept-list');
  });
  await screen('Bình opens So sánh for the two kept phương án', async () => {
    await binh.page.getByRole('link', { name: 'So sánh' }).click();
    await binh.page.waitForURL(/\/compare$/);
    const heading = binh.page.getByRole('heading', { level: 1 });
    await heading.filter({ hasText: 'Bờ hồ' }).waitFor();
    assert.match(
      (await heading.textContent()) ?? '',
      /^Bờ hồ hay Phố nghề\?$/,
      'both plans are named by their titles, not "Phương án null"'
    );
    const table = binh.page.getByRole('table');
    for (const label of ['Số ngày', 'Số điểm', 'Chi phí mỗi người'])
      await table.getByRole('rowheader', { name: label }).waitFor();
    assert.equal(
      await table.getByRole('rowheader', { name: 'Hợp ý nhóm' }).count(),
      0,
      'Gin computes no fit'
    );
    assert.equal(
      await binh.page.getByText(/null|undefined|NaN/).count(),
      0,
      'no empty value on the compare screen'
    );
    await snap(binh, 'compare');
  });
  await screen('the map draws every chặng along the streets', async () => {
    const answer = binh.page.waitForResponse(r => r.url().endsWith('/paths'));
    await binh.open(`${trip}/map`);
    const { data } = await (await answer).json();
    const legs = data.days.flatMap(day => day.legs);
    assert.ok(legs.length, 'the phương án has chặng');
    assert.ok(
      legs.every(leg => !leg.straight),
      'the shipped roads have a path for every chặng'
    );
    const drawn = binh.page.locator('.leaflet-overlay-pane path');
    await until(
      'one line per chặng of the first day',
      async () => (await drawn.count()) === data.days[0].legs.length
    );
    assert.equal(await binh.page.getByText('Đoạn nét đứt').count(), 0);
    await snap(binh, 'map-roads');
  });

  // The reload above was the fifth Synapse login of this segment (default burst 5).
  await operator(
    'Synapse restarts to clear the login limit before chốt',
    async () => {
      compose('restart', 'synapse');
      await until(
        'Synapse',
        answers('/_matrix/client/versions'),
        SYNAPSE_WAIT_MS
      );
    }
  );
  const { plans: kept } = await an.call('GET', `${trip}/plans?kept=true`);
  const chosen = kept.find(plan => plan.title === firstName);
  assert.ok(chosen, 'the first phương án was kept');
  await screen(
    'An chốts a phương án; both see it and the room is told',
    async () => {
      await an.open(`${trip}/itinerary`);
      const card = main(an)
        .getByRole('listitem')
        .filter({ hasText: firstName })
        .filter({ hasText: 'Xem chi tiết' });
      await btn(card, 'Chốt phương án').click();
      const a = alert(an);
      await until('enabled', () => btn(a, 'Chốt phương án').isEnabled());
      await snap(an, 'finalize-confirm');
      await btn(a, 'Chốt phương án').click();
      await an.page
        .getByRole('region', { name: 'Lịch trình đang có hiệu lực' })
        .waitFor();
      await a.waitFor({ state: 'detached' });
      await snap(an, 'in-force');
      for (const person of [an, binh]) {
        const shown = await person.call('GET', trip);
        assert.deepEqual(
          [shown.status, shown.schedule_id, shown.start_date, shown.end_date],
          ['not_started', chosen.id, '2030-05-10', '2030-05-11']
        );
        await person.call(
          'DELETE',
          `${trip}/plans/${chosen.id}`,
          undefined,
          409
        );
      }
      await binh.call(
        'POST',
        `${trip}/plans/${chosen.id}/finalize`,
        undefined,
        403
      );
      await an.call(
        'POST',
        `${trip}/plans/${chosen.id}/finalize`,
        undefined,
        409
      );
      assert.ok(await binh.hears(room, 'đã được chốt'), 'the room is told');
    }
  );
  await screen('Bình reads the thông báo about it', async () => {
    await binh.open('/home');
    await binh.page.getByRole('button', { name: /^Thông báo/ }).click();
    await binh.page.getByText(firstName).first().waitFor();
    await snap(binh, 'binh-finalized');
  });

  await http('Bình sets how they are tracked', async () => {
    const defaults = await an.call('GET', trackingSettings);
    const mine = { gps: true, hints: false, radius_m: 50, remind_minutes: 30 };
    await binh.call('PUT', trackingSettings, { ...mine, radius_m: 51 }, 422);
    await binh.call('PUT', trackingSettings, mine);
    assert.deepEqual(await binh.call('GET', trackingSettings), mine);
    assert.deepEqual(await an.call('GET', trackingSettings), defaults);
  });
  await screen(
    'An ends the first chuyến đi; its room becomes read-only',
    async () => {
      await binh.say(room, 'Tin cuối');
      await an.open(`${trip}/members`);
      await btn(main(an), 'Kết thúc chuyến đi').click();
      const a = alert(an);
      await a.getByRole('button', { name: 'Kết thúc chuyến đi' }).waitFor();
      await snap(an, 'end-confirm');
      await btn(a, 'Kết thúc chuyến đi').click();
      await until(
        'ended',
        async () => (await an.call('GET', trip)).status === 'ended'
      );
      await binh.say(room, 'Có ai không?', 403);
      assert.ok(await binh.hears(room, 'Tin cuối'), 'history stays readable');
      const again = await binh.call('POST', `${trip}/matrix/join`);
      assert.deepEqual(again, { room_id: room, read_only: true });
      await binh.open(`${trip}/live`);
      await binh.page
        .getByText('Chuyến đi đã kết thúc. Lịch trình chỉ còn xem lại được.')
        .waitFor();
      await snap(binh, 'live-ended');
    }
  );
}

/** The chuyến đi is under way, and the day turns out differently: UC-08-0003, 0004 and 0006. */
async function adjust(an, binh, chi) {
  // Every trip page (full load or client navigation) logs its browser into Synapse for the
  // poll card; a restart clears the login limit (burst 5, which the steps below use exactly).
  await operator('Synapse restarts to clear the login limit', async () => {
    compose('restart', 'synapse');
    await until(
      'Synapse',
      answers('/_matrix/client/versions'),
      SYNAPSE_WAIT_MS
    );
  });
  const tripName = `Hôm nay ${run}`;
  await screen('Chi registers in a third browser', async () => {
    await register(chi);
    await rename(chi, 'Lê Chi');
    await snap(chi, 'chi-registered');
  });
  const today = new Date().toLocaleDateString('en-CA', {
    timeZone: 'Asia/Ho_Chi_Minh',
  });
  const tomorrow = new Date(Date.parse(`${today}T00:00:00Z`) + DAY_MS)
    .toISOString()
    .slice(0, 10);
  const tripId = await screen('An creates a chuyến đi for today', async () => {
    const id = await createTrip(an, tripName, today, tomorrow);
    await an.page.getByText(tripName).first().waitFor();
    await snap(an, 'today-trip');
    return id;
  });
  const trip = `/trips/${tripId}`;
  const live = person => person.call('GET', `${trip}/live`);

  await screen(
    'Chi, not in the nhóm yet, cannot see the new chuyến đi',
    async () => {
      await chi.open(`${trip}/live`);
      await chi.page
        .getByText('Bạn không còn trong chuyến đi này')
        .first()
        .waitFor();
      await snap(chi, 'stranger-live');
      await seesNoItinerary(chi, tripId);
    }
  );
  const room = await http('Bình and Chi join it and its room', async () => {
    const { room_id } = await an.call('POST', `${trip}/matrix/join`);
    await chi.openChat();
    for (const guest of [binh, chi]) {
      await invite(an, guest, tripId);
      await accept(guest, tripId);
      await guest.call('POST', `${trip}/matrix/join`);
    }
    return room_id;
  });
  await screen('An makes Bình Phó nhóm of today chuyến đi', async () => {
    await makeDeputy(an, tripId, 'Trần Bình');
    await snap(an, 'deputy-made');
  });

  await http('everyone in the nhóm confirms their khai báo', () =>
    declareAll(tripId, an, binh, chi)
  );
  await screen(
    'Bình asks for a phương án from today and keeps it',
    async () => {
      const { region, payload } = await askSolver(binh, tripId, {
        days: 2,
        start: today,
        budget: 2_000_000,
      });
      assert.deepEqual(
        [payload.days, payload.budget_vnd, payload.start_date],
        [2, 2_000_000, today]
      );
      await region.getByRole('link', { name: 'Xem chi tiết' }).first().click();
      await binh.page.waitForURL(/\/plans\/[0-9a-f-]{36}/);
      await binh.page.getByLabel('Tên phương án').fill('Hôm nay');
      await btn(binh.page, 'Giữ phương án').click();
      await binh.page.getByText('Đã giữ bởi Trần Bình').waitFor();
      assert.equal(
        await btn(binh.page, 'Chốt phương án').count(),
        0,
        'chốt is not offered to a Phó nhóm'
      );
      await until('the room is told about the kept phương án', () =>
        binh.hears(room, 'đã lưu phương án “Hôm nay”')
      );
      await snap(binh, 'kept-today');
    }
  );
  await screen('An chốts it; the chuyến đi starts', async () => {
    await an.open(`${trip}/itinerary`);
    const card = main(an)
      .getByRole('listitem')
      .filter({ hasText: 'Hôm nay' })
      .filter({ hasText: 'Xem chi tiết' });
    await btn(card, 'Chốt phương án').click();
    const a = alert(an);
    await until('enabled', () => btn(a, 'Chốt phương án').isEnabled());
    await snap(an, 'today-finalize-confirm');
    await btn(a, 'Chốt phương án').click();
    await an.page
      .getByRole('region', { name: 'Lịch trình đang có hiệu lực' })
      .waitFor();
    await a.waitFor({ state: 'detached' });
    const shown = await an.call('GET', trip);
    assert.deepEqual(
      [shown.status, shown.start_date, shown.end_date],
      ['in_progress', today, tomorrow]
    );
    await snap(an, 'today-in-force');
  });
  await screen('An, Bình and Chi follow the lịch trình on /live', async () => {
    for (const [person, role] of [
      [an, 'leader'],
      [binh, 'deputy'],
      [chi, 'member'],
    ]) {
      await person.open(`${trip}/live`);
      await person.page
        .getByRole('button', { name: /Báo trễ|đổi kế hoạch/ })
        .first()
        .waitFor();
      await person.page.getByRole('listitem').first().waitFor();
      await snap(person, `live-${role}`);
    }
  });
  await screen(
    'Bình sets how they are tracked and exports the lịch trình',
    async () => {
      await binh.open(`${trip}/live`);
      await binh.page
        .getByRole('button', { name: 'Cài đặt theo dõi và xuất lịch trình' })
        .click();
      const d = dialog(binh);
      await d.getByLabel('Gợi ý khi lệch lịch').waitFor();
      await btn(d, '300 m').click();
      await until(
        'saved',
        async () => (await binh.call('GET', trackingSettings)).radius_m === 300
      );
      await snap(binh, 'settings');
      await btn(d, 'Xuất và chia sẻ lịch trình').click();
      const exp = dialog(binh);
      await exp.getByRole('button', { name: 'Tải tệp về' }).waitFor();
      await snap(binh, 'export');
      const download = binh.page.waitForEvent('download');
      await btn(exp, 'Tải tệp về').click();
      const file = await download;
      assert.match(file.suggestedFilename(), /\.ics$/);
      const ics = readFileSync(await file.path(), 'utf8');
      const shown = await binh.call('GET', `${trip}/live`);
      const stops = shown.days.flatMap(({ items }) => items);
      const starts = [...ics.matchAll(/^DTSTART:(.+)\r$/gm)].map(m => m[1]);
      assert.deepEqual(
        starts,
        stops.map(({ arrive_at }) =>
          new Date(arrive_at).toISOString().replace(/[-:]|\.\d+/g, '')
        )
      );
      // The export dialog hands back to "Theo dõi chuyến đi"; close it to be on /live again.
      const back = binh.page.getByRole('dialog', {
        name: 'Theo dõi chuyến đi',
      });
      await back.getByRole('button', { name: 'Close' }).click();
      await back.waitFor({ state: 'detached' });
    }
  );

  let seenLiveAt = 0;
  await screen('An looks at /live, with no đề xuất yet', async () => {
    // From before the open: the cached list is younger than this measure, never older.
    seenLiveAt = Date.now();
    await an.open(`${trip}/live`);
    await an.page
      .getByRole('button', { name: /Báo trễ|đổi kế hoạch/ })
      .first()
      .waitFor();
    await an.page.getByRole('listitem').first().waitFor();
    assert.equal(await an.page.getByText('Đề xuất điều chỉnh').count(), 0);
    await snap(an, 'live-before-proposals');
  });
  await screen('An goes to the hội thoại on the chuyến đi page', async () => {
    await an.page.getByRole('link', { name: 'Về chuyến đi' }).click();
    await an.page.getByRole('button', { name: 'Hội thoại' }).click();
    await an.page.getByPlaceholder('Nhắn tin cho nhóm…').waitFor();
    assert.equal(
      await an.page.getByRole('link', { name: 'Mở đề xuất' }).count(),
      0
    );
    await snap(an, 'chat-open');
  });
  const note = `Riêng tư ${run}`;
  await screen('Bình proposes an adjustment with a private note', async () => {
    await sendProposal(binh, {
      note,
      shots: ['report', 'alternatives', 'sent'],
    });
    await binh.page.getByText(`Ghi chú riêng: ${note}`).waitFor();
    await snap(binh, 'live-proposed');
    await until('the room gets the summary', () =>
      chi.hears(room, 'đề xuất điều chỉnh')
    );
    assert.ok(
      !(await chi.hears(room, note)),
      'the private note stays out of the hội thoại'
    );
  });
  await http('only An, who decides, reads the private note', async () => {
    assert.equal((await live(an)).adjustments[0].note, note);
    assert.equal((await live(chi)).adjustments[0].note, undefined);
  });
  let chiProposal;
  await screen('Chi proposes too, and cannot apply', async () => {
    await chi.open(`${trip}/live`);
    await chi.page.getByText('Đề xuất của Trần Bình').waitFor();
    assert.equal(await chi.page.getByText(`Ghi chú riêng: ${note}`).count(), 0);
    assert.equal(await btn(main(chi), 'Áp dụng').count(), 0);
    await sendProposal(chi, {
      shots: ['report', 'alternatives', 'sent'],
    });
    await chi.page.getByText('Đề xuất của Lê Chi').waitFor();
    await chi.page.getByText('· 2 đang chờ').waitFor();
    assert.equal(await btn(main(chi), 'Áp dụng').count(), 0);
    await chi.page
      .getByText('Đang chờ Trưởng nhóm áp dụng. Lịch trình chưa thay đổi.')
      .first()
      .waitFor();
    await snap(chi, 'live-pending');
    const listed = await live(chi);
    assert.equal(listed.adjustments.length, 2);
    chiProposal = listed.adjustments[0];
    assert.equal(chiProposal.author.display_name, 'Lê Chi');
  });
  await screen(
    "Within a minute, An opens Chi's new đề xuất from the hội thoại",
    async () => {
      // Same SPA session: An's /live list is in the cache (its screen is unmounted, so the
      // minute poll is not running). The age check keeps the stale-list premise honest: on
      // the old staleTime 1m code a link opened after the minute would just read again.
      const links = an.page.getByRole('link', { name: 'Mở đề xuất' });
      await until(
        'the hội thoại shows both proposals',
        async () => (await links.count()) >= 2,
        CHAT_SYNC_WAIT_MS
      );
      await snap(an, 'chat-notices');
      assert.ok(
        Date.now() - seenLiveAt < LIVE_STALE_WINDOW_MS,
        'the /live list must still be inside the minute when the link opens it'
      );
      await links.last().click();
      const card = main(an)
        .getByRole('article')
        .filter({ hasText: 'Đề xuất của Lê Chi' });
      await card.getByRole('button', { name: 'Áp dụng' }).waitFor();
      assert.equal(await an.page.getByText(/không còn chờ áp dụng/).count(), 0);
      await snap(an, 'live-highlighted');
    }
  );
  await screen(
    "An applies Chi's đề xuất; Bình's expires; the room is told",
    async () => {
      const before = await live(an);
      const icsBefore = await an.fetch('GET', `${trip}/itinerary.ics`);
      const card = main(an)
        .getByRole('article')
        .filter({ hasText: 'Đề xuất của Lê Chi' });
      await btn(card, 'Áp dụng').click();
      const a = alert(an);
      await a.getByRole('button', { name: 'Áp dụng' }).waitFor();
      await snap(an, 'apply-confirm');
      await btn(a, 'Áp dụng').click();
      await a.waitFor({ state: 'detached' });
      await card.getByText('Đã áp dụng', { exact: true }).waitFor();
      const expired = main(an)
        .getByRole('article')
        .filter({ hasText: 'Đề xuất của Trần Bình' });
      await expired.getByText('Hết hiệu lực', { exact: true }).waitFor();
      await snap(an, 'applied');
      await until('the room is told the lịch trình changed', () =>
        binh.hears(room, 'Lịch trình đã được điều chỉnh')
      );
      const after = await live(an);
      assert.notEqual(after.plan_id, before.plan_id);
      assert.deepEqual(after.days[0], before.days[0], 'today stays as it was');
      const stopKey = s => [s.seq, s.place_id, s.arrive_at, s.depart_at];
      assert.deepEqual(
        after.days[1].items.map(stopKey),
        chiProposal.stops.map(stopKey)
      );
      const events = file => file.replace(/^DTSTAMP:.*\r\n/gm, '');
      assert.notEqual(
        events(await an.fetch('GET', `${trip}/itinerary.ics`)),
        events(icsBefore),
        'the calendar file changes'
      );
      await an.page.getByRole('link', { name: 'Về chuyến đi' }).click();
      await an.page
        .getByText('Đã điều chỉnh so với phương án được chốt')
        .waitFor();
      await snap(an, 'itinerary-adjusted');
    }
  );
  await screen(
    'The phương án the lịch trình was adjusted from cannot be deleted',
    async () => {
      const { plans } = await an.call('GET', `${trip}/plans?kept=true`);
      const base = plans.find(plan => plan.title === 'Hôm nay');
      assert.ok(base, 'the kept phương án is still there');
      await an.open(`${trip}/plans/${base.id}`);
      await an.page.getByText('Đã giữ bởi Trần Bình').waitFor();
      await an.page.getByRole('button', { name: 'Xoá phương án' }).click();
      await btn(alert(an), 'Xoá phương án').click();
      await an.page
        .getByText('Không thể xóa phương án đã chốt làm lịch trình.')
        .waitFor();
      await snap(an, 'delete-refused');
    }
  );
  await screen('An removes Chi midway from the tab Thông tin', async () => {
    await an.open(`${trip}/members`);
    await main(an).getByRole('button', { name: 'Loại Lê Chi' }).click();
    const a = alert(an);
    await a.getByText('Loại Lê Chi khỏi chuyến đi?').waitFor();
    await snap(an, 'remove-confirm');
    await btn(a, 'Loại khỏi chuyến đi').click();
    await an.page.getByText('Đã loại Lê Chi khỏi chuyến đi.').waitFor();
    await until(
      'Chi is gone from the list',
      async () =>
        (await main(an)
          .getByRole('listitem')
          .filter({ hasText: 'Lê Chi' })
          .count()) === 0
    );
    assert.deepEqual(await memberNames(an, tripId), ['Nguyễn An', 'Trần Bình']);
    await snap(an, 'removed');
  });
  await screen('Chi loses the chuyến đi and the hội thoại', async () => {
    await chi.open(`${trip}/live`);
    await chi.page
      .getByText('Bạn không còn trong chuyến đi này', { exact: true })
      .waitFor();
    await snap(chi, 'removed-live');
    await seesNoItinerary(chi, tripId);
    const join = JSON.parse(
      await chi.fetch('POST', `${trip}/matrix/join`, undefined, 404)
    );
    assert.equal(join.code, 'TRIP_NOT_FOUND');
    // Synapse still shows a departed member the history she saw; what she loses is joining
    // the hội thoại again (Gin refuses, Matrix refuses a rejoin) and posting to it.
    await chi.matrix(
      'POST',
      `/rooms/${encodeURIComponent(room)}/join`,
      {},
      403
    );
    await chi.say(room, 'Còn ai không?', 403);
    await chi.open(trip);
    await chi.page.waitForURL(url => new URL(url).pathname === '/trips');
    await chi.page
      .getByText('Bạn không còn trong chuyến đi này.', { exact: true })
      .waitFor();
    await snap(chi, 'removed-trip');
    assert.equal(await chi.page.getByText(tripName).count(), 0);
    await chi.open(`${trip}/chat`);
    await chi.page.waitForURL(url => new URL(url).pathname === '/trips');
    await chi.page
      .getByText('Bạn không còn trong chuyến đi này.', { exact: true })
      .waitFor();
  });
  await screen(
    'Bình proposes one more, to expire when the chuyến đi ends',
    async () => {
      // An applied a đề xuất since Bình last read /live; open it again for the new plan id.
      await binh.open(`${trip}/live`);
      await binh.page
        .getByRole('button', { name: /Báo trễ|đổi kế hoạch/ })
        .first()
        .waitFor();
      await sendProposal(binh, {
        shots: ['report-last', 'alternatives-last', 'sent-last'],
      });
      await binh.page.getByText('Chờ áp dụng', { exact: true }).waitFor();
      await binh.page.getByText('· 1 đang chờ').waitFor();
      await snap(binh, 'live-pending-last');
    }
  );
  await screen(
    'An ends the chuyến đi from the live settings; the room becomes read-only',
    async () => {
      await an.open(`${trip}/live/settings`);
      const d = dialog(an);
      await d.getByLabel('Gợi ý khi lệch lịch').waitFor();
      await btn(d, 'Kết thúc chuyến đi').click();
      const a = alert(an);
      await a.getByRole('button', { name: 'Kết thúc chuyến đi' }).waitFor();
      await snap(an, 'end-confirm');
      await btn(a, 'Kết thúc chuyến đi').click();
      await until(
        'ended',
        async () => (await an.call('GET', trip)).status === 'ended'
      );
      await an.open(`${trip}/live`);
      await an.page
        .getByText('Chuyến đi đã kết thúc. Lịch trình chỉ còn xem lại được.')
        .waitFor();
      await snap(an, 'live-ended-leader');
      const shown = await binh.call('GET', `${trip}/live`);
      assert.equal(shown.status, 'ended');
      assert.equal(
        shown.adjustments.filter(a => a.status === 'pending').length,
        0
      );
      await binh.open(`${trip}/live`);
      await binh.page
        .getByText('Chuyến đi đã kết thúc. Lịch trình chỉ còn xem lại được.')
        .waitFor();
      await binh.page
        .getByText('Hết hiệu lực', { exact: true })
        .first()
        .waitFor();
      await snap(binh, 'live-ended');
      await binh.say(room, 'Có ai không?', 403);
      assert.ok(
        await binh.hears(room, 'Lịch trình đã được điều chỉnh'),
        'history stays readable'
      );
      const again = await binh.call('POST', `${trip}/matrix/join`);
      assert.deepEqual(again, { room_id: room, read_only: true });
      await binh.open(`${trip}/live/report`);
      const report = dialog(binh);
      await report.locator('select').first().waitFor();
      await report.getByRole('button', { name: /Tìm phương án/ }).click();
      await report.getByRole('alert').waitFor();
      await snap(binh, 'report-after-end');
    }
  );
}

async function outage(an, binh) {
  await operator(
    'Synapse restarts to clear the login limit before the outage',
    async () => {
      compose('restart', 'synapse');
      await until(
        'Synapse',
        answers('/_matrix/client/versions'),
        SYNAPSE_WAIT_MS
      );
    }
  );
  const oldName = `Trước sự cố ${run}`;
  const newName = `Sau sự cố ${run}`;
  const tripId = await screen('An creates a second chuyến đi', async () => {
    const id = await createTrip(an, oldName);
    await snap(an, 'second-trip');
    return id;
  });
  const room = await http('An opens its room and invites Bình', async () => {
    const { room_id } = await an.call('POST', `/trips/${tripId}/matrix/join`);
    await invite(an, binh, tripId);
    return room_id;
  });

  await operator('Synapse stops', () => compose('stop', 'synapse'));
  await http('Bình can still accept', async () => {
    await accept(binh, tripId);
    assert.deepEqual(await memberNames(an, tripId), ['Nguyễn An', 'Trần Bình']);
  });
  await screen('Bình can still change their name', async () => {
    await rename(binh, 'Trần Thanh Bình');
    await snap(binh, 'binh-renamed');
  });
  await http('An can still rename the chuyến đi', () =>
    an.call('PATCH', `/trips/${tripId}`, { name: newName })
  );
  await operator('the API restarts while Synapse is down', async () => {
    compose('restart', 'api');
    await until('the API', answers('/healthz'));
  });
  await http('nothing the nhóm changed was lost', async () => {
    const trip = await an.call('GET', `/trips/${tripId}`);
    assert.equal(trip.name, newName);
    assert.deepEqual(await memberNames(an, tripId), [
      'Nguyễn An',
      'Trần Thanh Bình',
    ]);
  });

  await operator('Synapse returns and still shows the old room', async () => {
    compose('start', 'synapse');
    await until(
      'Synapse',
      answers('/_matrix/client/versions'),
      SYNAPSE_WAIT_MS
    );
    assert.deepEqual(await an.room(room), {
      name: oldName,
      people: ['Nguyễn An'],
    });
  });
  await operator('/api-reconcile-rooms repairs the room', async () => {
    compose('exec', '-T', 'api', '/api-reconcile-rooms');
    assert.deepEqual(await an.room(room), {
      name: newName,
      people: ['Nguyễn An', 'Trần Thanh Bình'],
    });
    await binh.say(room, 'Tôi đã vào được');
    assert.ok(await an.hears(room, 'Tôi đã vào được'));
  });
}

rmSync(shots, { force: true, recursive: true });
mkdirSync(shots, { recursive: true });
const browser = await chromium.launch();
const people = [];
try {
  for (const name of ['Nguyễn An', 'Trần Binh', 'Lê Chi'])
    people.push(await Person.arrive(browser, name));
  await journey(...people);
  await adjust(...people);
  await outage(...people);
  console.log(`Passed. Screenshots: ${shots}`);
} catch (error) {
  console.error(error);
  for (const [i, person] of people.entries())
    await person.shot(`failure-${i + 1}`).catch(() => {});
  process.exitCode = 1;
} finally {
  await browser.close();
  // A failure during the outage must not leave the stack without Synapse.
  compose('start', 'synapse');
}
