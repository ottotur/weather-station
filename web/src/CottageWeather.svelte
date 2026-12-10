<script lang="ts">
  import { onMount } from 'svelte';
  import { weatherSymbols } from './weatherSymbols';

  type Field = 'temperature' | 'windSpeed' | 'windGust' | 'windDirection';
  type Point = { time: string; weatherSymbol: number | null; precipitation?: number | null; feelsLike?: number | null } & Record<Field, number | null>;
  type Source = {
    status: string;
    fetchError: boolean;
    fetchErrorAt: string;
    attempt: { result: string; errorCode: string | null };
    metadata: { analysisTime: string; resultTime: string; fetchedAt: string } | null;
    coverage: Record<Field | 'weatherSymbol', string | null> & { feelsLike?: string | null };
    points: Point[];
    dailyPrecipitation?: { date: string; amount: number }[];
  };
  type Forecast = {
    schemaVersion: number;
    serverTime: string;
    requested: { latitude: number; longitude: number; name?: string };
    edited: Source;
    harmonie: Source;
  };
  type SourceKey = 'edited' | 'harmonie';
  type WindChoice = SourceKey | 'both';
  const names: Record<SourceKey, string> = { edited: 'Edited', harmonie: 'HARMONIE' };
  const fields: { key: Field; name: string; unit: string }[] = [
    { key: 'temperature', name: 'Lämpötila', unit: '°C' },
    { key: 'windSpeed', name: 'Keskituuli', unit: 'm/s' },
    { key: 'windGust', name: 'Puuska', unit: 'm/s' },
    { key: 'windDirection', name: 'Tulosuunta', unit: '°' }
  ];
  const date = new Intl.DateTimeFormat('fi-FI', {
    timeZone: 'Europe/Helsinki', day: 'numeric', month: 'numeric',
    hour: '2-digit', minute: '2-digit', timeZoneName: 'shortOffset'
  });
  const formatTime = (value: string) => date.format(new Date(value));
  const localDay = new Intl.DateTimeFormat('sv-SE', { timeZone: 'Europe/Helsinki', year: 'numeric', month: '2-digit', day: '2-digit' });
  const valueText = (value: number | null) => value === null ? 'Puuttuu' : value.toLocaleString('fi-FI', { maximumFractionDigits: 2 });
  const rainValue = (point: Point | undefined) => {
    if (!point || point.precipitation == null || !Number.isFinite(point.precipitation) || point.precipitation < 0) return null;
    const end = Date.parse(point.time);
    const hour = 3_600_000;
    const currentHourStart = Math.floor(currentTime / hour) * hour;
    const windowEnd = currentTime + 48 * hour;
    const isHourly = end % hour === 0;
    const startsInWindow = end - hour >= currentHourStart;
    const endsInWindow = end <= windowEnd;
    if (!Number.isFinite(end) || !isHourly || !startsInWindow || !endsInWindow) return null;
    return point.precipitation;
  };
  const rainInterval = (value: string) => `${formatTime(new Date(Date.parse(value) - 3_600_000).toISOString())} – ${formatTime(value)}`;
  let data: Forecast | null = $state(null);
  let loading = $state(true);
  let disconnected = $state(false);
  let currentTime = $state(0);
  let elapsedTime = $state(0);
  let receivedAt = 0;
  let pending = false;
  let choice: WindChoice = $state('both');
  let visibleSources: SourceKey[] = $derived(choice === 'both' ? ['edited', 'harmonie'] : [choice]);
  let dailyRain = $derived.by(() => (data?.edited.dailyPrecipitation ?? []).filter(day => day.date > localDay.format(new Date(currentTime))));
  let remainingRain = $derived.by(() => {
    if (!data) return null;
    const hour = 3_600_000;
    const base = Date.parse(data.serverTime);
    // Date.parse truncates sub-millisecond digits; preserve them independently
    // so floating-point rounding of the Unix timestamp cannot erase them.
    const fraction = data.serverTime.match(/\.(\d+)(?:Z|[+-]\d\d:\d\d)$/i)?.[1] ?? '';
    const subMillisecond = fraction.length > 3 ? Number(`0.${fraction.slice(3)}`) : 0;
    const hourBase = Math.floor(base / hour) * hour;
    const withinHour = base - hourBase + elapsedTime;
    const fullHours = Math.floor(withinHour / hour);
    const remainder = withinHour - fullHours * hour;
    const start = hourBase + (fullHours + (remainder > 0 || subMillisecond > 0 ? 1 : 0)) * hour;
    const today = localDay.format(new Date(currentTime));
    if (localDay.format(new Date(start)) !== today) return { kind: 'empty' as const };

    let end = start;
    while (localDay.format(new Date(end)) === today) end += hour;
    const points = new Map<number, Point[]>();
    for (const point of data.edited.points) {
      const time = Date.parse(point.time);
      const matches = points.get(time) ?? [];
      matches.push(point);
      points.set(time, matches);
    }
    let amount = 0;
    for (let time = start + hour; time <= end; time += hour) {
      const matches = points.get(time);
      if (!matches || matches.length !== 1 || rainValue(matches[0]) === null) {
        return { kind: 'missing' as const, start, end };
      }
      amount += matches[0].precipitation!;
    }
    return { kind: 'available' as const, start, end, amount };
  });
  let rows = $derived.by(() => {
    if (!data) return [];
    const points = new Map<number, { time: string; edited?: Point; harmonie?: Point }>();
    // Edited supplies temperature and symbols even when its wind is hidden.
    for (const source of ['edited', ...visibleSources.filter(s => s !== 'edited')] as SourceKey[]) {
      for (const point of data[source].points) {
        const time = Date.parse(point.time);
        if (time < currentTime || time > currentTime + 48 * 3_600_000) continue;
        const row = points.get(time) ?? { time: point.time };
        row[source] = point;
        points.set(time, row);
      }
    }
    const ordered = [...points.entries()].sort(([a], [b]) => a - b);
    const result: { time: string; edited?: Point; harmonie?: Point }[] = [];
    for (const [time, row] of ordered) {
      if (result.length) {
        const hour = 3_600_000;
        const previous = Date.parse(result[result.length - 1].time);
        if (time - previous > hour) {
          for (let gap = Math.floor(previous / hour) * hour + hour; gap < time; gap += hour) {
            result.push({ time: new Date(gap).toISOString() });
          }
        }
      }
      result.push(row);
    }
    return result;
  });
  const displayStatus = (source: Source) => {
    if (source.status === 'fresh' && source.metadata && currentTime - Date.parse(source.metadata.analysisTime) > 12 * 3_600_000) return 'stale';
    return source.status;
  };
  const fetchError = (source: Source) => source.fetchError || currentTime >= Date.parse(source.fetchErrorAt);
  const formatCoverage = (value: string | null | undefined) => {
    if (!value || !(Date.parse(value) >= currentTime)) return 'ei tulevia arvoja';
    return `viimeinen arvo ${formatTime(value)}${Date.parse(value) < currentTime + 48 * 3_600_000 ? ' (alle 48 h)' : ''}`;
  };
  const coverageText = (source: Source, field: Field | 'weatherSymbol') => formatCoverage(source.coverage[field]);
  const rainCoverage = (source: Source) => {
    const times = source.points.filter(point => rainValue(point) !== null).map(point => Date.parse(point.time));
    if (!times.length) return 'ei tulevia arvoja';
    return formatCoverage(new Date(Math.max(...times)).toISOString());
  };
  const updateTime = () => {
    if (data) {
      elapsedTime = Math.max(0, performance.now() - receivedAt);
      currentTime = Date.parse(data.serverTime) + elapsedTime;
    }
  };
  async function refresh() {
    if (pending) return;
    pending = true;
    const controller = new AbortController();
    const timeout = window.setTimeout(() => controller.abort(), 10_000);
    try {
      const response = await fetch('/api/weather/cottage', { cache: 'no-store', signal: controller.signal });
      if (!response.ok) throw new Error('Palvelinvirhe');
      data = await response.json() as Forecast;
      receivedAt = performance.now();
      updateTime();
      disconnected = false;
    } catch {
      disconnected = true;
    } finally {
      clearTimeout(timeout);
      loading = false;
      pending = false;
    }
  }
  onMount(() => {
    try {
      const saved = localStorage.getItem('cottage-wind-source');
      if (saved === 'edited' || saved === 'harmonie' || saved === 'both') choice = saved;
    } catch { /* Storage is optional. */ }
    void refresh();
    const timer = window.setInterval(refresh, 60_000);
    const clock = window.setInterval(updateTime, 1_000);
    const visibility = () => { if (document.visibilityState === 'visible') { updateTime(); void refresh(); } };
    document.addEventListener('visibilitychange', visibility);
    return () => { clearInterval(timer); clearInterval(clock); document.removeEventListener('visibilitychange', visibility); };
  });
  function setChoice(value: WindChoice) {
    choice = value;
    try { localStorage.setItem('cottage-wind-source', value); } catch { /* Storage is optional. */ }
  }
</script>

<section aria-labelledby="cottage-weather-title">
  <h2 id="cottage-weather-title">{data?.requested?.name ?? 'Mökkisää'}</h2>
  <p>Testipiste{#if data?.requested}{' '}{data.requested.latitude.toFixed(6)}, {data.requested.longitude.toFixed(6)}{/if} · säämallin ennuste</p>
  {#if loading}<p role="status">Ladataan sääennustetta…</p>{/if}
  {#if disconnected}<p role="status">Sääennusteen yhteys paikalliseen palvelimeen katkesi. Viimeksi saadun tiedon tuoreutta ei voi varmistaa.</p>{/if}
  {#if data}
    <fieldset>
      <legend>Tuuliennusteen lähde</legend>
      {#each [{ value: 'edited', label: 'Edited' }, { value: 'harmonie', label: 'HARMONIE' }, { value: 'both', label: 'Molemmat' }] as option}
        <label><input type="radio" name="wind-source" value={option.value} checked={choice === option.value} onchange={() => setChoice(option.value as WindChoice)} /> {option.label}</label>
      {/each}
    </fieldset>
    {#each ['edited', 'harmonie'] as key}
      {@const sourceKey = key as SourceKey}
      {@const source = data[sourceKey]}
      {@const status = displayStatus(source)}
      <p>{names[sourceKey]}: {disconnected ? 'Viimeksi saatu sääennuste' : ({ fresh: 'Tuore', stale: 'Vanhentunut', missing: 'Puuttuu', invalid: 'Virheellinen malliaika' }[status] ?? status)}.
        Viiteaika: {source.metadata ? formatTime(source.metadata.analysisTime) : 'Puuttuu'}.</p>
      {#if fetchError(source)}<p>{names[sourceKey]}-ennusteen haussa on häiriö; viimeinen kelvollinen ennuste säilytetään.</p>{/if}
      {#if source.attempt.errorCode === 'cache_durability_uncertain'}<p>{names[sourceKey]}: tallennuksen pysyvyys on epävarma.</p>{/if}
    {/each}
    <h3>Editedin sade-ennuste päivän jäljellä oleville täysille tunneille</h3>
    {#if remainingRain?.kind === 'empty'}
      <p>Päivässä ei ole jäljellä täysiä tunteja.</p>
    {:else if remainingRain}
      <p>{formatTime(new Date(remainingRain.start).toISOString())} – {formatTime(new Date(remainingRain.end).toISOString())}:
        {#if remainingRain.kind === 'available'}{remainingRain.amount.toLocaleString('fi-FI', { maximumSignificantDigits: 15 })} mm{:else}Ennustettua sadekertymää ei ole saatavilla.{/if}</p>
    {/if}
    <h3>Editedin ennustettu vuorokausisadekertymä</h3>
    {#if dailyRain.length}
      <ul>
        {#each dailyRain as day}
          <li>{day.date}: {day.amount.toLocaleString('fi-FI', { maximumFractionDigits: 20 })} mm</li>
        {/each}
      </ul>
    {:else}
      <p>Täysien tulevien vuorokausien sadekertymiä ei ole saatavilla.</p>
    {/if}
    {#if rows.length === 0}<p>Voimassa olevia sääennustearvoja ei ole saatavilla.</p>{/if}
    <h3>Ennusteen kattavuus</h3>
    <p>Kattavuus voi olla alle 48 tuntia; puuttuvia arvoja tai tunteja ei arvioida.</p>
    <p>Tuntisade kuvaa koko tunnin ennustettua sademäärää myös kuluvan tunnin aikana.</p>
    <ul>
      <li>Edited Lämpötila: {coverageText(data.edited, 'temperature')}</li>
      <li>Edited Tuntuu kuin: {formatCoverage(data.edited.coverage.feelsLike)}</li>
      <li>Edited Säätila: {coverageText(data.edited, 'weatherSymbol')}</li>
      <li>Edited Tuntisade: {rainCoverage(data.edited)}</li>
      {#each visibleSources as key}
        {#each fields.filter(field => field.key !== 'temperature') as field}
          <li>{names[key]} {field.name}: {coverageText(data[key], field.key)}</li>
        {/each}
      {/each}
    </ul>
    {#if rows.length}
      <!-- svelte-ignore a11y_no_noninteractive_tabindex: keyboard users need to scroll the wide table -->
      <div class="table-scroll" role="region" aria-label="Sääennusteen tuntitaulukko" tabindex="0">
        <table>
          <caption>Sääennuste tunneittain · aika Suomessa</caption>
          <thead><tr><th scope="col">Aika</th><th scope="col">Säätila</th><th scope="col">Lämpötila (°C)</th><th scope="col">Tuntuu kuin (°C)</th>{#each visibleSources as key}{#each fields.filter(field => field.key !== 'temperature') as field}<th scope="col">{names[key]} {field.name} ({field.unit})</th>{/each}{/each}<th scope="col">Edited Tuntisade (mm)</th></tr></thead>
          <tbody>
            {#each rows as row}
              <tr><th scope="row">{formatTime(row.time)}</th>
                <td>{#if row.edited?.weatherSymbol != null && Object.hasOwn(weatherSymbols, row.edited.weatherSymbol)}
                  <img src={`/weather-symbols/${row.edited.weatherSymbol}.svg`} alt="" width="32" height="32" />
                  {weatherSymbols[row.edited.weatherSymbol]}
                {:else}Puuttuu{/if}</td>
                <td>{valueText(row.edited?.temperature ?? null)}</td>
                <td>{#if row.edited?.feelsLike != null && Number.isFinite(row.edited.feelsLike)}{valueText(row.edited.feelsLike)}{:else}Puuttuu{/if}</td>
                {#each visibleSources as key}
                  {#each fields.filter(field => field.key !== 'temperature') as field}
                    <td>{valueText(row[key]?.[field.key] ?? null)}{#if field.key === 'windDirection' && row[key]?.windDirection === 180}{' etelästä'}{/if}</td>
                  {/each}
                {/each}
                <td class="rain">{#if rainValue(row.edited) !== null}{rainInterval(row.time)}: {valueText(rainValue(row.edited))} mm{:else}Puuttuu{/if}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  {/if}
  <p>Keskituuli ja suunta ovat tunnin keskiarvoja. Editedin puuska on tunnin suurin puuska; HARMONIEn puuska on tunnin suurin kolmen sekunnin keskituuli.</p>
  <p>Lähde: Ilmatieteen laitoksen avoin data — Edited-ennuste ja HARMONIE (MEPS) -pistesääennuste,
    <a href="https://creativecommons.org/licenses/by/4.0/" aria-label="Sääennusteen lisenssi CC BY 4.0">CC BY 4.0</a>.</p>
</section>

<style>
  section { background: white; padding: 1rem; margin: 1rem 0; border-radius: .5rem; }
  .table-scroll { max-width: 100%; overflow-x: auto; }
  table { border-collapse: collapse; width: 100%; }
  caption { text-align: left; padding: .5rem 0; }
  th, td { padding: .5rem; border-bottom: 1px solid #aabcc5; text-align: left; white-space: nowrap; }
  td img { vertical-align: middle; }
  td.rain { white-space: normal; min-width: 13rem; max-width: 13rem; }
</style>
