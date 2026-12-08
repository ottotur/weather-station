# Design

## Context

Edited ja HARMONIE julkaistaan jo erillisinä lähteinä, ja selaimen valinta koskee vain tuulta. [Edited-muutoksen delta](../use-edited-cottage-forecast/specs/cottage-weather-forecast/spec.md) on kahden lähteen toteutuksen lähtökohta, vaikka pääspesifikaatio kuvaa vielä yhtä lähdettä. Tuntisateen [hakuvaatimus](specs/cottage-weather-forecast/spec.md) rakentuu sen päälle. Synkronoi tai arkistoi Edited-delta ennen tuntisadedeltan synkronointia, jotta kuuden kentän pyyntö jää voimaan.

## Goals / Non-Goals

**Goals:** Kuljeta sadearvo saman Edited-vastauksen ja välimuistin kautta nykyiseen JSON-rajapintaan ja tuntitaulukkoon. Laske kelpoisuus ja kattavuus palvelimella samalla kellolla.

**Non-Goals:** Erillinen sadehaku, sateen täydentäminen HARMONIEsta, uusi tilamalli tai vuorokausisumman laskenta.

## Decisions

1. **Valinnainen kenttä nykyiseen Edited-hakuun.** Lisää `Precipitation1h` `internal/fmi`-paketin Edited-parametreihin ja sallittuihin kenttiin. Hyödynnä nykyistä nimettyjen kenttäviitteiden ja XML-rakenteen validointia. Hyväksy sadearvoksi vain äärellinen, vähintään nollan suuruinen luku; puuttuva sarake tai yksittäinen epäkelpo arvo tarkoittaa puuttuvaa sadetta. Ristiriitainen kenttäviite tai rikkinäinen vastaus käsitellään nykyisen lähdevirhesäännön mukaan. Säilytä aika- ja rivivalidointi myös ohitettaville riveille. Ohita Editedissä kokonaan `NaN`-arvoista koostuva lähderivi vasta validoinnin jälkeen. Sade ei yksin tee vastauksesta julkaistavaa. Sama haku sitoo sateen muihin Edited-arvoihin ja niiden lähdetilaan.
2. **Tunnin rajat UTC:ssa.** Johda kertymäväli pisteen päättymisajasta `t`: alku on `t − 1 h`. Hyväksy tasatunnille osuva kelvollinen sadearvo sovitun lähdetulkinnan mukaiseksi tunniksi ilman vaatimusta edeltävän lähderivin löytymisestä. Älä päättele vajaata jaksoa pelkästä lähderivien aukosta tai ensimmäisen tai viimeisen rivin sijainnista. Jos lähde ilmaisee jakson alle tunnin mittaiseksi, jätä arvo pois. Rajapinnassa edellytä lisäksi `t − 1 h ≥ serverTime` ja `t ≤ serverTime + 48 h`; muutoin sadearvo on `null`, vaikka lämpötila tai tuuli näytetään. Täydestä tunnista ei leikata tai arvioida osaa. Rajapinta laskee kattavuuden julkaistuista sadearvoista, joten aikaikkunan muutos lyhentää kattavuutta ilman uutta FMI-hakua.
3. **Lisäävä välimuisti- ja API-muutos.** Välitä valinnainen sadearvo `internal/weather`-paketin mallin ja kopioinnin kautta Edited-välimuistiin. Säilytä lähteen muuten kelvollinen arvo välimuistissa sen alkuperäisellä aikaleimalla; liikkuva näyttöraja kuuluu API:in. Säilytä API:n versio 2: lisää vain Editediin `points[].precipitation` (luku tai `null`), `units.precipitation: "mm"` ja `coverage.precipitation` (viimeinen kelvollinen päättymisaika tai `null`). Käytä yhteiseen säätaulukkoon jo muodostuvia aukkorivejä puutteen näyttämiseen. HARMONIEn vastauksen rakennetta ei tarvitse muuttaa.
4. **Tuntiväli nykyisessä taulukossa.** Käytä `web/src/CottageWeather.svelte`-näkymässä nykyistä UTC-rivikohdistusta. Näytä Editedin sateen yhteydessä molemmat jakson rajat paikallisessa ajassa, myös päivämäärän tai UTC-siirtymän vaihtuessa. Käytä aina pisteen omia rajoja, älä johda niitä edellisen näytetyn rivin ajasta. Näytä sateen oma kattavuus nykyisten lähdetietojen yhteydessä tuulivalinnasta riippumatta.

## Risks / Trade-offs

- **Aineisto ei välttämättä merkitse vajautta erikseen.** Tallenna rajattu Edited-näyte, jossa ovat nykyiset Edited-kentät ja `Precipitation1h`. Tarkastele hakuikkunan reunoja ja lähituntien ja pidemmän ennusteen rajaa. Näytteen kattavuus ei yksin todista tuntemattoman lähdekoodauksen merkitystä. Dokumentoi poikkeamat; älä muuta sovittua tulkintaa tai täytä puuttuvia arvoja hiljaisesti.
- **Kellonsiirto voi toistaa tai ohittaa paikallisen kellonajan.** Laske aina ensin 60 minuuttia UTC:ssa ja muunna sen jälkeen kumpikin pää samaan paikalliseen aikavyöhykkeeseen.

## Migration Plan

Nykyinen Edited-välimuisti pysyy luettavana; puuttuva sadekenttä tulkitaan puuttuvaksi arvoksi. Takaisin siirryttäessä aiempi versio voi sivuuttaa uuden kentän. Palvelin ja selain voidaan julkaista yhdessä; päivitetty selain käsittelee myös vanhemman vastauksen ilman sadekenttää.
