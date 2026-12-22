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
import { mkdirSync, readFileSync } from 'node:fs';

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

const compose = (...args) =>
  execFileSync(join(workspace, 'tools/e2e-stack.sh'), args, {
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'pipe'],
  });

let stepNumber = 0;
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

  open(path) {
    return this.page.goto(origin + path);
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

async function createTrip(person, name) {
  const { page } = person;
  await person.open('/trips/new');
  await page.getByLabel('Tên chuyến đi').fill(name);
  await page.getByLabel('Ngày đi').fill('2030-05-10');
  await page.getByLabel('Ngày về').fill('2030-05-11');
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

async function journey(an, binh, chi) {
  await screen('An registers with the code from the e-mail', async () => {
    await register(an);
    await an.shot('01-an-registered');
  });
  await screen('Bình registers in another browser', () => register(binh));
  await screen('both set their display names', async () => {
    await rename(an, 'Nguyễn An');
    await rename(binh, 'Trần Bình');
    await binh.shot('02-binh-profile');
  });

  const tripName = `Hà Nội mùa thu ${run}`;
  const tripId = await screen('An creates a chuyến đi', async () => {
    const id = await createTrip(an, tripName);
    await an.page.getByText(tripName).first().waitFor();
    await an.shot('03-an-trip');
    return id;
  });
  await http('An finds Bình by e-mail and invites them', () =>
    invite(an, binh, tripId)
  );
  await screen('Bình is told about the invitation', async () => {
    await binh.open('/notifications');
    await binh.page.getByText(tripName).first().waitFor();
    await binh.shot('04-binh-invited');
  });
  await http('Bình accepts and both are in the nhóm', async () => {
    await accept(binh, tripId);
    assert.deepEqual(await memberNames(an, tripId), ['Nguyễn An', 'Trần Bình']);
  });

  const room = await http('both open the hội thoại on Synapse', async () => {
    await an.openChat();
    await binh.openChat();
    const { room_id } = await an.call('POST', `/trips/${tripId}/matrix/join`);
    const joined = await binh.call('POST', `/trips/${tripId}/matrix/join`);
    assert.deepEqual(joined, { room_id, read_only: false });
    assert.deepEqual(await an.room(room_id), {
      name: tripName,
      people: ['Nguyễn An', 'Trần Bình'],
    });
    await binh.say(room_id, 'Chào An!');
    assert.ok(await an.hears(room_id, 'Chào An!'), 'An reads the message');
    return room_id;
  });

  const plan = await http('the solver answers a gợi ý phương án', async () => {
    const suggested = await binh.call(
      'POST',
      `/trips/${tripId}/plans/suggest`,
      { days: 2, budget_vnd: 2_000_000 }
    );
    assert.equal(suggested.start_date, '2030-05-10');
    assert.equal(suggested.end_date, '2030-05-11');
    assert.equal(suggested.days.length, 2);
    for (const { day, items } of suggested.days) {
      assert.ok(items.length > 0, `day ${day} has stops`);
      items.forEach((item, i) => {
        assert.ok(item.arrive_at <= item.depart_at, 'arrives, then leaves');
        if (i)
          assert.ok(
            items[i - 1].depart_at <= item.arrive_at,
            'stops do not overlap'
          );
      });
    }
    return suggested;
  });
  await http('Bình keeps it, An sees it and the room is told', async () => {
    await binh.call('POST', `/trips/${tripId}/plans/${plan.id}/keep`, {
      name: 'Phố cổ hai ngày',
    });
    const { plans } = await an.call('GET', `/trips/${tripId}/plans`);
    assert.deepEqual(
      plans.map(kept => [kept.id, kept.title, kept.kept_by_name]),
      [[plan.id, 'Phố cổ hai ngày', 'Trần Bình']]
    );
    assert.ok(await an.hears(room, 'Phố cổ hai ngày'), 'the room is told');
  });

  const finalize = `/trips/${tripId}/plans/${plan.id}/finalize`;
  await http('only the Trưởng nhóm can chốt the phương án', async () => {
    await binh.call('POST', finalize, undefined, 403);
    assert.equal((await an.call('GET', `/trips/${tripId}`)).status, 'planning');
    await an.call('POST', finalize);
    await an.call('POST', finalize, undefined, 409);
  });
  await http('both see the lịch trình and the room is told', async () => {
    for (const person of [an, binh]) {
      const trip = await person.call('GET', `/trips/${tripId}`);
      assert.deepEqual(
        [trip.status, trip.schedule_id, trip.start_date, trip.end_date],
        ['not_started', plan.id, '2030-05-10', '2030-05-11']
      );
    }
    assert.ok(await binh.hears(room, 'đã được chốt'), 'the room is told');
    await an.call(
      'DELETE',
      `/trips/${tripId}/plans/${plan.id}`,
      undefined,
      409
    );
  });
  await screen('Bình reads the thông báo about it', async () => {
    await binh.open('/notifications');
    await binh.page.getByText('Phố cổ hai ngày').first().waitFor();
    await binh.shot('05-binh-finalized');
  });

  const settings = '/me/tracking-settings';
  await http('Bình sets how they are tracked', async () => {
    const defaults = await an.call('GET', settings);
    const mine = { gps: true, hints: false, radius_m: 50, remind_minutes: 30 };
    await binh.call('PUT', settings, { ...mine, radius_m: 51 }, 422);
    await binh.call('PUT', settings, mine);
    assert.deepEqual(await binh.call('GET', settings), mine);
    assert.deepEqual(await an.call('GET', settings), defaults);
  });
  await http('Bình reads the lịch trình and downloads it', async () => {
    const live = await binh.call('GET', `/trips/${tripId}/live`);
    assert.deepEqual(
      [live.plan_id, live.status, live.today, live.settings.radius_m],
      [plan.id, 'not_started', null, 50]
    );
    assert.deepEqual(
      live.days.map(({ date, items }) => [date, items.map(i => i.place_id)]),
      plan.days.map(({ items }, i) => [
        ['2030-05-10', '2030-05-11'][i],
        items.map(item => item.place_id),
      ])
    );
    const stops = live.days.flatMap(({ items }) => items);
    for (const { lat, lon } of stops)
      assert.ok(lat > 20 && lat < 22 && lon > 105 && lon < 107, 'in Hà Nội');

    const file = await binh.fetch('GET', `/trips/${tripId}/itinerary.ics`);
    const starts = [...file.matchAll(/^DTSTART:(.+)\r$/gm)].map(m => m[1]);
    assert.deepEqual(
      starts,
      stops.map(({ arrive_at }) =>
        new Date(arrive_at).toISOString().replace(/[-:]|\.\d+/g, '')
      )
    );
  });
  await screen('Chi registers', () => register(chi));
  await http('only while in the nhóm can Chi see the lịch trình', async () => {
    await seesNoItinerary(chi, tripId);
    await invite(an, chi, tripId);
    await accept(chi, tripId);
    const { plan_id } = await chi.call('GET', `/trips/${tripId}/live`);
    assert.equal(plan_id, plan.id);
    const { id } = await chi.call('GET', '/me');
    await an.call('DELETE', `/trips/${tripId}/members/${id}`);
    await seesNoItinerary(chi, tripId);
  });

  await http('An ends the chuyến đi and its room is read-only', async () => {
    await binh.say(room, 'Tin cuối');
    await an.call('POST', `/trips/${tripId}/end`);
    await binh.say(room, 'Có ai không?', 403);
    assert.ok(await binh.hears(room, 'Tin cuối'), 'history stays readable');
    const again = await binh.call('POST', `/trips/${tripId}/matrix/join`);
    assert.deepEqual(again, { room_id: room, read_only: true });
  });
}

/** The chuyến đi is under way, and the day turns out differently: UC-08-0003, 0004 and 0006. */
async function adjust(an, binh, chi) {
  const tripName = `Hôm nay ${run}`;
  const tripId = await screen('An creates a chuyến đi for today', () =>
    createTrip(an, tripName)
  );
  const trip = `/trips/${tripId}`;
  const live = person => person.call('GET', `${trip}/live`);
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
  const first = await http('a plan from today starts it at once', async () => {
    const today = new Date().toLocaleDateString('en-CA', {
      timeZone: 'Asia/Ho_Chi_Minh',
    });
    const plan = await an.call('POST', `${trip}/plans/suggest`, {
      days: 2,
      start_date: today,
      budget_vnd: 2_000_000,
    });
    await an.call('POST', `${trip}/plans/${plan.id}/keep`, { name: 'Hôm nay' });
    await an.call('POST', `${trip}/plans/${plan.id}/finalize`);
    const shown = await live(binh);
    assert.deepEqual(
      [shown.status, shown.today, shown.adjustments],
      ['in_progress', 1, []]
    );
    // Tomorrow's stops are ahead at whatever hour this runs.
    assert.ok(shown.days[1].items.length >= 3, 'tomorrow has three stops');
    return shown;
  });

  const preview = (person, body) =>
    person.call('QUERY', `${trip}/adjustments/alternatives`, body);
  const propose = async (person, planId, seq, note, wanted) => {
    const { conflicts, alternatives } = await preview(person, {
      seq,
      day: 2,
      plan_id: planId,
    });
    assert.ok(alternatives.length, `something fits: ${conflicts}`);
    const chosen =
      alternatives.find(({ kind }) => kind === wanted) ?? alternatives[0];
    const sent = await person.call(
      'POST',
      `${trip}/adjustments`,
      { ...chosen, note, plan_id: planId, reason: 'weather' },
      201
    );
    assert.deepEqual([sent.status, sent.posted], ['pending', true]);
    assert.deepEqual(sent.stops, chosen.stops, 'what was previewed is sent');
    return sent;
  };
  const note = `Riêng tư ${run}`;
  const proposed = await http(
    'Bình, unsure, is asked and proposes',
    async () => {
      const asked = await preview(binh, {});
      assert.ok(asked.question && asked.stops.length, 'asks which stop');
      const sent = await propose(binh, first.plan_id, 2, note, 'replace');
      assert.equal(sent.changes[0].kind, 'replace', sent.summary);
      assert.ok(
        await chi.hears(room, sent.summary),
        'the room gets the summary'
      );
      assert.ok(!(await chi.hears(room, note)), 'but never the private note');
      assert.equal((await live(an)).plan_id, first.plan_id, 'nothing changed');
      return sent;
    }
  );
  await http('only An, who decides, reads the private note', async () => {
    assert.equal((await live(an)).adjustments[0].note, note);
    assert.equal((await live(chi)).adjustments[0].note, undefined);
  });
  const second = await http('Chi proposes too but cannot apply', async () => {
    const sent = await propose(chi, first.plan_id, 3, '', 'drop');
    for (const { id } of [proposed, sent])
      await chi.call('POST', `${trip}/adjustments/${id}/apply`, undefined, 403);
    return sent;
  });
  const status = async (person, id) =>
    (await live(person)).adjustments.find(sent => sent.id === id).status;
  await http('An applies one and the other expires', async () => {
    const calendar = await binh.fetch('GET', `${trip}/itinerary.ics`);
    await an.call('POST', `${trip}/adjustments/${proposed.id}/apply`);
    const now = await live(chi);
    assert.notEqual(now.plan_id, first.plan_id);
    assert.deepEqual(now.days[0], first.days[0], 'today stays as it was');
    assert.deepEqual(
      now.days[1].items.map(stop => [stop.place_id, stop.arrive_at]),
      proposed.stops.map(stop => [stop.place_id, stop.arrive_at])
    );
    assert.equal(await status(binh, proposed.id), 'applied');
    assert.equal(await status(chi, second.id), 'expired');
    await an.call(
      'POST',
      `${trip}/adjustments/${second.id}/apply`,
      undefined,
      409
    );
    const events = file => file.replace(/^DTSTAMP:.*\r\n/gm, '');
    const changed = await binh.fetch('GET', `${trip}/itinerary.ics`);
    assert.notEqual(events(changed), events(calendar), 'the file changes');
    assert.ok(await binh.hears(room, 'Lịch trình đã được điều chỉnh'));
  });
  await http('ending expires what is still pending', async () => {
    const { plan_id } = await live(binh);
    const last = await propose(binh, plan_id, 1, '', 'drop');
    await an.call('POST', `${trip}/end`);
    assert.equal(await status(binh, last.id), 'expired');
    const shown = await live(binh);
    assert.deepEqual([shown.status, shown.plan_id], ['ended', plan_id]);
    assert.ok(await binh.hears(room, 'Chuyến đi đã kết thúc'), 'room is told');
    await binh.say(room, 'Có ai không?', 403);
  });
}

async function outage(an, binh) {
  const oldName = `Trước sự cố ${run}`;
  const newName = `Sau sự cố ${run}`;
  const tripId = await screen('An creates a second chuyến đi', () =>
    createTrip(an, oldName)
  );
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
  await screen('Bình can still change their name', () =>
    rename(binh, 'Trần Thanh Bình')
  );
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
    await until('Synapse', answers('/_matrix/client/versions'), 90_000);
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
