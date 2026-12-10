import { test, expect } from '@playwright/test';
import { spawn, execFileSync, type ChildProcess } from 'node:child_process';
import { createServer, type Server, type ServerResponse } from 'node:http';
import { createServer as createNetServer } from 'node:net';
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';

test('oikea Go-palvelin: haku, katko, vanheneminen, uudelleenkäynnistys ja toipuminen', async ({ page }) => {
  test.setTimeout(120_000);
  const root = resolve('..');
  const dir = mkdtempSync(join(process.env.WEATHER_E2E_TMPDIR ?? tmpdir(), 'weather-e2e-'));
  const binary = join(dir, 'weather-station');
  const samples = {
    observation: readFileSync(join(root, 'docs/feasibility/evidence/hamina-observation.xml')),
    forecast: readFileSync(join(root, 'docs/feasibility/evidence/hamina-forecast.xml'))
  };
  let mode: 'ok' | 'invalid' | 'offline' = 'ok';
  let child: ChildProcess | undefined;
  let mock: Server | undefined;
  try {
    execFileSync('go', ['build', '-o', binary, './cmd/weather-station'], { cwd: root });
    mock = createServer((req, res) => {
      if (mode === 'offline') { res.writeHead(503); res.end(); return; }
      if (mode === 'invalid') { res.end('<broken>'); return; }
      const query = new URL(req.url!, 'http://localhost').searchParams.get('storedquery_id') ?? '';
      res.end(query.includes('observations') ? samples.observation : samples.forecast);
    });
    await new Promise<void>(resolve => mock!.listen(0, '127.0.0.1', resolve));
    const sourcePort = (mock.address() as { port: number }).port;
    const allocate = createNetServer();
    await new Promise<void>(resolve => allocate.listen(0, '127.0.0.1', resolve));
    const appPort = (allocate.address() as { port: number }).port;
    await new Promise<void>((resolve, reject) => allocate.close(err => err ? reject(err) : resolve()));
    const url = `http://127.0.0.1:${appPort}`;
    async function start(now: string) {
      child = spawn(binary, [], { cwd: root, env: { ...process.env,
        WEATHER_LISTEN: `127.0.0.1:${appPort}`, WEATHER_SOURCE_URL: `http://127.0.0.1:${sourcePort}/wfs`,
        WEATHER_CACHE_DIR: join(dir, 'cache'), WEATHER_STATIC_DIR: join(root, 'web/dist'), WEATHER_TEST_NOW: now
      }, stdio: 'ignore' });
      await expect.poll(async () => {
        try { const r = await fetch(`${url}/api/water-level/hamina`); return r.status; } catch { return 0; }
      }, { timeout: 10_000 }).toBe(200);
      await expect.poll(async () => {
        const r = await fetch(`${url}/api/water-level/hamina`);
        const data = await r.json();
        return data.observation.attempt.result !== 'pending' && data.forecast.attempt.result !== 'pending';
      }, { timeout: 10_000 }).toBe(true);
    }
    async function stop() {
      if (!child) return;
      const process = child;
      child = undefined;
      await new Promise<void>((resolve, reject) => {
        process.once('exit', () => resolve());
        if (!process.kill('SIGTERM')) reject(new Error('Go process did not stop'));
      });
    }

    await start('2026-11-16T18:08:00Z');
    await page.goto(url);
    await expect(page.getByText('32,1 cm', { exact: true })).toBeVisible();
    await expect(page.getByText('Tuore', { exact: true })).toHaveCount(2);
    await stop();
    mode = 'invalid';
    await start('2026-11-16T18:09:00Z');
    await page.goto(url);
    await expect(page.getByText('32,1 cm', { exact: true })).toBeVisible();
    await expect(page.getByText(/Viimeisin haku epäonnistui/)).toHaveCount(2);
    await stop();
    mode = 'offline';
    await start('2026-11-16T18:50:00Z');
    await page.goto(url);
    await expect(page.getByText('32,1 cm', { exact: true })).toBeVisible();
    await expect(page.getByText(/Vanhentunut.*Viimeisin haku epäonnistui/)).toBeVisible();
    await expect(page.getByText(/Yhteenveto ei ole saatavilla/)).toBeVisible();
    await stop();
    mode = 'ok';
    await start('2026-11-16T18:10:00Z');
    await page.goto(url);
    await expect(page.getByText('Tuore', { exact: true })).toHaveCount(2);
    await expect(page.getByText(/Viimeisin haku epäonnistui/)).toHaveCount(0);
    await stop();
  } finally {
    if (child) {
      const process = child;
      await new Promise<void>(resolve => {
        process.once('exit', () => resolve());
        if (!process.kill('SIGTERM')) resolve();
      });
    }
    if (mock) await new Promise<void>(resolve => mock!.close(() => resolve()));
    rmSync(dir, { recursive: true, force: true });
  }
});

type CottageModes = {
  editedBroken: boolean;
  editedBadFeelsLike: boolean;
  editedOnlyRain: boolean;
  dailyFull: boolean;
  harmonieBroken: boolean;
  updated: boolean;
  waveWrongPoint: boolean;
  holdWave: boolean;
};

type CottageEnvironment = {
  url: string;
  modes: CottageModes;
  start: (cache: string, editedResult?: string, harmonieResult?: string, now?: string, locations?: object) => Promise<void>;
  stop: () => Promise<void>;
  requests: string[];
  releaseWave: () => void;
};

async function withCottageEnvironment(run: (environment: CottageEnvironment) => Promise<void>) {
  test.setTimeout(120_000);
  const root = resolve('..');
  const dir = mkdtempSync(join(process.env.WEATHER_E2E_TMPDIR ?? tmpdir(), 'cottage-e2e-'));
  const binary = join(dir, 'weather-station');
  const editedBase = readFileSync(join(root, 'internal/fmi/testdata/edited.xml'), 'utf8');
  // The XML begins at 23:00 UTC; these are the subsequent hourly row indices.
  const zeroRainAt01UTC = 2;
  const positiveRainAt02UTC = 3;
  const missingHourAt03UTC = 4;
  const edited = editedBase
    .replace('</swe:DataRecord>', '<swe:field name="Precipitation1h" xlink:href="https://opendata.fmi.fi/meta?observableProperty=forecast&amp;param=Precipitation1h&amp;language=eng"/></swe:DataRecord>')
    .replace('</swe:DataRecord>', '<swe:field name="FeelsLike" xlink:href="https://opendata.fmi.fi/meta?observableProperty=forecast&amp;param=FeelsLike&amp;language=eng"/></swe:DataRecord>')
    .replace(/(<gml:doubleOrNilReasonTupleList>)([\s\S]*?)(<\/gml:doubleOrNilReasonTupleList>)/, (_, start: string, values: string, end: string) => {
      const rows = values.trim().split('\n').map((row, i) => {
        if (i === missingHourAt03UTC) return 'NaN NaN NaN NaN NaN NaN NaN';
        return `${row.trim()} ${i === zeroRainAt01UTC ? '0' : i === positiveRainAt02UTC ? '0.3' : 'NaN'} ${i === 1 ? '-6.25' : i === 2 ? '0' : i === 3 ? 'NaN' : 'NaN'}`;
      });
      return `${start}\n${rows.join('\n')}\n${end}`;
    });
  const harmonie = readFileSync(join(root, 'internal/fmi/testdata/harmonie.xml'), 'utf8')
    .replace('2026-12-07T21:00:00Z', '2026-12-07T10:00:00Z');
  const observation = readFileSync(join(root, 'docs/feasibility/evidence/hamina-observation.xml'));
  const waterForecast = readFileSync(join(root, 'docs/feasibility/evidence/hamina-forecast.xml'));
  const rainOnly = edited.replace(/(<gml:doubleOrNilReasonTupleList>)([\s\S]*?)(<\/gml:doubleOrNilReasonTupleList>)/, (_, start: string, values: string, end: string) =>
    `${start}\n${values.trim().split('\n').map(row => `NaN NaN NaN NaN NaN ${row.trim().split(/\s+/)[5]} NaN`).join('\n')}\n${end}`);
  const editedDaily = edited.replace(/(<gml:doubleOrNilReasonTupleList>)([\s\S]*?)(<\/gml:doubleOrNilReasonTupleList>)/, (_, start: string, values: string, end: string) =>
    `${start}\n${values.trim().split('\n').map((row, i) => {
      const fields = row.trim().split(/\s+/);
      if (i >= 24 && i <= 47) fields[5] = '0.125';
      return fields.join(' ');
    }).join('\n')}\n${end}`);
  const newObservation = observation.toString('utf8')
    .replaceAll('2026-11-16T17:', '2026-12-07T22:')
    .replaceAll('2026-11-16T18:', '2026-12-07T23:')
    .replace('<wml2:value>321.0</wml2:value>', '<wml2:value>352.0</wml2:value>');
  const newHarmonie = harmonie.replace('4.33 287.0 9.3', '17.0 287.0 9.3');
  // Shift the recorded WAM sample three days back to match the cottage fixtures.
  const wave = readFileSync(join(root, 'docs/feasibility/evidence/wam-lilla-kroko-2026-12-10.xml'), 'utf8')
    .replaceAll('2026-12-10', '2026-12-07').replaceAll('2026-12-11', '2026-12-08').replaceAll('2026-12-12', '2026-12-09')
    .replace(/\b179\d{7}\b/g, value => String(Number(value) - 3 * 24 * 3600));
  let child: ChildProcess | undefined;
  let mock: Server | undefined;
  const modes: CottageModes = { editedBroken: false, editedBadFeelsLike: false, editedOnlyRain: false, dailyFull: false, harmonieBroken: false, updated: false, waveWrongPoint: false, holdWave: false };
  const requests: string[] = [];
  let heldWave: ServerResponse | undefined;
  try {
    execFileSync('go', ['build', '-o', binary, './cmd/weather-station'], { cwd: root });
    mock = createServer((req, res) => {
      requests.push(req.url!);
      const query = new URL(req.url!, 'http://localhost').searchParams.get('storedquery_id') ?? '';
      if (query.includes('wam') && modes.holdWave) heldWave = res;
      else if (query.includes('wam')) res.end(modes.waveWrongPoint ? wave.replace('<gml:pos>60.41462 26.69740', '<gml:pos>60.41562 26.69740') : wave);
      else if (query.includes('edited')) res.end(modes.editedBroken ? '<broken>' : modes.editedBadFeelsLike ? edited.replace('param=FeelsLike&amp;language=eng', 'param=Wrong&amp;language=eng') : modes.editedOnlyRain ? rainOnly : modes.dailyFull ? editedDaily : edited);
      else if (query.includes('harmonie')) res.end(modes.harmonieBroken ? '<broken>' : modes.updated ? newHarmonie : harmonie);
      else res.end(query.includes('observations') ? (modes.updated ? newObservation : observation) : waterForecast);
    });
    await new Promise<void>(resolve => mock!.listen(0, '127.0.0.1', resolve));
    const sourcePort = (mock.address() as { port: number }).port;
    const allocate = createNetServer();
    await new Promise<void>(resolve => allocate.listen(0, '127.0.0.1', resolve));
    const appPort = (allocate.address() as { port: number }).port;
    await new Promise<void>((resolve, reject) => allocate.close(err => err ? reject(err) : resolve()));
    const url = `http://127.0.0.1:${appPort}`;
    async function start(cache: string, editedResult = 'success', harmonieResult = 'success', now = '2026-12-07T23:43:00Z', locations?: object) {
      const locationFile = join(dir, 'locations.json');
      if (locations) writeFileSync(locationFile, JSON.stringify(locations));
      child = spawn(binary, [], { cwd: root, env: { ...process.env,
        WEATHER_LISTEN: `127.0.0.1:${appPort}`, WEATHER_SOURCE_URL: `http://127.0.0.1:${sourcePort}/wfs`,
        WEATHER_CACHE_DIR: join(dir, cache), WEATHER_STATIC_DIR: join(root, 'web/dist'), WEATHER_TEST_NOW: now,
        WEATHER_LOCATIONS_FILE: locations ? locationFile : ''
      }, stdio: 'ignore' });
      await expect.poll(async () => {
        try {
          const r = await fetch(`${url}/api/weather/cottage`);
          const data = await r.json();
          return `${data.edited.attempt.result}/${data.harmonie.attempt.result}`;
        } catch { return 'pending'; }
      }, { timeout: 10_000 }).toBe(`${editedResult}/${harmonieResult}`);
      await expect.poll(async () => {
        const r = await fetch(`${url}/api/water-level/hamina`);
        return (await r.json()).observation.attempt.result;
      }, { timeout: 10_000 }).toBe('success');
    }
    async function stop() {
      if (!child) return;
      const running = child;
      child = undefined;
      await new Promise<void>((resolve, reject) => {
        running.once('exit', () => resolve());
        if (!running.kill('SIGTERM')) reject(new Error('Go process did not stop'));
      });
    }
    await run({ url, modes, start, stop, requests, releaseWave: () => { heldWave?.end(wave); heldWave = undefined; } });
  } finally {
    heldWave?.end(wave);
    if (child) {
      const running = child;
      await new Promise<void>(resolve => {
        running.once('exit', () => resolve());
        if (!running.kill('SIGTERM')) resolve();
      });
    }
    if (mock) await new Promise<void>(resolve => mock!.close(() => resolve()));
    rmSync(dir, { recursive: true, force: true });
  }
}

test('asetuksista aallokkoon: paikallinen WFS, eri pisteet ja väärä vastaus', async ({ page }) => {
  await withCottageEnvironment(async ({ url, modes, start, stop, requests }) => {
    await start('wave-empty');
    await page.goto(url);
    await expect(page.getByText('Ulappapistettä ei ole asetettu.')).toBeVisible();
    expect(requests.some(r => r.includes('forecast%3A%3Awam'))).toBe(false);
    await stop();
    const config = {
      cottage: { name: 'Kesämökki', latitude: 60.434318, longitude: 26.687825 },
      offshore: { name: 'Lilla Krokö', latitude: 60.414616, longitude: 26.697395 }
    };
    modes.updated = true;
    const configuredRequestsStart = requests.length;
    await start('wave', 'success', 'success', '2026-12-07T23:43:00Z', config);
    await expect.poll(async () => (await (await fetch(`${url}/api/weather/offshore`)).json()).attempt.result).toBe('success');
    await page.goto(url);
    await expect(page.getByRole('heading', { name: 'Kesämökki' })).toBeVisible();
    const wave = page.getByRole('region', { name: 'Ulapan aallokkoennuste' });
    await expect(wave.getByText(/Lilla Krokö · Ilmatieteen laitoksen WAM/)).toBeVisible();
    await expect(wave.locator('p').filter({ hasText: /1,501 m/ })).toBeVisible();
    const weatherRow = page.getByRole('region', { name: 'Sääennusteen tuntitaulukko' }).locator('tbody tr').first();
    await expect(weatherRow.locator('td').nth(1)).toHaveText('1,68');
    await expect(weatherRow.locator('td').nth(6)).toHaveText('17');
    for (const [source, point] of [['wam', '60.414616,26.697395'], ['edited', '60.434318,26.687825'], ['harmonie', '60.434318,26.687825']]) {
      const request = requests.slice(configuredRequestsStart).map(r => new URL(r, 'http://localhost').searchParams).find(q => q.get('storedquery_id')?.includes(source));
      expect(request?.get('latlon')).toBe(point);
    }
    await stop();
    modes.waveWrongPoint = true;
    await start('wave-wrong', 'success', 'success', '2026-12-07T23:43:00Z', config);
    await expect.poll(async () => (await (await fetch(`${url}/api/weather/offshore`)).json()).attempt.result).toBe('error');
    await page.goto(url);
    await expect(page.getByText(/WAM-ennusteen haussa on häiriö/)).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Kesämökki' })).toBeVisible();
    await expect(page.getByText('35,2 cm', { exact: true })).toBeVisible();
    await stop();
  });
});

test('pisteen pyöristys ja välimuistien eristys uudelleenkäynnistyksissä', async () => {
  await withCottageEnvironment(async ({ url, modes, start, stop, requests }) => {
    const config = (cottage: number, offshore: number, name = 'Lilla Krokö') => ({
      cottage: { latitude: cottage, longitude: 26.687825 },
      offshore: { name, latitude: offshore, longitude: 26.697395 }
    });
    await start('rounded', 'success', 'success', '2026-12-07T23:43:00Z', config(60.4343181, 60.4146161));
    await expect.poll(async () => (await (await fetch(`${url}/api/weather/offshore`)).json()).attempt.result).toBe('success');
    const previousWave = await (await fetch(`${url}/api/weather/offshore`)).json();
    const previousCottage = await (await fetch(`${url}/api/weather/cottage`)).json();
    expect(previousCottage.edited.points.length).toBeGreaterThan(0);
    expect(previousCottage.harmonie.points.length).toBeGreaterThan(0);
    await stop();
    modes.editedBroken = true;
    modes.harmonieBroken = true;
    modes.waveWrongPoint = true;
    await start('rounded', 'error', 'error', '2026-12-07T23:43:00Z', config(60.4343182, 60.4146162, 'Uusi nimi'));
    await expect.poll(async () => (await (await fetch(`${url}/api/weather/offshore`)).json()).attempt.result).toBe('error');
    const sameWave = await (await fetch(`${url}/api/weather/offshore`)).json();
    const sameCottage = await (await fetch(`${url}/api/weather/cottage`)).json();
    expect(sameWave.requested.latitude).toBe(60.414616);
    expect(sameWave.requested.name).toBe('Uusi nimi');
    expect(sameWave.metadata).toEqual(previousWave.metadata);
    expect(sameWave.points).toEqual(previousWave.points);
    expect(sameCottage.requested.latitude).toBe(60.434318);
    expect(sameCottage.edited.metadata).toEqual(previousCottage.edited.metadata);
    expect(sameCottage.harmonie.metadata).toEqual(previousCottage.harmonie.metadata);
    expect(sameCottage.edited.points).toEqual(previousCottage.edited.points);
    expect(sameCottage.harmonie.points).toEqual(previousCottage.harmonie.points);
    await stop();
    await start('rounded', 'error', 'error', '2026-12-07T23:43:00Z', config(60.4343189, 60.4146162));
    await expect.poll(async () => (await (await fetch(`${url}/api/weather/offshore`)).json()).attempt.result).toBe('error');
    const changedCottage = await (await fetch(`${url}/api/weather/cottage`)).json();
    const keptWave = await (await fetch(`${url}/api/weather/offshore`)).json();
    expect(changedCottage.requested.latitude).toBe(60.434319);
    expect(changedCottage.edited.metadata).toBeNull();
    expect(changedCottage.harmonie.metadata).toBeNull();
    expect(keptWave.points).toEqual(previousWave.points);
    await stop();
    await start('rounded', 'error', 'error', '2026-12-07T23:43:00Z', config(60.4343182, 60.4146169));
    await expect.poll(async () => (await (await fetch(`${url}/api/weather/offshore`)).json()).attempt.result).toBe('error');
    const changedWave = await (await fetch(`${url}/api/weather/offshore`)).json();
    const keptCottage = await (await fetch(`${url}/api/weather/cottage`)).json();
    expect(changedWave.requested.latitude).toBe(60.414617);
    expect(changedWave.metadata).toBeNull();
    expect(keptCottage.edited.metadata).toEqual(previousCottage.edited.metadata);
    expect(keptCottage.harmonie.metadata).toEqual(previousCottage.harmonie.metadata);
    const queries = requests.map(r => new URL(r, 'http://localhost').searchParams);
    for (const source of ['edited', 'harmonie']) {
      expect(queries.some(q => q.get('storedquery_id')?.includes(source) && q.get('latlon') === '60.434318,26.687825')).toBe(true);
      expect(queries.some(q => q.get('storedquery_id')?.includes(source) && q.get('latlon') === '60.434319,26.687825')).toBe(true);
    }
    for (const latitude of ['60.414616', '60.414617']) {
      expect(queries.some(q => q.get('storedquery_id')?.includes('wam') && q.get('latlon') === `${latitude},26.697395`)).toBe(true);
    }
    await stop();
  });
});

test('hidas WAM ei pysäytä muita hakuja eikä selain käynnistä hakuja', async ({ browser }) => {
  await withCottageEnvironment(async ({ url, modes, start, stop, requests, releaseWave }) => {
    const config = { offshore: { name: 'Lilla Krokö', latitude: 60.414616, longitude: 26.697395 } };
    modes.holdWave = true;
    await start('slow-wave', 'success', 'success', '2026-12-07T23:43:00Z', config);
    await expect.poll(() => requests.filter(r => r.includes('forecast%3A%3Awam')).length).toBe(1);
    const a = await browser.newPage();
    const b = await browser.newPage();
    try {
      await Promise.all([a.goto(url), b.goto(url)]);
      await expect(a.getByRole('heading', { name: 'Mökkisää' })).toBeVisible();
      const water = await (await fetch(`${url}/api/water-level/hamina`)).json();
      const cottage = await (await fetch(`${url}/api/weather/cottage`)).json();
      expect(water.observation.attempt.result).toBe('success');
      expect(cottage.edited.attempt.result).toBe('success');
      expect(cottage.harmonie.attempt.result).toBe('success');
      expect(requests.filter(r => r.includes('forecast%3A%3Awam'))).toHaveLength(1);
      releaseWave();
      await expect.poll(async () => (await (await fetch(`${url}/api/weather/offshore`)).json()).attempt.result).toBe('success');
      await Promise.all([a.reload(), b.reload()]);
      expect(requests.filter(r => r.includes('forecast%3A%3Awam'))).toHaveLength(1);
    } finally {
      releaseWave();
      await a.close();
      await b.close();
    }
    await stop();
  });
});

test('mökkisää: täysi vuorokausisade säilyy Edited-häiriössä muiden lähteiden päivittyessä', async ({ page }) => {
  await withCottageEnvironment(async ({ url, modes, start, stop }) => {
    modes.dailyFull = true;
    await start('daily');
    let state = await (await fetch(`${url}/api/weather/cottage`)).json();
    expect(state.edited.dailyPrecipitation).toEqual([{ date: '2026-12-09', amount: 3 }]);
    await page.goto(url);
    await page.getByLabel('HARMONIE', { exact: true }).check();
    const initialRows = page.getByRole('region', { name: 'Sääennusteen tuntitaulukko' }).locator('tbody tr');
    await expect(initialRows.first().locator('td').nth(3)).toHaveText('4,33');
    await expect(page.getByText('32,1 cm', { exact: true })).toBeVisible();
    await expect(page.getByText('2026-12-09: 3 mm')).toBeVisible();
    await stop();
    modes.editedBroken = true;
    modes.updated = true;
    await start('daily', 'error', 'success', '2026-12-07T23:50:00Z');
    state = await (await fetch(`${url}/api/weather/cottage`)).json();
    expect(state.edited.dailyPrecipitation).toEqual([{ date: '2026-12-09', amount: 3 }]);
    expect(state.edited.fetchError).toBe(true);
    await page.goto(url);
    await page.getByLabel('HARMONIE', { exact: true }).check();
    await expect(page.getByText('2026-12-09: 3 mm')).toBeVisible();
    await expect(page.getByText(/Edited-ennusteen haussa on häiriö/)).toBeVisible();
    const rows = page.getByRole('region', { name: 'Sääennusteen tuntitaulukko' }).locator('tbody tr');
    await expect(rows.first().locator('td').nth(3)).toHaveText('17');
    await expect(rows.nth(2).locator('td').last()).toContainText('0,3 mm');
    await expect(page.getByText('35,2 cm', { exact: true })).toBeVisible();
    await page.getByLabel('Edited', { exact: true }).check();
    await expect(rows.first().locator('td').nth(3)).toHaveText('3,2');
  });
});

test('mökkisää: tuntisade, aukko ja tuulilähteet näkyvät koko ketjussa', async ({ page }) => {
  await withCottageEnvironment(async ({ url, start }) => {
    await start('full');
    await page.setViewportSize({ width: 360, height: 768 });
    await page.goto(url);
    const region = page.getByRole('region', { name: 'Sääennusteen tuntitaulukko' });
    await expect(region).toBeVisible();
    await expect(region.getByRole('columnheader', { name: 'Tuntuu kuin (°C)' })).toBeVisible();
    await expect(region.locator('tbody tr')).toHaveCount(48);
    await expect(region.locator('tbody tr').nth(1).locator('td').last()).toContainText('8.12. klo 02.00 UTC+2 – 8.12. klo 03.00 UTC+2: 0 mm');
    await expect(region.locator('tbody tr').nth(2).locator('td').last()).toContainText('8.12. klo 03.00 UTC+2 – 8.12. klo 04.00 UTC+2: 0,3 mm');
    await expect(region.locator('tbody tr').nth(3).locator('td').last()).toHaveText('Puuttuu');
    await expect(region.getByRole('columnheader', { name: /Edited Keskituuli/ })).toBeVisible();
    await expect(region.getByRole('columnheader', { name: /HARMONIE Keskituuli/ })).toBeAttached();
    await expect(page.getByText('Ilmatieteen laitoksen avoin data', { exact: false }).last()).toContainText('HARMONIE');
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    await expect(page.getByText('32,1 cm', { exact: true })).toBeVisible();
    await expect(page.locator('p').filter({ hasText: /Edited: Tuore/ })).toContainText('Viiteaika: 8.12. klo 00.40 UTC+2');
    await expect(page.locator('p').filter({ hasText: /HARMONIE: Vanhentunut/ })).toContainText('Viiteaika: 7.12. klo 12.00 UTC+2');
    await expect(page.getByText(/Edited Tuntuu kuin: viimeinen arvo 8.12. klo 03.00 UTC\+2/)).toBeVisible();
    for (const choice of ['Molemmat', 'Edited', 'HARMONIE']) {
      await page.getByLabel(choice, { exact: true }).check();
      const rows = region.locator('tbody tr');
      await expect(rows.nth(0).locator('th')).toContainText('8.12. klo 02.00');
      await expect(rows.nth(0).locator('td').nth(1)).toHaveText('1,68');
      await expect(rows.nth(0).locator('td').nth(2)).toHaveText('−6,25');
      await expect(rows.nth(1).locator('td').nth(1)).toHaveText('1,14');
      await expect(rows.nth(1).locator('td').nth(2)).toHaveText('0');
      await expect(rows.nth(2).locator('td').nth(1)).toHaveText('0,97');
      await expect(rows.nth(2).locator('td').nth(2)).toHaveText('Puuttuu');
      await expect(region.getByRole('columnheader', { name: /Edited Keskituuli/ })).toHaveCount(choice === 'HARMONIE' ? 0 : 1);
      await expect(region.getByRole('columnheader', { name: /HARMONIE Keskituuli/ })).toHaveCount(choice === 'Edited' ? 0 : 1);
      if (choice !== 'HARMONIE') {
        await expect(rows.nth(0).locator('td').nth(3)).toHaveText('3,2');
        await expect(rows.nth(0).locator('td').nth(4)).toHaveText('7,7');
        await expect(rows.nth(0).locator('td').nth(5)).toHaveText('276');
      }
      if (choice !== 'Edited') {
        const windColumn = choice === 'Molemmat' ? 6 : 3;
        await expect(rows.nth(0).locator('td').nth(windColumn)).toHaveText('4,33');
        await expect(rows.nth(0).locator('td').nth(windColumn + 1)).toHaveText('9,3');
        await expect(rows.nth(0).locator('td').nth(windColumn + 2)).toHaveText('287');
        await expect(rows.nth(3).locator('td').nth(2)).toHaveText('Puuttuu');
        await expect(rows.nth(3).locator('td').nth(windColumn)).toHaveText('4,03');
      }
    }
  });
});

for (const failure of ['fetch', 'rain-only', 'feels-like-reference'] as const) {
  test(`mökkisää: ${failure} säilyttää Edited-välimuistin ja muut lähteet päivittyvät`, async ({ page }) => {
    await withCottageEnvironment(async ({ url, modes, start, stop }) => {
      await start('full');
      await stop();
      modes.editedBroken = failure === 'fetch';
      modes.editedOnlyRain = failure === 'rain-only';
      modes.editedBadFeelsLike = failure === 'feels-like-reference';
      modes.updated = true;
      await start('full', 'error', 'success', '2026-12-07T23:50:00Z');
      const state = await (await fetch(`${url}/api/weather/cottage`)).json();
      expect(state.edited.fetchError).toBe(true);
      expect(state.edited.attempt.result).toBe('error');
      expect(state.edited.attempt.lastAttemptAt).toBe('2026-12-07T23:50:00Z');
      expect(state.edited.metadata.analysisTime).toBe('2026-12-07T22:40:00Z');
      expect(state.edited.metadata.resultTime).toBe('2026-12-07T22:44:42Z');
      expect(state.edited.metadata.fetchedAt).toBe('2026-12-07T23:43:00Z');
      expect(state.edited.status).toBe('fresh');
      expect(state.edited.coverage.precipitation).toBe('2026-12-08T02:00:00Z');
      expect(state.edited.coverage.feelsLike).toBe('2026-12-08T01:00:00Z');
      expect(state.edited.points[0].feelsLike).toBe(-6.25);
      await page.goto(url);
      const region = page.getByRole('region', { name: 'Sääennusteen tuntitaulukko' });
      await expect(page.getByText(/Edited-ennusteen haussa on häiriö/)).toBeVisible();
      await expect(page.locator('p').filter({ hasText: /Edited: Tuore/ })).toContainText('Viiteaika: 8.12. klo 00.40 UTC+2');
      await expect(page.getByText(/Edited Tuntisade: viimeinen arvo 8.12. klo 04.00 UTC\+2/)).toBeVisible();
      await expect(page.getByText(/Edited Tuntuu kuin: viimeinen arvo 8.12. klo 03.00 UTC\+2/)).toBeVisible();
      await expect(region.locator('tbody tr').first().locator('td').nth(2)).toHaveText('−6,25');
      await expect(region.locator('tbody tr').first().locator('td').nth(1)).toHaveText('1,68');
      await expect(region.locator('tbody tr').first().locator('td').first()).toHaveText('Heikkoja sadekuuroja');
      await expect(region.locator('tbody tr').nth(2).locator('td').last()).toContainText('0,3 mm');
      await expect(region.locator('tbody tr').first().locator('td').nth(6)).toHaveText('17');
      await expect(page.getByText('35,2 cm', { exact: true })).toBeVisible();
    });
  });
}

test('mökkisää: Editedin häiriö tyhjällä välimuistilla ei estä muita lähteitä', async ({ page }) => {
  await withCottageEnvironment(async ({ url, modes, start }) => {
    modes.editedBroken = true;
    await start('empty-edited', 'error', 'success');
    await page.goto(url);
    const region = page.getByRole('region', { name: 'Sääennusteen tuntitaulukko' });
    await expect(page.getByText(/Edited-ennusteen haussa on häiriö/)).toBeVisible();
    await expect(region.locator('tbody tr').first()).toContainText('Puuttuu');
    await expect(region.locator('tbody tr').first().locator('td').nth(6)).not.toHaveText('Puuttuu');
    await expect(region.locator('tbody tr')).toHaveCount(48);
    await expect(page.getByText('32,1 cm', { exact: true })).toBeVisible();
  });
});

test('mökkisää: HARMONIEn häiriö tyhjällä välimuistilla ei estä Editediä', async ({ page }) => {
  await withCottageEnvironment(async ({ url, modes, start }) => {
    modes.harmonieBroken = true;
    await start('empty-harmonie', 'success', 'error');
    await page.goto(url);
    const region = page.getByRole('region', { name: 'Sääennusteen tuntitaulukko' });
    await expect(page.getByText(/HARMONIE-ennusteen haussa on häiriö/)).toBeVisible();
    await expect(region.locator('tbody tr').first().locator('img')).toBeVisible();
    await expect(page.getByText('32,1 cm', { exact: true })).toBeVisible();
  });
});

test('mökkisää: molempien lähteiden häiriö säilyttää välimuistin', async ({ page }) => {
  await withCottageEnvironment(async ({ url, modes, start, stop }) => {
    await start('full');
    await stop();
    modes.editedBroken = true;
    modes.harmonieBroken = true;
    await start('full', 'error', 'error');
    await page.goto(url);
    const region = page.getByRole('region', { name: 'Sääennusteen tuntitaulukko' });
    await expect(region.locator('tbody tr').first().locator('img')).toBeVisible();
    await expect(page.getByText(/Edited-ennusteen haussa on häiriö/)).toBeVisible();
    await expect(page.getByText(/HARMONIE-ennusteen haussa on häiriö/)).toBeVisible();
    await expect(page.getByText('32,1 cm', { exact: true })).toBeVisible();
  });
});
