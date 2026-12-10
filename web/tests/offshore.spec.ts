import { expect, test } from '@playwright/test';

const initial = {
  schemaVersion: 1,
  serverTime: '2026-10-25T00:05:00Z',
  requested: { name: 'Lilla Krokö', latitude: 60.414616, longitude: 26.697395 },
  status: 'fresh',
  fetchError: false,
  metadata: { analysisTime: '2026-10-24T18:00:00Z', resultTime: '2026-10-24T20:00:00Z', fetchedAt: '2026-10-25T00:00:00Z' },
  points: [
    { time: '2026-10-25T00:00:00Z', height: 1.53, direction: 180 },
    { time: '2026-10-25T01:00:00Z', height: 0, direction: 0 },
    { time: '2026-10-25T02:00:00Z', height: 0.9, direction: null }
  ]
};

test('aallokon nykyhetki, osittaiset arvot ja toistuva paikallistunti', async ({ page }) => {
  await page.route('**/api/weather/offshore', route => route.fulfill({ json: initial }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Ulapan aallokkoennuste' });
  await expect(section.getByText('Lilla Krokö · Ilmatieteen laitoksen WAM-ennuste')).toBeVisible();
  await expect(section.getByText(/1,53 m · 180° etelästä/)).toBeVisible();
  await expect(section.getByText(/Mallin viiteaika/)).toContainText('24.10. klo 21.00 UTC+3');
  await expect(section.getByText(/Mallin viiteaika/)).toContainText('Haettu 25.10. klo 03.00 UTC+3');
  await section.getByText('Aallokko tunneittain').click();
  const rows = section.locator('tbody tr');
  await expect(rows.nth(0)).toContainText('UTC+3');
  await expect(rows.nth(1)).toContainText('UTC+2');
  await expect(rows.nth(1)).toContainText('0° pohjoisesta');
  await expect(rows.nth(2)).toContainText('Puuttuu');
});

test('klo 21.05 Suomen aikaa näyttää klo 21 ennusteen', async ({ page }) => {
  await page.route('**/api/weather/offshore', route => route.fulfill({ json: {
    ...initial,
    serverTime: '2026-12-10T19:05:00Z',
    metadata: { ...initial.metadata, analysisTime: '2026-12-10T12:00:00Z' },
    points: [
      { time: '2026-12-10T19:00:00Z', height: 1.53, direction: 180 },
      { time: '2026-12-10T20:00:00Z', height: 0.9, direction: 0 }
    ]
  } }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Ulapan aallokkoennuste' });
  await expect(section.getByText('10.12. klo 21.00 UTC+2: 1,53 m · 180° etelästä')).toBeVisible();
});

test('avoin sivu päivittyy ja erottaa WAM-häiriön yhteyskatkosta', async ({ page }) => {
  await page.clock.install({ time: new Date(initial.serverTime) });
  let mode: 'ok' | 'failed' | 'recovered' | 'offline' = 'ok';
  await page.route('**/api/weather/offshore', route => {
    if (mode === 'offline') return route.abort();
    const updated = mode === 'recovered'
      ? { ...initial, metadata: { analysisTime: '2026-10-25T00:00:00Z', resultTime: '2026-10-25T00:01:00Z', fetchedAt: '2026-10-25T00:02:00Z' }, points: [{ ...initial.points[0], height: 2.1, direction: 0 }] }
      : initial;
    return route.fulfill({ json: { ...updated, fetchError: mode === 'failed' } });
  });
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Ulapan aallokkoennuste' });
  await expect(section.getByText(/1,53 m · 180° etelästä/)).toBeVisible();
  mode = 'failed';
  await page.clock.fastForward('01:00');
  await expect(section.getByText(/WAM-ennusteen haussa on häiriö/)).toBeVisible();
  await expect(section.getByText(/1,53 m · 180° etelästä/)).toBeVisible();
  await expect(section.getByText(/Mallin viiteaika/)).toContainText('24.10. klo 21.00 UTC+3');
  await expect(section.getByText(/Mallin viiteaika/)).toContainText('Tulosaika 24.10. klo 23.00 UTC+3');
  mode = 'recovered';
  await page.clock.fastForward('01:00');
  await expect(section.getByText(/2,1 m · 0° pohjoisesta/)).toBeVisible();
  await expect(section.getByText(/Mallin viiteaika/)).toContainText('25.10. klo 03.00 UTC+3');
  await expect(section.getByText(/Mallin viiteaika/)).toContainText('Tulosaika 25.10. klo 03.01 UTC+3');
  await expect(section.getByText(/Mallin viiteaika/)).toContainText('Haettu 25.10. klo 03.02 UTC+3');
  await expect(section.getByText(/WAM-ennusteen haussa on häiriö/)).toHaveCount(0);
  mode = 'offline';
  await page.clock.fastForward('01:00');
  await expect(section.getByText(/Yhteys paikalliseen aallokkorajapintaan katkesi/)).toBeVisible();
  await expect(section.getByText(/2,1 m · 0° pohjoisesta/)).toBeVisible();
});

test('määrittämätön ulappapiste', async ({ page }) => {
  await page.route('**/api/weather/offshore', route => route.fulfill({ json: { ...initial, requested: null, points: [] } }));
  await page.goto('/');
  await expect(page.getByText('Ulappapistettä ei ole asetettu.')).toBeVisible();
});

test('asetettu piste ilman ennustetta', async ({ page }) => {
  await page.route('**/api/weather/offshore', route => route.fulfill({ json: { ...initial, status: 'missing', metadata: null, points: [] } }));
  await page.goto('/');
  await expect(page.getByText('Voimassa olevaa aallokkoennustetta ei ole saatavilla.')).toBeVisible();
});

test('puuttuva kuluva tunti ja suunta eivät peitä myöhempiä arvoja', async ({ page }) => {
  const points = [
    { time: '2026-10-25T01:00:00Z', height: 1.53, direction: null },
    { time: '2026-10-25T02:00:00Z', height: 1.2, direction: 180 }
  ];
  await page.route('**/api/weather/offshore', route => route.fulfill({ json: { ...initial, points } }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Ulapan aallokkoennuste' });
  await expect(section.getByText(/Puuttuu · Puuttuu/)).toBeVisible();
  await section.getByText('Aallokko tunneittain').click();
  await expect(section.locator('tbody tr').first()).toContainText('1,53 m');
  await expect(section.locator('tbody tr').first()).toContainText('Puuttuu');
});

test('lyhyt kattavuus, aukko ja 48 tunnin raja', async ({ page }) => {
  const start = Date.parse('2026-10-25T00:00:00Z');
  const points = Array.from({ length: 28 }, (_, i) => ({
    time: new Date(start + i * 3_600_000).toISOString(),
    height: i === 5 ? null : 1,
    direction: i === 5 ? null : 159
  }));
  points.unshift({ time: new Date(start - 3_600_000).toISOString(), height: 3, direction: 159 });
  points.push({ time: new Date(start + 49 * 3_600_000).toISOString(), height: 4, direction: 159 });
  await page.route('**/api/weather/offshore', route => route.fulfill({ json: { ...initial, points } }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Ulapan aallokkoennuste' });
  await section.getByText('Aallokko tunneittain').click();
  const rows = section.locator('tbody tr');
  await expect(rows).toHaveCount(28);
  await expect(rows.nth(5)).toContainText('Puuttuu');
  await expect(section.getByText(/Korkeuden viimeinen arvo/)).toContainText('26.10. klo 05.00 UTC+2');
});

test('paluu välilehdelle hakee tuoreen malliajon', async ({ page }) => {
  await page.clock.install({ time: new Date(initial.serverTime) });
  let updated = false;
  const external: string[] = [];
  page.on('request', request => { if (request.url().includes('opendata.fmi.fi')) external.push(request.url()); });
  await page.route('**/api/weather/offshore', route => route.fulfill({ json: updated
    ? { ...initial, metadata: { ...initial.metadata, analysisTime: '2026-10-25T00:00:00Z' }, points: [{ ...initial.points[0], height: 2.1 }] }
    : initial }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Ulapan aallokkoennuste' });
  await expect(section.locator('p').filter({ hasText: /1,53 m/ })).toBeVisible();
  updated = true;
  await page.evaluate(() => document.dispatchEvent(new Event('visibilitychange')));
  await expect(section.locator('p').filter({ hasText: /2,1 m/ })).toBeVisible();
  expect(external).toEqual([]);
});

test('palvelinkello vaihtaa tunnin ja vanhentaa malliajon yhteyskatkossa', async ({ page }) => {
  const serverTime = '2026-10-25T00:59:58Z';
  await page.clock.install({ time: new Date(serverTime) });
  let offline = false;
  await page.route('**/api/weather/offshore', route => offline ? route.abort() : route.fulfill({ json: {
    ...initial, serverTime, metadata: { ...initial.metadata, analysisTime: '2026-10-24T13:00:00Z' }
  } }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Ulapan aallokkoennuste' });
  await expect(section.getByText(/Tuore · Mallin viiteaika/)).toBeVisible();
  offline = true;
  await page.clock.fastForward('00:03');
  await expect(section.getByText(/Vanhentunut · Mallin viiteaika/)).toBeVisible();
  await expect(section.getByText(/0 m · 0° pohjoisesta/)).toBeVisible();
});

test('päättynyttä tai virheellistä malliajoa ei merkitä tuoreeksi', async ({ page }) => {
  const serverTime = '2026-10-25T00:59:58Z';
  await page.clock.install({ time: new Date(serverTime) });
  let invalid = false;
  await page.route('**/api/weather/offshore', route => route.fulfill({ json: {
    ...initial, serverTime, status: invalid ? 'invalid' : 'fresh',
    points: [initial.points[0]],
    metadata: invalid ? { ...initial.metadata, analysisTime: '2026-10-25T02:00:00Z' } : initial.metadata
  } }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Ulapan aallokkoennuste' });
  await expect(section.getByText(/Tuore · Mallin viiteaika/)).toBeVisible();
  await page.clock.fastForward('00:03');
  await expect(section.getByText(/Puuttuu · Mallin viiteaika/)).toBeVisible();
  await expect(section.getByText(/Tuore · Mallin viiteaika/)).toHaveCount(0);
  invalid = true;
  await page.reload();
  await expect(section.getByText(/Virheellinen malliaika · Mallin viiteaika/)).toBeVisible();
});
