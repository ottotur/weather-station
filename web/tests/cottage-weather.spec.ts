import { expect, test } from '@playwright/test';
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';

type PrecipitationWindowCase = {
  name: string;
  now: string;
  end: string;
  value: number;
  pointVisible: boolean;
  expected: number | null;
};

const precipitationWindowCases = JSON.parse(readFileSync(
  resolve('..', 'testdata/precipitation-window.json'), 'utf8'
)) as PrecipitationWindowCase[];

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
    windGust: '2026-10-25T00:00:00Z', windDirection: '2026-10-25T01:00:00Z', weatherSymbol: '2026-10-25T00:00:00Z'
  },
  points: [
    { time: '2026-10-25T00:00:00Z', temperature: 5, windSpeed: 6.9, windGust: 12.7, windDirection: 180, weatherSymbol: 3 },
    { time: '2026-10-25T01:00:00Z', temperature: 4.7, windSpeed: 0, windGust: null, windDirection: 0, weatherSymbol: null }
  ]
};

function api(source: typeof forecast) {
  return {
    schemaVersion: 2, serverTime: source.serverTime, requested: source.requested,
    edited: source,
    harmonie: { ...source, status: 'missing', metadata: null, points: [], coverage: { temperature: null, windSpeed: null, windGust: null, windDirection: null, weatherSymbol: null } }
  };
}

test('mökin asetettu nimi ja vanhan vastauksen oletusotsikko', async ({ page }) => {
  let name: string | undefined = 'Kesämökki';
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: {
    ...api(forecast), requested: { ...forecast.requested, name }
  } }));
  await page.goto('/');
  await expect(page.getByRole('heading', { name: 'Kesämökki' })).toBeVisible();
  name = undefined;
  await page.reload();
  await expect(page.getByRole('heading', { name: 'Mökkisää' })).toBeVisible();
});

test('vuorokausisade: nolla ja puuttuva kertymä eivät sekoitu', async ({ page }) => {
  let daily: { date: string; amount: number }[] | undefined = [{ date: '2026-10-26', amount: 0 }];
  const response = api(forecast);
  response.edited = { ...forecast, points: [{ ...forecast.points[0], precipitation: 0.3 }, forecast.points[1]] };
  response.harmonie = { ...forecast, points: [{ ...forecast.points[0], windSpeed: 9 }] };
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: {
    ...response, edited: { ...response.edited, dailyPrecipitation: daily }
  } }));
  await page.goto('/');
  await expect(page.getByText('2026-10-26: 0 mm')).toBeVisible();
  for (const empty of [[], undefined]) {
    daily = empty;
    await page.reload();
    await page.getByLabel('HARMONIE', { exact: true }).check();
    await expect(page.getByText('Täysien tulevien vuorokausien sadekertymiä ei ole saatavilla.')).toBeVisible();
    await expect(page.getByText('2026-10-26: 0 mm')).toHaveCount(0);
    const row = page.getByRole('region', { name: 'Sääennusteen tuntitaulukko' }).locator('tbody tr').first();
    await expect(row.locator('td').nth(1)).toHaveText('5');
    await expect(row.locator('td').nth(3)).toHaveText('9');
    await expect(row.locator('td').last()).toContainText('0,3 mm');
  }
});

test('vuorokausisade poistuu Suomen keskiyöllä ilman uutta vastausta', async ({ page }) => {
  const initial = '2026-10-25T21:59:58Z';
  await page.clock.install({ time: new Date(initial) });
  let calls = 0;
  await page.route('**/api/weather/cottage', route => {
    calls++;
    return route.fulfill({ json: { ...api(forecast), serverTime: initial, edited: { ...forecast, dailyPrecipitation: [{ date: '2026-10-26', amount: 2.875 }] } } });
  });
  await page.goto('/');
  await expect(page.getByText('2026-10-26: 2,875 mm')).toBeVisible();
  await page.clock.fastForward('00:02');
  await expect(page.getByText('2026-10-26: 2,875 mm')).toHaveCount(0);
  await expect(page.getByText('Täysien tulevien vuorokausien sadekertymiä ei ole saatavilla.')).toBeVisible();
  expect(calls).toBe(1);
});

test('vuorokausisade säilyttää Editedin lähdetiedot hakuhäiriössä', async ({ page }) => {
  const response = api(forecast);
  let failed = false;
  await page.clock.install({ time: new Date(forecast.serverTime) });
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: {
    ...response,
    edited: { ...forecast, fetchError: failed, dailyPrecipitation: [{ date: '2026-10-26', amount: 2.875 }] },
    harmonie: { ...forecast, metadata: { ...forecast.metadata, analysisTime: '2026-10-24T05:00:00Z' } }
  } }));
  await page.goto('/');
  await page.getByLabel('HARMONIE', { exact: true }).check();
  await expect(page.getByText('2026-10-26: 2,875 mm')).toBeVisible();
  failed = true;
  await page.clock.fastForward('01:00');
  await expect(page.getByText(/Edited-ennusteen haussa on häiriö/)).toBeVisible();
  await expect(page.getByText('2026-10-26: 2,875 mm')).toBeVisible();
  await expect(page.locator('p').filter({ hasText: /Edited: Tuore/ })).toContainText('Viiteaika: 25.10. klo 00.00 UTC+3');
  await expect(page.locator('p').filter({ hasText: /HARMONIE: Vanhentunut/ })).toContainText('Viiteaika: 24.10. klo 08.00 UTC+3');
});

test('säätaulukko, suunta, kattavuus ja kesäaikasiirtymä mobiilissa', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 768 });
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: api(forecast) }));
  await page.goto('/');
  const section = page.locator('section').filter({ has: page.getByRole('heading', { name: 'Mökkisää' }) });
  await expect(section.getByText('Testipiste 60.434318, 26.687825 · säämallin ennuste')).toBeVisible();
  await expect(section.getByText('180 etelästä')).toBeVisible();
  await expect(section.locator('tbody tr').nth(1).locator('td').first()).toHaveText('Puuttuu');
  await expect(section.getByText('Pilvistä', { exact: true })).toBeVisible();
  await expect(section.getByText(/Säätila: viimeinen arvo.*alle 48 h/)).toBeVisible();
  const image = section.locator('tbody tr').first().locator('img');
  await expect(image).toHaveAttribute('src', '/weather-symbols/3.svg');
  await expect(image).toHaveAttribute('alt', '');
  await expect.poll(() => image.evaluate((img: HTMLImageElement) => img.complete && img.naturalWidth > 0)).toBe(true);
  await expect(section.getByText(/Puuska: viimeinen arvo.*alle 48 h/)).toBeVisible();
  await expect(section.getByText(/HARMONIE \(MEPS\)/)).toBeVisible();
  await expect(section.getByText(/tyyni/i)).toHaveCount(0);
  const rows = section.locator('tbody tr');
  await expect(rows.nth(0)).toContainText('UTC+3');
  await expect(rows.nth(1)).toContainText('UTC+2');
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await expect(section.getByRole('region', { name: 'Sääennusteen tuntitaulukko' })).toHaveAttribute('tabindex', '0');
  const tableRegion = section.getByRole('region', { name: 'Sääennusteen tuntitaulukko' });
  await tableRegion.focus();
  for (let i = 0; i < 10; i++) await page.keyboard.press('ArrowRight');
  await expect.poll(() => tableRegion.evaluate(el => el.scrollWidth > el.clientWidth && el.scrollLeft > 0)).toBe(true);
});

test('kaikilla FMI:n sääkoodeilla on oikea teksti ja paikallinen kuva', async ({ page }) => {
  const expected: Record<number, string> = {
    1: 'Selkeää', 2: 'Puolipilvistä', 3: 'Pilvistä',
    21: 'Heikkoja sadekuuroja', 22: 'Sadekuuroja', 23: 'Voimakkaita sadekuuroja',
    31: 'Heikkoa vesisadetta', 32: 'Vesisadetta', 33: 'Voimakasta vesisadetta',
    41: 'Heikkoja lumikuuroja', 42: 'Lumikuuroja', 43: 'Voimakkaita lumikuuroja',
    51: 'Heikkoa lumisadetta', 52: 'Lumisadetta', 53: 'Voimakasta lumisadetta',
    61: 'Ukkoskuuroja', 62: 'Voimakkaita ukkoskuuroja', 63: 'Ukkosta', 64: 'Voimakasta ukkosta',
    71: 'Heikkoja räntäkuuroja', 72: 'Räntäkuuroja', 73: 'Voimakkaita räntäkuuroja',
    81: 'Heikkoa räntäsadetta', 82: 'Räntäsadetta', 83: 'Voimakasta räntäsadetta',
    91: 'Utua', 92: 'Sumua'
  };
  const codes = Object.keys(expected).map(Number);
  const points = [...codes, 999, 3.5].map((code, index) => ({
    ...forecast.points[0], time: new Date(Date.parse(forecast.serverTime) + (index + 1) * 3600000).toISOString(), weatherSymbol: code
  }));
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: api({ ...forecast, points }) }));
  await page.goto('/');
  const rows = page.locator('section').filter({ has: page.getByRole('heading', { name: 'Mökkisää' }) }).locator('tbody tr');
  for (const [index, code] of codes.entries()) {
    const cell = rows.nth(index).locator('td').first();
    await expect(cell).toContainText(expected[code]);
    const image = cell.locator('img');
    await expect(image).toHaveAttribute('src', `/weather-symbols/${code}.svg`);
    await expect.poll(() => image.evaluate((img: HTMLImageElement) => img.complete && img.naturalWidth > 0)).toBe(true);
  }
  for (const index of [codes.length, codes.length + 1]) {
    await expect(rows.nth(index).locator('td').first()).toHaveText('Puuttuu');
    await expect(rows.nth(index).locator('img')).toHaveCount(0);
  }
});

test('puute, vanhentuminen, hakuhäiriö ja yhteyskatko', async ({ page }) => {
  let disconnected = false;
  await page.clock.install();
  await page.route('**/api/weather/cottage', route => disconnected
    ? route.abort()
    : route.fulfill({ json: api({ ...forecast, status: 'stale', fetchError: true }) }));
  await page.goto('/');
  const section = page.locator('section').filter({ has: page.getByRole('heading', { name: 'Mökkisää' }) });
  await expect(section.getByText(/Edited: Vanhentunut/)).toBeVisible();
  await expect(section.getByText(/Edited-ennusteen haussa on häiriö/)).toBeVisible();
  disconnected = true;
  await page.clock.fastForward('01:01');
  await expect(section.getByText(/tuoreutta ei voi varmistaa/)).toBeVisible();
  await expect(section.getByText('180 etelästä')).toHaveCount(0);
});

test('tyhjä ennuste', async ({ page }) => {
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: api({
    ...forecast, status: 'missing', metadata: null, points: [],
    coverage: { temperature: null, windSpeed: null, windGust: null, windDirection: null, weatherSymbol: null }
  }) }));
  await page.goto('/');
  await expect(page.getByText('Voimassa olevia sääennustearvoja ei ole saatavilla.')).toBeVisible();
});

test('lataustila ennen vastausta', async ({ page }) => {
  let release!: () => void;
  const wait = new Promise<void>(resolve => { release = resolve; });
  await page.route('**/api/weather/cottage', async route => {
    await wait;
    await route.fulfill({ json: api(forecast) });
  });
  await page.goto('/');
  await expect(page.getByText('Ladataan sääennustetta…')).toBeVisible();
  release();
  await expect(page.getByText('180 etelästä')).toBeVisible();
});

test('yhteyskatkossa menneet ennusteet poistuvat ja kattavuus päivittyy', async ({ page }) => {
  let disconnected = false;
  await page.clock.install({ time: new Date(forecast.serverTime) });
  await page.route('**/api/weather/cottage', route => disconnected ? route.abort() : route.fulfill({ json: api(forecast) }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Mökkisää' });
  await expect(section.getByText('180 etelästä')).toBeVisible();
  disconnected = true;
  await page.clock.fastForward('01:01:00');
  await expect(section.getByText(/tuoreutta ei voi varmistaa/)).toBeVisible();
  await expect(section.locator('tbody tr')).toHaveCount(0);
  await expect(section.getByText('Edited Puuska: ei tulevia arvoja')).toBeVisible();
  await expect(section.getByText('Edited Säätila: ei tulevia arvoja')).toBeVisible();
});

test('säätilan ja muiden kenttien kattavuus käyttää samaa 48 tunnin rajaa', async ({ page }) => {
  const initial = new Date(forecast.serverTime);
  const end = new Date(initial.getTime() + 48 * 3_600_000 + 30_000).toISOString();
  await page.clock.install({ time: initial });
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: api({
    ...forecast, coverage: { ...forecast.coverage, temperature: end, weatherSymbol: end }
  }) }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Mökkisää' });
  const temperature = section.locator('li').filter({ hasText: 'Lämpötila:' });
  const condition = section.locator('li').filter({ hasText: 'Säätila:' });
  await expect(temperature).toContainText('viimeinen arvo');
  await expect(condition).toContainText('viimeinen arvo');
  await expect(temperature).not.toContainText('alle 48 h');
  await expect(condition).not.toContainText('alle 48 h');
  await page.clock.fastForward('00:31');
  await expect(temperature).toContainText('alle 48 h');
  await expect(condition).toContainText('alle 48 h');
});

test('tuoreusraja ylittyy ennen seuraavaa palvelinpäivitystä', async ({ page }) => {
  const initial = new Date('2026-10-24T23:59:00Z');
  await page.clock.install({ time: initial });
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: api({
    ...forecast, serverTime: initial.toISOString(),
    metadata: { ...forecast.metadata, analysisTime: new Date(initial.getTime() - 12 * 3_600_000 + 10000).toISOString() }
  }) }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Mökkisää' });
  await expect(section.getByText(/Edited: Tuore/)).toBeVisible();
  await page.clock.fastForward('00:05');
  await expect(section.getByText(/Edited: Tuore/)).toBeVisible();
  await page.clock.fastForward('00:06');
  await expect(section.getByText(/Edited: Vanhentunut/)).toBeVisible();
});

test('tyhjän käynnistyksen hakuhäiriön raja ylittyy ilman uutta vastausta', async ({ page }) => {
  const initial = new Date('2026-10-24T23:59:00Z');
  await page.clock.install({ time: initial });
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: api({
    ...forecast, serverTime: initial.toISOString(), status: 'missing', fetchError: false,
    fetchErrorAt: new Date(initial.getTime() + 3000).toISOString(),
    attempt: { result: 'pending', errorCode: null }, metadata: null, points: [],
    coverage: { temperature: null, windSpeed: null, windGust: null, windDirection: null, weatherSymbol: null }
  }) }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Mökkisää' });
  await expect(section.getByText(/haussa on häiriö/)).toHaveCount(0);
  await page.clock.fastForward('00:02');
  await expect(section.getByText(/haussa on häiriö/)).toHaveCount(0);
  await page.clock.fastForward('00:01');
  await expect(section.getByText(/Edited-ennusteen haussa on häiriö/)).toBeVisible();
});

test('tuulisuureiden tilastojaksot selitetään', async ({ page }) => {
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: api(forecast) }));
  await page.goto('/');
  await expect(page.getByText(/Keskituuli ja suunta ovat tunnin keskiarvoja/)).toBeVisible();
  await expect(page.getByText(/tunnin suurin kolmen sekunnin keskituuli/)).toBeVisible();
});

test('tuulilähteen valinta säilyy ja vertailu kohdistuu UTC-hetkeen', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 768 });
  const response = api({ ...forecast, points: [{ ...forecast.points[0], windGust: null }, forecast.points[1]] });
  const harmonie = {
    ...forecast, metadata: { ...forecast.metadata, analysisTime: '2026-10-24T18:00:00Z' },
    points: [
      { ...forecast.points[0], time: '2026-10-25T03:00:00+03:00', windSpeed: 9, windGust: 15 },
      { ...forecast.points[0], time: '2026-10-25T02:00:00Z', windSpeed: 11, windGust: 16 }
    ]
  };
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: { ...response, harmonie } }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Mökkisää' });
  await expect(section.getByLabel('Molemmat')).toBeChecked();
  await expect(section.locator('p').filter({ hasText: /Edited: Tuore/ })).toContainText('Viiteaika: 25.10. klo 00.00 UTC+3');
  await expect(section.locator('p').filter({ hasText: /HARMONIE: Tuore/ })).toContainText('Viiteaika: 24.10. klo 21.00 UTC+3');
  const rows = section.locator('tbody tr');
  await expect(rows).toHaveCount(3);
  await expect(rows.nth(0)).toContainText('6,9');
  await expect(rows.nth(0)).toContainText('15');
  await expect(rows.nth(0).locator('td').nth(4)).toHaveText('Puuttuu');
  await expect(rows.nth(0).locator('td').nth(7)).toHaveText('15');
  await expect(rows.nth(1)).toContainText('UTC+2');
  await expect(rows.nth(1)).toContainText('Puuttuu');
  await expect(rows.nth(2)).toContainText('11');
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await section.getByLabel('HARMONIE', { exact: true }).check();
  await expect(rows.nth(0)).toContainText('Pilvistä');
  await expect(rows.nth(0)).toContainText('5');
  await expect(section.getByRole('columnheader', { name: /Edited Keskituuli/ })).toHaveCount(0);
  await page.reload();
  await expect(section.getByLabel('HARMONIE', { exact: true })).toBeChecked();
  await section.getByLabel('Edited', { exact: true }).check();
  await expect(section.getByRole('columnheader', { name: /HARMONIE Keskituuli/ })).toHaveCount(0);
});

test('erillisten lähdejaksojen väli säilyy puuttuvina UTC-tunteina', async ({ page }) => {
  const edited = { ...forecast, points: [forecast.points[0]] };
  const harmonie = { ...forecast, points: [{ ...forecast.points[0], time: '2026-10-25T04:00:00Z', windSpeed: 9 }] };
  await page.setViewportSize({ width: 360, height: 768 });
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: { ...api(edited), harmonie } }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Mökkisää' });
  const rows = section.locator('tbody tr');
  await expect(rows).toHaveCount(5);
  await expect(rows.nth(0)).toContainText('UTC+3');
  await expect(rows.nth(1)).toContainText('UTC+2');
  for (const index of [1, 2, 3]) {
    await expect(rows.nth(index).locator('td')).toHaveCount(10);
    await expect(rows.nth(index).locator('td').filter({ hasText: 'Puuttuu' })).toHaveCount(10);
  }
  await expect(rows.nth(4).locator('td').nth(6)).toHaveText('9');
  await section.getByLabel('Edited', { exact: true }).check();
  await expect(rows).toHaveCount(1);
});

test('tasatunnista poikkeavan pisteen jälkeiset aukot ovat tasatunneilla', async ({ page }) => {
  const edited = {
    ...forecast, serverTime: '2026-12-08T12:00:00Z',
    points: [
      { ...forecast.points[0], time: '2026-12-08T15:00:00Z', precipitation: 0.3 },
      { ...forecast.points[0], time: '2026-12-08T15:30:00Z', temperature: 7, precipitation: null },
      { ...forecast.points[0], time: '2026-12-08T18:00:00Z', temperature: 8, precipitation: null }
    ]
  };
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: api(edited) }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Mökkisää' });
  const rows = section.locator('tbody tr');
  await expect(rows).toHaveCount(5);
  for (const [index, time] of [
    '8.12. klo 17.00 UTC+2',
    '8.12. klo 17.30 UTC+2',
    '8.12. klo 18.00 UTC+2',
    '8.12. klo 19.00 UTC+2',
    '8.12. klo 20.00 UTC+2'
  ].entries()) {
    await expect(rows.nth(index).getByRole('rowheader')).toHaveText(time);
  }
  await expect(rows.nth(1).locator('td').nth(1)).toHaveText('7');
  await expect(rows.nth(1).locator('td').last()).toHaveText('Puuttuu');
  for (const index of [2, 3]) {
    await expect(rows.nth(index).locator('td').last()).toHaveText('Puuttuu');
  }
  await expect(rows.nth(4).locator('td').nth(1)).toHaveText('8');
});

test('tunnin välein tulevien tasatunnista poikkeavien pisteiden väliin ei lisätä aukkoa', async ({ page }) => {
  const edited = {
    ...forecast, serverTime: '2026-12-08T12:00:00Z',
    points: [
      { ...forecast.points[0], time: '2026-12-08T15:59:00Z', temperature: 5 },
      { ...forecast.points[0], time: '2026-12-08T16:59:00Z', temperature: 7 }
    ]
  };
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: api(edited) }));
  await page.goto('/');
  const rows = page.getByRole('region', { name: 'Mökkisää' }).locator('tbody tr');
  await expect(rows).toHaveCount(2);
  await expect(rows.nth(0).locator('td').nth(1)).toHaveText('5');
  await expect(rows.nth(1).locator('td').nth(1)).toHaveText('7');
});

test('tuntisade näyttää Suomen ajan vuorokausirajat ja toistuvan tunnin', async ({ page }) => {
  const edited = {
    ...forecast, serverTime: '2026-12-07T20:00:00Z',
    points: [
      { ...forecast.points[0], time: '2026-12-07T22:00:00Z', precipitation: 0.3 },
      { ...forecast.points[0], time: '2026-12-08T00:00:00Z', precipitation: 0.3 }
    ]
  };
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: api(edited) }));
  await page.goto('/');
  const rows = page.getByRole('region', { name: 'Mökkisää' }).locator('tbody tr');
  await expect(rows.nth(0).locator('td').last()).toContainText('7.12. klo 23.00 UTC+2 – 8.12. klo 00.00 UTC+2: 0,3 mm');
  await expect(rows.nth(2).locator('td').last()).toContainText('8.12. klo 01.00 UTC+2 – 8.12. klo 02.00 UTC+2: 0,3 mm');
});

test('syksyn toistuvan sadejakson UTC-siirtymät erotetaan', async ({ page }) => {
  const edited = {
    ...forecast, serverTime: '2026-10-24T22:00:00Z',
    points: [
      { ...forecast.points[0], time: '2026-10-25T00:00:00Z', precipitation: 0.3 },
      { ...forecast.points[0], time: '2026-10-25T01:00:00Z', precipitation: 0.3 }
    ]
  };
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: api(edited) }));
  await page.goto('/');
  const rows = page.getByRole('region', { name: 'Mökkisää' }).locator('tbody tr');
  await expect(rows.nth(0).locator('td').last()).toHaveText('25.10. klo 02.00 UTC+3 – 25.10. klo 03.00 UTC+3: 0,3 mm');
  await expect(rows.nth(1).locator('td').last()).toHaveText('25.10. klo 03.00 UTC+3 – 25.10. klo 03.00 UTC+2: 0,3 mm');
});

test('nolla, sadeaukot ja erillinen kattavuus säilyvät tuulivalinnasta riippumatta', async ({ page }) => {
  const edited = {
    ...forecast, serverTime: '2026-12-08T11:59:00Z', fetchError: true,
    coverage: { ...forecast.coverage, temperature: '2026-12-08T18:00:00Z', precipitation: '2026-12-08T15:00:00Z' },
    points: [
      { ...forecast.points[0], time: '2026-12-08T13:00:00Z', precipitation: 0 },
      { ...forecast.points[0], time: '2026-12-08T14:00:00Z', precipitation: null },
      { ...forecast.points[0], time: '2026-12-08T15:00:00Z', precipitation: 0.3 },
      { ...forecast.points[0], time: '2026-12-08T18:00:00Z', precipitation: null }
    ]
  };
  const harmonie = {
    ...forecast, points: [{ ...forecast.points[0], time: '2026-12-08T16:00:00Z', windSpeed: 9 }]
  };
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: { ...api(edited), harmonie } }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Mökkisää' });
  const rows = section.locator('tbody tr');
  await expect(rows.nth(0).locator('td').last()).toContainText('0 mm');
  await expect(rows.nth(1).locator('td').last()).toHaveText('Puuttuu');
  await expect(rows.nth(1).locator('td').nth(1)).toHaveText('5');
  await expect(rows.nth(2).locator('td').last()).toContainText('0,3 mm');
  await expect(rows.nth(3).locator('td').last()).toHaveText('Puuttuu');
  await expect(rows.nth(3)).toContainText('9');
  await expect(section.getByText('Edited Tuntisade: viimeinen arvo 8.12. klo 17.00 UTC+2 (alle 48 h)')).toBeVisible();
  await expect(section.getByText('Edited Lämpötila: viimeinen arvo 8.12. klo 20.00 UTC+2 (alle 48 h)')).toBeVisible();
  for (const choice of ['HARMONIE', 'Edited', 'Molemmat']) {
    await section.getByLabel(choice, { exact: true }).check();
    await expect(section.getByText(/Edited-ennusteen haussa on häiriö/)).toBeVisible();
    await expect(rows.nth(2).locator('td').last()).toContainText('0,3 mm');
  }
});

test('pienet sademäärät pyöristetään näyttöä varten enintään kahteen desimaaliin', async ({ page }) => {
  const edited = {
    ...forecast, serverTime: '2026-12-08T11:00:00Z',
    points: [
      { ...forecast.points[0], time: '2026-12-08T13:00:00Z', precipitation: 0.065 },
      { ...forecast.points[0], time: '2026-12-08T14:00:00Z', precipitation: 0.001 },
      { ...forecast.points[0], time: '2026-12-08T15:00:00Z', precipitation: 0 },
      { ...forecast.points[0], time: '2026-12-08T16:00:00Z', precipitation: null }
    ]
  };
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: api(edited) }));
  await page.goto('/');
  const rows = page.getByRole('region', { name: 'Mökkisää' }).locator('tbody tr');
  await expect(rows.nth(0).locator('td').last()).toContainText('0,07 mm');
  await expect(rows.nth(1).locator('td').last()).toContainText('0 mm');
  await expect(rows.nth(2).locator('td').last()).toContainText('0 mm');
  await expect(rows.nth(3).locator('td').last()).toHaveText('Puuttuu');
});

test('kuluva sadeaukko säilyy kellon edetessä ja uudessa API-vastauksessa', async ({ page }) => {
  const firstTime = '2026-12-08T12:59:50Z';
  const gap = {
    ...forecast.points[0], time: '2026-12-08T14:00:00Z',
    temperature: null, weatherSymbol: null, windSpeed: null, windGust: null, windDirection: null, precipitation: null
  };
  const last = { ...forecast.points[0], time: '2026-12-08T15:00:00Z', precipitation: 0.3 };
  const initial = {
    ...forecast, serverTime: firstTime,
    points: [{ ...forecast.points[0], time: '2026-12-08T13:00:00Z', precipitation: 0 }, gap, last]
  };
  const later = { ...initial, serverTime: '2026-12-08T13:00:50Z', points: [gap, { ...last, temperature: 7.5 }] };
  const harmonie = { ...forecast, points: [{ ...forecast.points[0], time: gap.time, windSpeed: 9 }] };
  await page.clock.install({ time: new Date(firstTime) });
  await page.clock.pauseAt(new Date(firstTime));
  let requests = 0;
  await page.route('**/api/weather/cottage', route => {
    requests++;
    return route.fulfill({ json: { ...api(requests === 1 ? initial : later), harmonie } });
  });
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Mökkisää' });
  const gapRow = section.locator('tbody tr').filter({
    has: page.getByRole('rowheader', { name: '8.12. klo 16.00 UTC+2', exact: true })
  });
  const laterRow = section.locator('tbody tr').filter({
    has: page.getByRole('rowheader', { name: '8.12. klo 17.00 UTC+2', exact: true })
  });
  const assertGap = async () => {
    await expect(gapRow).toHaveCount(1);
    await expect(gapRow.locator('td').last()).toHaveText('Puuttuu');
    await expect(laterRow.locator('td').last()).toContainText('0,3 mm');
    await expect(section.getByText('Edited Tuntisade: viimeinen arvo 8.12. klo 17.00 UTC+2 (alle 48 h)')).toBeVisible();
  };
  await assertGap();
  await expect(laterRow.locator('td').nth(1)).toHaveText('5');
  await expect(gapRow).toContainText('9');
  await section.getByLabel('Edited', { exact: true }).check();
  await expect(section.getByRole('columnheader', { name: /HARMONIE Keskituuli/ })).toHaveCount(0);
  await assertGap();
  await page.clock.runFor(11_000);
  expect(requests).toBe(1);
  await assertGap();
  await page.clock.runFor(50_000);
  await expect.poll(() => requests).toBeGreaterThanOrEqual(2);
  await expect(laterRow.locator('td').nth(1)).toHaveText('7,5');
  await assertGap();
});

test('kuluva tuntisade säilyy loppuun ilman uutta onnistunutta vastausta', async ({ page }) => {
  const edited = {
    ...forecast, serverTime: '2026-12-08T11:59:50Z',
    coverage: { ...forecast.coverage, temperature: '2026-12-08T13:00:00Z' },
    points: [{ ...forecast.points[0], time: '2026-12-08T13:00:00Z', precipitation: 0.3 }]
  };
  await page.clock.install({ time: new Date(edited.serverTime) });
  await page.clock.pauseAt(new Date(edited.serverTime));
  let requests = 0;
  await page.route('**/api/weather/cottage', route => {
    requests++;
    return requests === 1 ? route.fulfill({ json: api(edited) }) : route.abort();
  });
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Mökkisää' });
  const row = section.locator('tbody tr').first();
  await expect(row.locator('td').last()).toContainText('0,3 mm');
  await expect(section.getByText('Tuntisade kuvaa koko tunnin ennustettua sademäärää myös kuluvan tunnin aikana.')).toBeVisible();
  await page.clock.runFor(11_000);
  await expect(row.locator('td').last()).toContainText('0,3 mm');
  await expect(section.getByText(/Edited Tuntisade: viimeinen arvo/)).toBeVisible();
  await expect(row).toContainText('5');
  await expect(row).toContainText('6,9');
  await page.clock.runFor(3_598_000);
  expect(await page.evaluate(() => new Date().toISOString())).toBe('2026-12-08T12:59:59.000Z');
  await expect(row.locator('td').last()).toContainText('0,3 mm');
  await expect(section.getByText('Edited Tuntisade: viimeinen arvo 8.12. klo 15.00 UTC+2 (alle 48 h)')).toBeVisible();
  await page.clock.runFor(1_000);
  expect(await page.evaluate(() => new Date().toISOString())).toBe('2026-12-08T13:00:00.000Z');
  await expect(section.getByText('0,3 mm', { exact: false })).toHaveCount(0);
  await expect(section.getByText('Edited Tuntisade: ei tulevia arvoja')).toBeVisible();
  await expect(row.locator('td').nth(1)).toHaveText('5');
  await expect(row.locator('td').nth(3)).toHaveText('6,9');
  await page.clock.runFor(1_000);
  expect(await page.evaluate(() => new Date().toISOString())).toBe('2026-12-08T13:00:01.000Z');
  await expect(section.locator('tbody tr')).toHaveCount(0);
});

test('tuntumalämpötilan kattavuus etenee palvelinajasta yhteyskatkossa', async ({ page }) => {
  const edited = {
    ...forecast, serverTime: '2026-12-08T12:00:00Z',
    coverage: { ...forecast.coverage, feelsLike: '2026-12-08T12:01:00Z', windSpeed: '2026-12-08T13:00:00Z' },
    points: [
      { ...forecast.points[0], time: '2026-12-08T12:01:00Z', feelsLike: -2 },
      { ...forecast.points[0], time: '2026-12-08T13:00:00Z', feelsLike: null, windSpeed: 9 }
    ]
  };
  await page.clock.install({ time: new Date('2026-12-08T14:00:00Z') });
  await page.clock.pauseAt(new Date('2026-12-08T14:00:00Z'));
  let requests = 0;
  await page.route('**/api/weather/cottage', route => ++requests === 1 ? route.fulfill({ json: api(edited) }) : route.abort());
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Mökkisää' });
  await section.getByLabel('Edited', { exact: true }).check();
  await expect(section.getByText('−2', { exact: true })).toBeVisible();
  await expect(section.getByText('Edited Tuntuu kuin: viimeinen arvo 8.12. klo 14.01 UTC+2 (alle 48 h)')).toBeVisible();
  await expect(section.getByText('Edited Keskituuli: viimeinen arvo 8.12. klo 15.00 UTC+2 (alle 48 h)')).toBeVisible();
  await page.clock.runFor(62_000);
  await expect(section.getByText(/yhteys paikalliseen palvelimeen katkesi/)).toBeVisible();
  await expect(section.getByText('−2', { exact: true })).toHaveCount(0);
  await expect(section.getByText('Edited Tuntuu kuin: ei tulevia arvoja')).toBeVisible();
  await expect(section.getByText('Edited Keskituuli: viimeinen arvo 8.12. klo 15.00 UTC+2 (alle 48 h)')).toBeVisible();
  await expect(section.locator('tbody tr').last().locator('td').nth(3)).toHaveText('9');
});

test('vanha version 2 vastaus ilman tuntumalämpötilaa säilyttää muut tiedot', async ({ page }) => {
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: api(forecast) }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Mökkisää' });
  await expect(section.getByText('Edited Tuntuu kuin: ei tulevia arvoja')).toBeVisible();
  const row = section.locator('tbody tr').first();
  await expect(row.locator('td').nth(1)).toHaveText('5');
  await expect(row.locator('td').nth(2)).toHaveText('Puuttuu');
  await expect(row.locator('td').nth(3)).toHaveText('6,9');
});

for (const scenario of precipitationWindowCases) {
  test(`yhteinen sadeikkunan rajatapaus: ${scenario.name}`, async ({ page }) => {
    const edited = {
      ...forecast, serverTime: scenario.now,
      points: [{ ...forecast.points[0], time: scenario.end, precipitation: scenario.value }]
    };
    await page.route('**/api/weather/cottage', route => route.fulfill({ json: api(edited) }));
    await page.goto('/');
    const section = page.getByRole('region', { name: 'Mökkisää' });
    const rows = section.locator('tbody tr');
    await expect(rows).toHaveCount(scenario.pointVisible ? 1 : 0);
    if (scenario.pointVisible) {
      const rain = rows.first().locator('td').last();
      if (scenario.expected === null) {
        await expect(rain).toHaveText('Puuttuu');
      } else {
        await expect(rain).toContainText(`${scenario.expected.toLocaleString('fi-FI')} mm`);
      }
    }
    const coverage = section.locator('li').filter({ hasText: 'Edited Tuntisade:' });
    await expect(coverage).toContainText(scenario.expected === null ? 'ei tulevia arvoja' : 'viimeinen arvo');
  });
}

test('vanha version 2 vastaus ilman sadekenttää säilyttää muut tiedot', async ({ page }) => {
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: api(forecast) }));
  await page.goto('/');
  const section = page.getByRole('region', { name: 'Mökkisää' });
  const row = section.locator('tbody tr').first();
  await expect(row.locator('td').last()).toHaveText('Puuttuu');
  await expect(section.getByText('Edited Tuntisade: ei tulevia arvoja')).toBeVisible();
  await expect(row).toContainText('5');
  await expect(row).toContainText('6,9');
});

test('tuntisadesarake on luettavissa mobiilin taulukkovierityksessä', async ({ page }) => {
  const edited = {
    ...forecast, serverTime: '2026-12-08T11:00:00Z',
    points: [{ ...forecast.points[0], time: '2026-12-08T13:00:00Z', precipitation: 0.3 }]
  };
  await page.setViewportSize({ width: 360, height: 768 });
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: api(edited) }));
  await page.goto('/');
  const tableRegion = page.getByRole('region', { name: 'Sääennusteen tuntitaulukko' });
  await tableRegion.focus();
  for (let i = 0; i < 50; i++) await page.keyboard.press('ArrowRight');
  await expect.poll(() => tableRegion.evaluate(el => el.scrollLeft > 0)).toBe(true);
  await tableRegion.evaluate(el => { el.scrollLeft = el.scrollWidth; });
  const rain = tableRegion.locator('tbody tr').first().locator('td').last();
  await expect(rain).toContainText('0,3 mm');
  const bounds = await rain.evaluate(el => {
    const cell = el.getBoundingClientRect();
    const region = el.closest('[role=region]')!.getBoundingClientRect();
    return { cellLeft: cell.left, cellRight: cell.right, regionLeft: region.left, regionRight: region.right };
  });
  expect(bounds.cellLeft).toBeGreaterThanOrEqual(bounds.regionLeft - 1);
  expect(bounds.cellRight).toBeLessThanOrEqual(bounds.regionRight + 1);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
});

test('puuttuvan lähteen viiteaikaa ei päätellä toisen lähteen ajoista', async ({ page }) => {
  await page.route('**/api/weather/cottage', route => route.fulfill({ json: api(forecast) }));
  await page.goto('/');
  await expect(page.locator('p').filter({ hasText: /HARMONIE: Puuttuu[\s\S]*Viiteaika: Puuttuu/ })).toBeVisible();
  await expect(page.locator('p').filter({ hasText: /Edited: Tuore[\s\S]*Viiteaika:/ })).toBeVisible();
});

test.describe('loppupäivän sade-ennuste', () => {
  test.use({ timezoneId: 'UTC' });
  const hour = 3_600_000;
  const heading = 'Editedin sade-ennuste päivän jäljellä oleville täysille tunneille';
  const pointsBetween = (start: string, count: number, amount = 1) =>
    Array.from({ length: count }, (_, index) => ({
      ...forecast.points[0],
      time: new Date(Date.parse(start) + index * hour).toISOString(),
      precipitation: amount
    }));
  const summary = (page: import('@playwright/test').Page) =>
    page.getByRole('heading', { name: heading }).locator('xpath=following-sibling::p[1]');
  const freeze = async (page: import('@playwright/test').Page) => {
    const time = new Date('2025-01-01T00:00:00Z');
    await page.clock.install({ time });
    await page.clock.pauseAt(time);
  };

  for (const [serverTime, amount, start] of [
    ['2026-12-10T12:00:00Z', '10', '14.00'],
    ['2026-12-10T12:00:00.000000001Z', '9', '15.00']
  ]) {
    test(`tasatunnin raja ${serverTime}`, async ({ page }) => {
      await freeze(page);
      const points = pointsBetween('2026-12-10T12:00:00Z', 11);
      points[0].precipitation = 99;
      await page.route('**/api/weather/cottage', route => route.fulfill({ json: {
        ...api({ ...forecast, points }), serverTime
      } }));
      await page.goto('/');
      await expect(page.getByRole('heading', { name: heading })).toBeVisible();
      await expect(summary(page)).toHaveText(`10.12. klo ${start} UTC+2 – 11.12. klo 00.00 UTC+2: ${amount} mm`);
      await expect(page.locator('tbody tr').filter({ has: page.getByRole('rowheader', { name: '10.12. klo 15.00 UTC+2', exact: true }) }).locator('td').last())
        .toContainText('10.12. klo 14.00 UTC+2 – 10.12. klo 15.00 UTC+2: 1 mm');
    });
  }

  test('nolla ja erilaiset kattavuuspuutteet', async ({ page }) => {
    await freeze(page);
    let points: ({ precipitation: number | null } & Omit<ReturnType<typeof pointsBetween>[number], 'precipitation'>)[] =
      pointsBetween('2026-12-10T13:00:00Z', 10, 0);
    await page.route('**/api/weather/cottage', route => route.fulfill({ json: {
      ...api({ ...forecast, points }), serverTime: '2026-12-10T12:00:00Z',
      edited: { ...forecast, points, dailyPrecipitation: [{ date: '2026-12-11', amount: 3 }] }
    } }));
    await page.goto('/');
    await expect(summary(page)).toContainText('0 mm');
    points = pointsBetween('2026-12-10T13:00:00Z', 10, 0);
    points[0].precipitation = 0.001;
    await page.reload();
    await expect(summary(page)).toContainText('0,001 mm');
    const full = pointsBetween('2026-12-10T13:00:00Z', 10);
    const cases = [
      full.filter((_, i) => i !== 3),
      full.map((p, i) => i === 3 ? { ...p, precipitation: null } : p),
      full.map((p, i) => i === 3 ? { ...p, precipitation: -1 } : p),
      [...full, full[3]],
      full.slice(0, -1)
    ];
    for (const incomplete of cases) {
      points = incomplete;
      await page.reload();
      await expect(summary(page)).toHaveText('10.12. klo 14.00 UTC+2 – 11.12. klo 00.00 UTC+2: Ennustettua sadekertymää ei ole saatavilla.');
      await expect(summary(page)).not.toContainText('mm');
      await expect(page.getByText('2026-12-11: 3 mm')).toBeVisible();
      await expect(page.locator('tbody tr').first().locator('td').nth(1)).toHaveText('5');
    }
  });

  test('päivän viimeinen täysi tunti', async ({ page }) => {
    await freeze(page);
    let serverTime = '2026-12-10T21:00:00Z';
    const points = pointsBetween('2026-12-10T22:00:00Z', 1);
    await page.route('**/api/weather/cottage', route => route.fulfill({ json: { ...api({ ...forecast, points }), serverTime } }));
    await page.goto('/');
    await expect(summary(page)).toContainText('23.00 UTC+2 – 11.12. klo 00.00 UTC+2: 1 mm');
    serverTime = '2026-12-10T21:00:00.000000001Z';
    await page.reload();
    await expect(summary(page)).toHaveText('Päivässä ei ole jäljellä täysiä tunteja.');
  });

  test('kevätajan 23 tunnin päivä', async ({ page }) => {
    await freeze(page);
    const points = pointsBetween('2027-03-27T23:00:00Z', 23);
    await page.route('**/api/weather/cottage', route => route.fulfill({ json: {
      ...api({ ...forecast, points }), serverTime: '2027-03-27T22:00:00Z'
    } }));
    await page.goto('/');
    await expect(summary(page)).toHaveText('28.3. klo 00.00 UTC+2 – 29.3. klo 00.00 UTC+3: 23 mm');
  });

  test('syysajan molemmat kolmeen alkavat tunnit', async ({ page }) => {
    await freeze(page);
    let serverTime = '2026-10-24T21:00:00Z';
    const points = pointsBetween('2026-10-24T22:00:00Z', 25);
    points[3].precipitation = 2;
    points[4].precipitation = 3;
    await page.route('**/api/weather/cottage', route => route.fulfill({ json: { ...api({ ...forecast, points }), serverTime } }));
    await page.goto('/');
    await expect(summary(page)).toHaveText('25.10. klo 00.00 UTC+3 – 26.10. klo 00.00 UTC+2: 28 mm');
    serverTime = '2026-10-25T01:00:00Z';
    await page.reload();
    await expect(summary(page)).toHaveText('25.10. klo 03.00 UTC+2 – 26.10. klo 00.00 UTC+2: 23 mm');
  });

  test('Suomen keskiyö ilman uutta vastausta', async ({ page }) => {
    await freeze(page);
    const points = pointsBetween('2026-12-10T22:00:00Z', 25);
    let calls = 0;
    await page.route('**/api/weather/cottage', route => {
      calls++;
      return route.fulfill({ json: {
        ...api({ ...forecast, points }), serverTime: '2026-12-10T21:59:58Z',
        edited: { ...forecast, points, dailyPrecipitation: [{ date: '2026-12-11', amount: 24 }] }
      } });
    });
    await page.goto('/');
    await expect(page.getByText('2026-12-11: 24 mm')).toBeVisible();
    await expect(summary(page)).toHaveText('Päivässä ei ole jäljellä täysiä tunteja.');
    await page.clock.runFor(2000);
    await expect(page.getByText('2026-12-11: 24 mm')).toHaveCount(0);
    await expect(summary(page)).toHaveText('11.12. klo 00.00 UTC+2 – 12.12. klo 00.00 UTC+2: 24 mm');
    await page.clock.runFor(1000);
    await expect(summary(page)).toHaveText('11.12. klo 01.00 UTC+2 – 12.12. klo 00.00 UTC+2: 23 mm');
    expect(calls).toBe(1);
  });

  test('Editedin lähdetila HARMONIE-valinnalla ja hakuhäiriössä', async ({ page }) => {
    await freeze(page);
    const points = pointsBetween('2026-12-10T14:00:00Z', 9);
    let calls = 0;
    await page.route('**/api/weather/cottage', route => {
      calls++;
      return route.fulfill({ json: {
        ...api({ ...forecast, points }), serverTime: '2026-12-10T12:30:00Z',
        edited: { ...forecast, points, fetchError: calls > 1, fetchErrorAt: '2026-12-11T00:00:00Z',
          metadata: { ...forecast.metadata, analysisTime: '2026-12-09T23:30:00Z' } },
        harmonie: { ...forecast, points: pointsBetween('2026-12-10T14:00:00Z', 9, 7), fetchErrorAt: '2026-12-11T00:00:00Z',
          metadata: { ...forecast.metadata, analysisTime: '2026-12-10T11:30:00Z' } }
      } });
    });
    await page.goto('/');
    await page.getByLabel('HARMONIE', { exact: true }).check();
    await page.clock.runFor(60_000);
    await expect(page.getByText(/Edited-ennusteen haussa on häiriö/)).toBeVisible();
    await expect(summary(page)).toContainText('9 mm');
    await expect(page.locator('p').filter({ hasText: /Edited: Vanhentunut/ })).toContainText('Viiteaika: 10.12. klo 01.30 UTC+2');
    await expect(page.locator('p').filter({ hasText: /HARMONIE: Tuore/ })).toContainText('Viiteaika: 10.12. klo 13.30 UTC+2');
  });

  test('yhteyskatkossa kertymä etenee kellon mukana', async ({ page }) => {
    await freeze(page);
    const points = pointsBetween('2026-12-10T14:00:00Z', 9);
    let calls = 0;
    await page.route('**/api/weather/cottage', route => ++calls === 1
      ? route.fulfill({ json: { ...api({ ...forecast, points }), serverTime: '2026-12-10T12:30:00Z' } })
      : route.abort());
    await page.goto('/');
    await expect(summary(page)).toContainText('9 mm');
    await page.clock.fastForward('30:01');
    await expect(page.getByText(/tuoreutta ei voi varmistaa/)).toBeVisible();
    await expect(summary(page)).toHaveText('10.12. klo 16.00 UTC+2 – 11.12. klo 00.00 UTC+2: 8 mm');
  });
});
