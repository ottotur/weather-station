import { expect, test } from '@playwright/test';

const forecast = {
  serverTime: '2026-10-24T23:59:00Z',
  requested: { latitude: 60.434318, longitude: 26.687825 },
  status: 'fresh',
  fetchError: false,
  fetchErrorAt: '2026-10-25T02:00:00Z',
  attempt: { result: 'success', errorCode: null },
  metadata: { analysisTime: '2026-10-24T21:00:00Z', resultTime: '2026-10-24T23:00:00Z', fetchedAt: '2026-10-25T00:00:00Z' },
  coverage: {
    temperature: '2026-10-25T01:00:00Z', windSpeed: '2026-10-25T01:00:00Z',
    windGust: '2026-10-25T00:00:00Z', windDirection: '2026-10-25T01:00:00Z'
  },
  points: [
    { time: '2026-10-25T00:00:00Z', temperature: 5, windSpeed: 6.9, windGust: 12.7, windDirection: 180 },
    { time: '2026-10-25T01:00:00Z', temperature: 4.7, windSpeed: 0, windGust: null, windDirection: 0 }
  ]
};

test('säätaulukko, suunta, kattavuus ja kesäaikasiirtymä mobiilissa', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 768 });
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: forecast }));
  await page.goto('/');
  const section = page.locator('section').filter({ has: page.getByRole('heading', { name: 'Testimökin sää- ja tuuliennuste' }) });
  await expect(section.getByText('Testipiste 60.434318, 26.687825 · säämallin ennuste')).toBeVisible();
  await expect(section.getByText('180 etelästä')).toBeVisible();
  await expect(section.getByText('Puuttuu', { exact: true })).toBeVisible();
  await expect(section.getByText(/Puuska: viimeinen arvo.*alle 48 h/)).toBeVisible();
  await expect(section.getByText(/HARMONIE/)).toBeVisible();
  await expect(section.getByText(/tyyni/i)).toHaveCount(0);
  const rows = section.locator('tbody tr');
  await expect(rows.nth(0)).toContainText('UTC+3');
  await expect(rows.nth(1)).toContainText('UTC+2');
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await expect(section.getByRole('region', { name: 'Sääennusteen tuntitaulukko' })).toHaveAttribute('tabindex', '0');
});

test('puute, vanhentuminen, hakuhäiriö ja yhteyskatko', async ({ page }) => {
  let disconnected = false;
  await page.clock.install();
  await page.route('**/api/weather/cottage', route => disconnected
    ? route.abort()
    : route.fulfill({ json: { ...forecast, status: 'stale', fetchError: true } }));
  await page.goto('/');
  const section = page.locator('section').filter({ has: page.getByRole('heading', { name: 'Testimökin sää- ja tuuliennuste' }) });
  await expect(section.getByText('Vanhentunut')).toBeVisible();
  await expect(section.getByText(/haussa on häiriö/)).toBeVisible();
  disconnected = true;
  await page.clock.fastForward('01:01');
  await expect(section.getByText(/tuoreutta ei voi varmistaa/)).toBeVisible();
  await expect(section.getByText('180 etelästä')).toHaveCount(0);
});

test('tyhjä ennuste', async ({ page }) => {
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: {
    ...forecast, status: 'missing', metadata: null, points: [],
    coverage: { temperature: null, windSpeed: null, windGust: null, windDirection: null }
  } }));
  await page.goto('/');
  await expect(page.getByText('Voimassa olevia sääennustearvoja ei ole saatavilla.')).toBeVisible();
});

test('lataustila ennen vastausta', async ({ page }) => {
  let release!: () => void;
  const wait = new Promise<void>(resolve => { release = resolve; });
  await page.route('**/api/weather/cottage', async route => {
    await wait;
    await route.fulfill({ json: forecast });
  });
  await page.goto('/');
  await expect(page.getByText('Ladataan sääennustetta…')).toBeVisible();
  release();
  await expect(page.getByText('180 etelästä')).toBeVisible();
});

test('yhteyskatkossa menneet ennusteet poistuvat ja kattavuus päivittyy', async ({ page }) => {
  let disconnected = false;
  await page.clock.install({ time: new Date(forecast.serverTime) });
  await page.route('**/api/weather/cottage', route => disconnected ? route.abort() : route.fulfill({ json: forecast }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Testimökin sää- ja tuuliennuste' });
  await expect(section.getByText('180 etelästä')).toBeVisible();
  disconnected = true;
  await page.clock.fastForward('01:01:00');
  await expect(section.getByText(/tuoreutta ei voi varmistaa/)).toBeVisible();
  await expect(section.locator('tbody tr')).toHaveCount(0);
  await expect(section.getByText('Puuska: ei tulevia arvoja')).toBeVisible();
});

test('tuoreusraja ylittyy ennen seuraavaa palvelinpäivitystä', async ({ page }) => {
  const initial = new Date('2026-10-24T23:59:00Z');
  await page.clock.install({ time: initial });
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: {
    ...forecast, serverTime: initial.toISOString(),
    metadata: { ...forecast.metadata, analysisTime: new Date(initial.getTime() - 12 * 3_600_000 + 3000).toISOString() }
  } }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Testimökin sää- ja tuuliennuste' });
  await expect(section.getByText('Tuore', { exact: true })).toBeVisible();
  await page.clock.fastForward('00:03');
  await expect(section.getByText('Tuore', { exact: true })).toBeVisible();
  await page.clock.fastForward('00:01');
  await expect(section.getByText('Vanhentunut', { exact: true })).toBeVisible();
});

test('tyhjän käynnistyksen hakuhäiriön raja ylittyy ilman uutta vastausta', async ({ page }) => {
  const initial = new Date('2026-10-24T23:59:00Z');
  await page.clock.install({ time: initial });
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: {
    ...forecast, serverTime: initial.toISOString(), status: 'missing', fetchError: false,
    fetchErrorAt: new Date(initial.getTime() + 3000).toISOString(),
    attempt: { result: 'pending', errorCode: null }, metadata: null, points: [],
    coverage: { temperature: null, windSpeed: null, windGust: null, windDirection: null }
  } }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Testimökin sää- ja tuuliennuste' });
  await expect(section.getByText(/haussa on häiriö/)).toHaveCount(0);
  await page.clock.fastForward('00:02');
  await expect(section.getByText(/haussa on häiriö/)).toHaveCount(0);
  await page.clock.fastForward('00:01');
  await expect(section.getByText(/haussa on häiriö/)).toBeVisible();
});

test('tuulisuureiden tilastojaksot selitetään', async ({ page }) => {
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: forecast }));
  await page.goto('/');
  await expect(page.getByText(/Keskituuli ja suunta ovat tunnin keskiarvoja/)).toBeVisible();
  await expect(page.getByText(/tunnin suurin kolmen sekunnin keskituuli/)).toBeVisible();
});
