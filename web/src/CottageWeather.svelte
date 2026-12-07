<script lang="ts">
  import { onMount } from 'svelte';
  import { weatherSymbols } from './weatherSymbols';

  type Field = 'temperature' | 'windSpeed' | 'windGust' | 'windDirection';
  type Point = { time: string; weatherSymbol: number | null } & Record<Field, number | null>;
  type Forecast = {
    serverTime: string;
    requested: { latitude: number; longitude: number };
    status: string;
    fetchError: boolean;
    fetchErrorAt: string;
    attempt: { result: string; errorCode: string | null };
    metadata: { analysisTime: string; resultTime: string; fetchedAt: string } | null;
    coverage: Record<Field | 'weatherSymbol', string | null>;
    points: Point[];
  };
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
  const valueText = (value: number | null) => value === null ? 'Puuttuu' : value.toLocaleString('fi-FI', { maximumFractionDigits: 2 });
  let data: Forecast | null = $state(null);
  let loading = $state(true);
  let disconnected = $state(false);
  let currentTime = $state(0);
  let receivedAt = 0;
  let pending = false;
  let visiblePoints: Point[] = $derived.by(() => data?.points.filter(point => Date.parse(point.time) >= currentTime) ?? []);
  let displayStatus = $derived.by(() => {
    if (!data) return 'missing';
    if (data.status === 'fresh' && data.metadata && currentTime - Date.parse(data.metadata.analysisTime) > 12 * 3_600_000) return 'stale';
    return data.status;
  });
  let fetchError = $derived.by(() => data !== null && (data.fetchError || currentTime >= Date.parse(data.fetchErrorAt)));
  const visibleCoverage = (field: Field | 'weatherSymbol') => {
    const value = data?.coverage[field] ?? null;
    return value && Date.parse(value) >= currentTime ? value : null;
  };
  const updateTime = () => {
    if (data) currentTime = Date.parse(data.serverTime) + Math.max(0, performance.now() - receivedAt);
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
    void refresh();
    const timer = window.setInterval(refresh, 60_000);
    const clock = window.setInterval(updateTime, 1_000);
    const visibility = () => { if (document.visibilityState === 'visible') { updateTime(); void refresh(); } };
    document.addEventListener('visibilitychange', visibility);
    return () => { clearInterval(timer); clearInterval(clock); document.removeEventListener('visibilitychange', visibility); };
  });
</script>

<section aria-labelledby="cottage-weather-title">
  <h2 id="cottage-weather-title">Testimökin sää- ja tuuliennuste</h2>
  <p>Testipiste{#if data?.requested}{' '}{data.requested.latitude.toFixed(6)}, {data.requested.longitude.toFixed(6)}{/if} · säämallin ennuste</p>
  {#if loading}<p role="status">Ladataan sääennustetta…</p>{/if}
  {#if disconnected}<p role="status">Sääennusteen yhteys paikalliseen palvelimeen katkesi. Viimeksi saadun tiedon tuoreutta ei voi varmistaa.</p>{/if}
  {#if data}
    <p>{disconnected ? 'Viimeksi saatu sääennuste' : ({ fresh: 'Tuore', stale: 'Vanhentunut', missing: 'Puuttuu', invalid: 'Virheellinen malliaika' }[displayStatus] ?? displayStatus)}</p>
    {#if fetchError}<p>Sääennusteen haussa on häiriö; viimeinen kelvollinen ennuste säilytetään.</p>{/if}
    {#if data.attempt.errorCode === 'cache_durability_uncertain'}<p>Tallennuksen pysyvyys on epävarma.</p>{/if}
    {#if data.metadata}<p>Mallin viiteaika {formatTime(data.metadata.analysisTime)}.</p>{/if}
    {#if visiblePoints.length === 0}<p>Voimassa olevia sääennustearvoja ei ole saatavilla.</p>{/if}
    <h3>Ennusteen kattavuus</h3>
    <p>Kattavuus voi olla alle 48 tuntia; puuttuvia arvoja tai tunteja ei arvioida.</p>
    <ul>
      {#each fields as field}
        <li>{field.name}: {visibleCoverage(field.key) ? `viimeinen arvo ${formatTime(visibleCoverage(field.key)!)}${Date.parse(visibleCoverage(field.key)!) < currentTime + 48 * 3_600_000 ? ' (alle 48 h)' : ''}` : 'ei tulevia arvoja'}</li>
      {/each}
      <li>Säätila: {visibleCoverage('weatherSymbol') ? `viimeinen arvo ${formatTime(visibleCoverage('weatherSymbol')!)}${Date.parse(visibleCoverage('weatherSymbol')!) < currentTime + 48 * 3_600_000 ? ' (alle 48 h)' : ''}` : 'ei tulevia arvoja'}</li>
    </ul>
    {#if visiblePoints.length}
      <!-- svelte-ignore a11y_no_noninteractive_tabindex: keyboard users need to scroll the wide table -->
      <div class="table-scroll" role="region" aria-label="Sääennusteen tuntitaulukko" tabindex="0">
        <table>
          <caption>Sääennuste tunneittain · aika Suomessa</caption>
          <thead><tr><th scope="col">Aika</th><th scope="col">Säätila</th>{#each fields as field}<th scope="col">{field.name} ({field.unit})</th>{/each}</tr></thead>
          <tbody>
            {#each visiblePoints as point}
              <tr><th scope="row">{formatTime(point.time)}</th>
                <td>{#if point.weatherSymbol != null && Object.hasOwn(weatherSymbols, point.weatherSymbol)}
                  <img src={`/weather-symbols/${point.weatherSymbol}.svg`} alt="" width="32" height="32" />
                  {weatherSymbols[point.weatherSymbol]}
                {:else}Puuttuu{/if}</td>
                {#each fields as field}
                  <td>{valueText(point[field.key])}{#if field.key === 'windDirection' && point.windDirection === 180}{' etelästä'}{/if}</td>
                {/each}
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  {/if}
  <p>Keskituuli ja suunta ovat tunnin keskiarvoja. Puuska on tunnin suurin kolmen sekunnin keskituuli.</p>
  <p>Lähde: Ilmatieteen laitoksen avoin data — HARMONIE (MEPS) -pistesääennuste,
    <a href="https://creativecommons.org/licenses/by/4.0/" aria-label="Sääennusteen lisenssi CC BY 4.0">CC BY 4.0</a>.</p>
</section>

<style>
  section { background: white; padding: 1rem; margin: 1rem 0; border-radius: .5rem; }
  .table-scroll { max-width: 100%; overflow-x: auto; }
  table { border-collapse: collapse; width: 100%; }
  caption { text-align: left; padding: .5rem 0; }
  th, td { padding: .5rem; border-bottom: 1px solid #aabcc5; text-align: left; white-space: nowrap; }
  td img { vertical-align: middle; }
</style>
