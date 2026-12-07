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

test('mökkisää: tallenne ja osittainen lyhyt ennuste lähteestä näkymään', async ({ page }) => {
  test.setTimeout(120_000);
  const root = resolve('..');
  const dir = mkdtempSync(join(process.env.WEATHER_E2E_TMPDIR ?? tmpdir(), 'cottage-e2e-'));
  const binary = join(dir, 'weather-station');
  const sample = readFileSync(join(root, 'docs/feasibility/evidence/weather-wind/cottage.xml'), 'utf8');
  const observation = readFileSync(join(root, 'docs/feasibility/evidence/hamina-observation.xml'));
  const waterForecast = readFileSync(join(root, 'docs/feasibility/evidence/hamina-forecast.xml'));
  let child: ChildProcess | undefined;
  let mock: Server | undefined;
  let current = sample;
  try {
    execFileSync('go', ['build', '-o', binary, './cmd/weather-station'], { cwd: root });
    mock = createServer((req, res) => {
      const query = new URL(req.url!, 'http://localhost').searchParams.get('storedquery_id') ?? '';
      if (query.includes('harmonie')) res.end(current);
      else res.end(query.includes('observations') ? observation : waterForecast);
    });
    await new Promise<void>(resolve => mock!.listen(0, '127.0.0.1', resolve));
    const sourcePort = (mock.address() as { port: number }).port;
    const allocate = createNetServer();
    await new Promise<void>(resolve => allocate.listen(0, '127.0.0.1', resolve));
    const appPort = (allocate.address() as { port: number }).port;
    await new Promise<void>((resolve, reject) => allocate.close(err => err ? reject(err) : resolve()));
    const url = `http://127.0.0.1:${appPort}`;
    async function start(cache: string, result = 'success') {
      child = spawn(binary, [], { cwd: root, env: { ...process.env,
        WEATHER_LISTEN: `127.0.0.1:${appPort}`, WEATHER_SOURCE_URL: `http://127.0.0.1:${sourcePort}/wfs`,
        WEATHER_CACHE_DIR: join(dir, cache), WEATHER_STATIC_DIR: join(root, 'web/dist'), WEATHER_TEST_NOW: '2026-11-17T18:06:00Z'
      }, stdio: 'ignore' });
      await expect.poll(async () => {
        try {
          const r = await fetch(`${url}/api/weather/cottage`);
          return (await r.json()).attempt.result;
        } catch { return 'pending'; }
      }, { timeout: 10_000 }).toBe(result);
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
    await start('full');
    await page.goto(url);
    const region = page.getByRole('region', { name: 'Sääennusteen tuntitaulukko' });
    await expect(region).toBeVisible();
    await expect(region.locator('tbody tr')).toHaveCount(48);
    await expect(region.locator('tbody tr').first()).toContainText('6,37');
    await expect(region.locator('tbody tr').first()).toContainText('Vesisadetta');
    const icon = region.locator('tbody tr').first().locator('img');
    await expect(icon).toHaveAttribute('src', '/weather-symbols/32.svg');
    await expect.poll(() => icon.evaluate((img: HTMLImageElement) => img.complete && img.naturalWidth > 0)).toBe(true);
    await expect(page.getByText('32,1 cm', { exact: true })).toBeVisible();
    await stop();

    current = sample.replace(
      /(<gmlcov:positions>)([\s\S]*?)(<\/gmlcov:positions>)/,
      (_, open: string, content: string, close: string) => open + content.trim().split('\n').slice(0, 3).join('\n') + close
    ).replace(
      /(<gml:doubleOrNilReasonTupleList>)([\s\S]*?)(<\/gml:doubleOrNilReasonTupleList>)/,
      (_, open: string, content: string, close: string) => open + content.trim().split('\n').slice(0, 3).join('\n').replace('4.7 6.37 12.2', '4.7 6.37 NaN') + close
    );
    await start('partial');
    await page.goto(url);
    await expect(region.locator('tbody tr')).toHaveCount(2);
    await expect(region.locator('tbody tr').first()).toContainText('Puuttuu');
    await expect(page.getByText(/Puuska: viimeinen arvo.*alle 48 h/)).toBeVisible();
    await stop();

    current = sample.replace(/^.*<swe:field name="WeatherSymbol3".*\n/m, '').replace(
      /(<gml:doubleOrNilReasonTupleList>)([\s\S]*?)(<\/gml:doubleOrNilReasonTupleList>)/,
      (_, open: string, content: string, close: string) => open + content.split('\n').map((line: string) => {
        const values = line.trim().split(/\s+/);
        return values.length === 6 ? [...values.slice(0, 4), values[5]].join(' ') : line;
      }).join('\n') + close
    );
    await start('missing-symbol');
    await page.goto(url);
    await expect(region.locator('tbody tr').first().locator('td').first()).toHaveText('Puuttuu');
    await expect(region.locator('tbody tr').first()).toContainText('6,37');
    await expect(page.getByText('32,1 cm', { exact: true })).toBeVisible();
    await stop();

    current = '<broken>';
    await start('full', 'error');
    await page.goto(url);
    await expect(region.locator('tbody tr').first()).toContainText('Vesisadetta');
    await expect(page.getByText(/Sääennusteen haussa on häiriö/)).toBeVisible();
    await expect(page.getByText('32,1 cm', { exact: true })).toBeVisible();
    await stop();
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
});
