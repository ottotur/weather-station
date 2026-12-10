<script lang="ts">
  import { onMount } from 'svelte';

  type Point = { time: string; height: number | null; direction: number | null };
  type Response = {
    serverTime: string;
    requested: { name: string; latitude: number; longitude: number } | null;
    status: string;
    fetchError: boolean;
    metadata: { analysisTime: string; resultTime: string; fetchedAt: string } | null;
    points: Point[];
  };
  let data: Response | null = $state(null);
  let disconnected = $state(false);
  let loading = $state(true);
  let currentTime = $state(0);
  let receivedAt = 0;
  let pending = false;
  const hour = 3_600_000;
  const date = new Intl.DateTimeFormat('fi-FI', {
    timeZone: 'Europe/Helsinki', day: 'numeric', month: 'numeric',
    hour: '2-digit', minute: '2-digit', timeZoneName: 'shortOffset'
  });
  const formatTime = (time: string) => date.format(new Date(time));
  const height = (value: number | null | undefined) => value == null ? 'Puuttuu' : `${value.toLocaleString('fi-FI', { maximumFractionDigits: 3 })} m`;
  const direction = (value: number | null | undefined) => {
    if (value == null) return 'Puuttuu';
    const names = ['pohjoisesta', 'koillisesta', 'idästä', 'kaakosta', 'etelästä', 'lounaasta', 'lännestä', 'luoteesta'];
    return `${value}° ${names[Math.round(value / 45) % 8]}`;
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
      const response = await fetch('/api/weather/offshore', { cache: 'no-store', signal: controller.signal });
      if (!response.ok) throw new Error('Palvelinvirhe');
      data = await response.json() as Response;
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
  let rows = $derived.by(() => {
    if (!data) return [];
    const start = Math.floor(currentTime / hour) * hour;
    return data.points.filter(p => Date.parse(p.time) >= start && Date.parse(p.time) <= currentTime + 48 * hour);
  });
  let current = $derived(rows.find(p => Date.parse(p.time) === Math.floor(currentTime / hour) * hour));
  let heightEnd = $derived(rows.filter(p => p.height != null).at(-1)?.time);
  let directionEnd = $derived(rows.filter(p => p.direction != null).at(-1)?.time);
  let forecastStatus = $derived.by(() => {
    if (!data || !heightEnd || data.status === 'missing') return 'Puuttuu';
    if (data.status === 'invalid' || !data.metadata || Date.parse(data.metadata.analysisTime) > currentTime) return 'Virheellinen malliaika';
    if (data.status === 'stale' || currentTime - Date.parse(data.metadata.analysisTime) > 12 * hour) return 'Vanhentunut';
    return 'Tuore';
  });
</script>

<section aria-labelledby="offshore-title">
  <h2 id="offshore-title">Ulapan aallokkoennuste</h2>
  {#if loading}<p role="status">Ladataan aallokkoennustetta…</p>{/if}
  {#if disconnected}<p role="status">Yhteys paikalliseen aallokkorajapintaan katkesi. Viimeksi saatu ennuste säilyy näkyvissä.</p>{/if}
  {#if data}
    {#if !data.requested}
      <p>Ulappapistettä ei ole asetettu.</p>
    {:else}
      <p>{data.requested.name} · Ilmatieteen laitoksen WAM-ennuste</p>
      {#if data.metadata}
        <p>{forecastStatus} · Mallin viiteaika {formatTime(data.metadata.analysisTime)} · Tulosaika {formatTime(data.metadata.resultTime)} · Haettu {formatTime(data.metadata.fetchedAt)}</p>
      {/if}
      {#if data.fetchError}<p>WAM-ennusteen haussa on häiriö; viimeinen kelvollinen ennuste säilytetään.</p>{/if}
      {#if !heightEnd}<p>Voimassa olevaa aallokkoennustetta ei ole saatavilla.</p>{/if}
      <h3>Kuluvan tunnin ennuste</h3>
      <p>{formatTime(new Date(Math.floor(currentTime / hour) * hour).toISOString())}: {height(current?.height)} · {direction(current?.direction)}</p>
      <p>Merkitsevä aallonkorkeus kuvaa aallokkoa kokonaisuutena, ei korkeinta yksittäistä aaltoa.</p>
      <p>Korkeuden viimeinen arvo: {heightEnd ? formatTime(heightEnd) : 'Puuttuu'}; suunnan viimeinen arvo: {directionEnd ? formatTime(directionEnd) : 'Puuttuu'}.</p>
      <details>
        <summary>Aallokko tunneittain</summary>
        <table>
          <caption>Aika Suomessa</caption>
          <thead><tr><th>Aika</th><th>Merkitsevä aallonkorkeus</th><th>Tulosuunta</th></tr></thead>
          <tbody>{#each rows as row}<tr><td>{formatTime(row.time)}</td><td>{height(row.height)}</td><td>{direction(row.direction)}</td></tr>{/each}</tbody>
        </table>
      </details>
    {/if}
  {/if}
  <p>Lähde: Ilmatieteen laitos, avoin data, <a href="https://creativecommons.org/licenses/by/4.0/" aria-label="Aallokkoennusteen lisenssi CC BY 4.0">CC BY 4.0</a>.</p>
</section>

<style>
  section { background: white; padding: 1rem; margin: 1rem 0; border-radius: .5rem; }
  table { width: 100%; border-collapse: collapse; }
  th, td { padding: .5rem; border-bottom: 1px solid #aabcc5; text-align: left; }
</style>
