import { test, expect } from '@playwright/test';
import { spawn, execFileSync, type ChildProcess } from 'node:child_process';
import { createServer, type Server } from 'node:http';
import { createServer as createNetServer } from 'node:net';
import { mkdtempSync, readFileSync, rmSync } from 'node:fs';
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
  editedOnlyRain: boolean;
  harmonieBroken: boolean;
  updated: boolean;
};

type CottageEnvironment = {
  url: string;
  modes: CottageModes;
  start: (cache: string, editedResult?: string, harmonieResult?: string, now?: string) => Promise<void>;
  stop: () => Promise<void>;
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
    .replace(/(<gml:doubleOrNilReasonTupleList>)([\s\S]*?)(<\/gml:doubleOrNilReasonTupleList>)/, (_, start: string, values: string, end: string) => {
      const rows = values.trim().split('\n').map((row, i) => {
        if (i === missingHourAt03UTC) return 'NaN NaN NaN NaN NaN NaN';
        return `${row.trim()} ${i === zeroRainAt01UTC ? '0' : i === positiveRainAt02UTC ? '0.3' : 'NaN'}`;
      });
      return `${start}\n${rows.join('\n')}\n${end}`;
    });
  const harmonie = readFileSync(join(root, 'internal/fmi/testdata/harmonie.xml'), 'utf8');
  const observation = readFileSync(join(root, 'docs/feasibility/evidence/hamina-observation.xml'));
  const waterForecast = readFileSync(join(root, 'docs/feasibility/evidence/hamina-forecast.xml'));
  const rainOnly = edited.replace(/(<gml:doubleOrNilReasonTupleList>)([\s\S]*?)(<\/gml:doubleOrNilReasonTupleList>)/, (_, start: string, values: string, end: string) =>
    `${start}\n${values.trim().split('\n').map(row => `NaN NaN NaN NaN NaN ${row.trim().split(/\s+/).at(-1)}`).join('\n')}\n${end}`);
  const newObservation = observation.toString('utf8')
    .replaceAll('2026-11-16T17:', '2026-12-07T22:')
    .replaceAll('2026-11-16T18:', '2026-12-07T23:')
    .replace('<wml2:value>321.0</wml2:value>', '<wml2:value>352.0</wml2:value>');
  const newHarmonie = harmonie.replace('4.33 287.0 9.3', '17.0 287.0 9.3');
  let child: ChildProcess | undefined;
  let mock: Server | undefined;
  const modes: CottageModes = { editedBroken: false, editedOnlyRain: false, harmonieBroken: false, updated: false };
  try {
    execFileSync('go', ['build', '-o', binary, './cmd/weather-station'], { cwd: root });
    mock = createServer((req, res) => {
      const query = new URL(req.url!, 'http://localhost').searchParams.get('storedquery_id') ?? '';
      if (query.includes('edited')) res.end(modes.editedBroken ? '<broken>' : modes.editedOnlyRain ? rainOnly : edited);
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
    async function start(cache: string, editedResult = 'success', harmonieResult = 'success', now = '2026-12-07T23:43:00Z') {
      child = spawn(binary, [], { cwd: root, env: { ...process.env,
        WEATHER_LISTEN: `127.0.0.1:${appPort}`, WEATHER_SOURCE_URL: `http://127.0.0.1:${sourcePort}/wfs`,
        WEATHER_CACHE_DIR: join(dir, cache), WEATHER_STATIC_DIR: join(root, 'web/dist'), WEATHER_TEST_NOW: now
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
    await run({ url, modes, start, stop });
  } finally {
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

test('mökkisää: tuntisade, aukko ja tuulilähteet näkyvät koko ketjussa', async ({ page }) => {
  await withCottageEnvironment(async ({ url, start }) => {
    await start('full');
    await page.setViewportSize({ width: 360, height: 768 });
    await page.goto(url);
    const region = page.getByRole('region', { name: 'Sääennusteen tuntitaulukko' });
    await expect(region).toBeVisible();
    await expect(region.locator('tbody tr')).toHaveCount(48);
    await expect(region.locator('tbody tr').nth(1).locator('td').last()).toContainText('8.12. klo 02.00 UTC+2 – 8.12. klo 03.00 UTC+2: 0 mm');
    await expect(region.locator('tbody tr').nth(2).locator('td').last()).toContainText('8.12. klo 03.00 UTC+2 – 8.12. klo 04.00 UTC+2: 0,3 mm');
    await expect(region.locator('tbody tr').nth(3).locator('td').last()).toHaveText('Puuttuu');
    await expect(region.getByRole('columnheader', { name: /Edited Keskituuli/ })).toBeVisible();
    await expect(region.getByRole('columnheader', { name: /HARMONIE Keskituuli/ })).toBeAttached();
    await expect(page.getByText('Ilmatieteen laitoksen avoin data', { exact: false }).last()).toContainText('HARMONIE');
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    await expect(page.getByText('32,1 cm', { exact: true })).toBeVisible();
  });
});

for (const failure of ['fetch', 'rain-only'] as const) {
  test(`mökkisää: ${failure} säilyttää Edited-välimuistin ja muut lähteet päivittyvät`, async ({ page }) => {
    await withCottageEnvironment(async ({ url, modes, start, stop }) => {
      await start('full');
      await stop();
      modes.editedBroken = failure === 'fetch';
      modes.editedOnlyRain = failure === 'rain-only';
      modes.updated = true;
      await start('full', 'error', 'success', '2026-12-07T23:50:00Z');
      const state = await (await fetch(`${url}/api/weather/cottage`)).json();
      expect(state.edited.fetchError).toBe(true);
      expect(state.edited.attempt.result).toBe('error');
      expect(state.edited.metadata.analysisTime).toBe('2026-12-07T22:40:00Z');
      expect(state.edited.metadata.fetchedAt).toBe('2026-12-07T23:43:00Z');
      expect(state.edited.coverage.precipitation).toBe('2026-12-08T02:00:00Z');
      await page.goto(url);
      const region = page.getByRole('region', { name: 'Sääennusteen tuntitaulukko' });
      await expect(page.getByText(/Edited-ennusteen haussa on häiriö/)).toBeVisible();
      await expect(page.locator('p').filter({ hasText: /Edited: Tuore/ })).toContainText('Viiteaika: 8.12. klo 00.40 UTC+2');
      await expect(page.getByText(/Edited Tuntisade: viimeinen arvo 8.12. klo 04.00 UTC\+2/)).toBeVisible();
      await expect(region.locator('tbody tr').nth(2).locator('td').last()).toContainText('0,3 mm');
      await expect(region.locator('tbody tr').first().locator('td').nth(5)).toHaveText('17');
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
    await expect(region.locator('tbody tr').first().locator('td').nth(5)).not.toHaveText('Puuttuu');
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
