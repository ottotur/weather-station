# Paikalliset rajapinnat

## Haminan vedenkorkeus

`GET /api/water-level/hamina` vastaa JSON-tilakuvalla myös silloin, kun aineistoa
ei ole. Vastauksen `Cache-Control` on `no-store`. Selain ei hae FMI:ltä.

Esimerkki tyhjästä havainnosta:

```json
{
  "status": "missing",
  "data": null,
  "attempt": {"lastAttemptAt": null, "result": "pending", "errorCode": null}
}
```

Vastauksen juuritasolla ovat `schemaVersion`, `serverTime`, `station`, `unit`,
`datum`, `observation`, `forecast`, `summary`, `summaryReason` ja `source`.
Havainnon `data` sisältää `valueCm`, `observedAt`, `resultTime` ja `fetchedAt`.
Vanhoista välimuistitiedostoista, joihin tulosaikaa ei tallennettu, luetun
havainnon `resultTime` on `null`: sitä ei päätellä mittaus- tai hakuajasta.
Ennusteen
`data` sisältää `analysisTime`, `resultTime`, `fetchedAt`, `unitStatus` ja
viimeisen äärellisen arvon ajan `lastValidAt`. `analysisTime` on mallin
viiteaika, ei varmennettu julkaisuaika; `unitStatus: assumed-cm` on käyttäjän
hyväksymä yksikköoletus.

`forecast.points` sisältää enintään tulevan 48 tunnin pisteet. Puuttuva arvo
on `null`. `lastShownAt` on näytetyn jakson viimeinen äärellinen aika ja
`hasFutureValues` kertoo, onko tulevia arvoja. Tuoreus (`fresh`, `stale`,
`missing`) ja viimeisen yrityksen tulos ovat toisistaan riippumattomia.

Esimerkiksi tuore havainto voi säilyä käytössä hakuvirheestä huolimatta:

```json
{
  "status": "fresh",
  "data": {"valueCm": 32.1, "observedAt": "2026-11-16T18:00:00Z", "resultTime": "2026-11-16T18:00:00Z", "fetchedAt": "2026-11-16T18:01:00Z"},
  "attempt": {"lastAttemptAt": "2026-11-16T18:10:00Z", "result": "error", "errorCode": "source_error"}
}
```

`cache_error` tarkoittaa tallennusvirhettä ennen pysyvää julkaisua ja
`cache_durability_uncertain` korvauksen jälkeistä hakemistosynkronoinnin
virhettä; jälkimmäisessä levyllä voi olla uusi tiedosto vaikka muistissa on
vanha aineisto. `unit_metadata_error` tarkoittaa, että lähteen ilmoittama
yksikkö on ristiriitainen tai tuntematon; aiempi tarkistettu aineisto säilyy.
`summary` on `null`, jos vertailua ei voida tehdä; syy on
`summaryReason`-kentässä. Muuten `rise` ja `fall` sisältävät `changeCm` ja
`at` (nollamuutoksella `at: null`), ja `hasGaps` varoittaa sisäisistä aukoista.

## Testimökin sääennuste

`GET /api/weather/cottage` palauttaa erillisen JSON-tilakuvan ja
`Cache-Control: no-store`. Selain ei hae FMI:ltä. Piste
`requested.latitude=60.434318`, `requested.longitude=26.687825` on testipiste,
ei lopulliseksi hyväksytty mökkipaikka.

Version 2 juurikentät ovat `schemaVersion: 2`, `serverTime`, `requested`,
`edited` ja `harmonie`. Molemmat lähdeoliot sisältävät erikseen kentät `units`,
`status`, `fetchError`, `fetchErrorAt`, `attempt`, `metadata`, `coverage`,
`points` ja `source`. Edited sisältää lämpötilan, sääsymbolin ja tuntisateen sekä tuulen;
HARMONIE sisältää vain tuulen, eikä sen arvoja käytetä Editedin aukkojen
täyttämiseen. HARMONIEn lämpötila ja sääsymboli ovat aina `null`.
Yksiköt ovat `temperature: degC`, `windSpeed: m/s`, `windGust: m/s` ja
`windDirection: deg` sekä `weatherSymbol: index`. Editedin `precipitation`
on millimetreinä (`mm`), ilman kerrointa. Suunta kertoo mistä tuuli tulee; 0° ei ole varmennettu
tyynikoodi. Aikaleimat ovat UTC:ssa.

`metadata` on `null`, ellei ennustetta ole. Muuten `returned` sisältää
palautetun pisteen, `analysisTime` malliajon viiteajan, `resultTime` lähteen
tulosajan ja `fetchedAt` onnistuneen haun ajan. Niitä ei pidä sekoittaa
keskenään tai väittää julkaisuaikatauluksi.

`status` on `missing`, `fresh`, `stale` tai `invalid` (tulevaisuuden
malliaika). Täsmälleen 12 tunnin ikäinen ajo on vielä tuore. `fetchError`
on erillinen: viimeisin epäonnistuminen näkyy heti ja vähintään kahden tunnin
kuluttua viimeisestä onnistumisesta tai, jos onnistumista ei ole,
käynnistyksestä. `attempt` kertoo viimeisimmän yrityksen ajan, `pending`-,
`success`- tai `error`-tuloksen sekä mahdollisen `source_error`-,
`cache_error`- tai `cache_durability_uncertain`-koodin. Viimeinen tarkoittaa,
että korvattu tiedosto voi näkyä levyllä vaikka vanha ennuste säilyi muistissa.
`fetchErrorAt` on UTC-aikaraja, jolloin kahden tunnin häiriöraja täyttyy:
viimeisestä onnistuneesta hausta tai ilman sitä palvelimen käynnistyksestä.
Viimeisimmän yrityksen virhe ilmoitetaan heti, myös ennen tätä rajaa.

`points` sisältää ajat `serverTime ≤ time ≤ serverTime + 48 h`, myös puuttuvat
kentät `null`-arvoina. Lähdeaikojen välisiin kokonaisiin tunteihin lisätään
null-rivejä aukkojen näyttämiseksi, kun lähdepisteiden väli ylittää tunnin:
ne eivät ole lähteen palauttamia arvoja.
Editedin kahden lähdepisteen välinen aukkorivi säilyy myös silloin, kun
edellinen piste on jo poistunut näyttöikkunasta. Ensimmäistä lähdepistettä
edeltäviä tunteja ei päätellä puuttuviksi. Editedin aukkorivit kohdistetaan
UTC-tasatunneille, vaikka niiden välissä olisi tasatunnista poikkeava
lähdepiste; lähdepisteen muut kelvolliset tiedot säilyvät.
`coverage` kertoo kullekin kentälle viimeisen **näytettävän** äärellisen arvon
ajan tai `null`. Ajan kuluminen voi lyhentää kattavuutta ilman uutta hakua.
Editedin `precipitation` on edeltävän täyden tunnin määrä, jonka UTC-loppuaika
on pisteen aika. Vain tasatunneille päättyvät jaksot, jotka mahtuvat kuluvan
UTC-tunnin alusta palvelinaikaan + 48 h ulottuvaan ikkunaan, palautetaan
numeroina; muut ovat `null`. Kuluva tunti näkyy päättymiseensä asti, ja sen
arvo kuvaa koko tuntia, ei jäljellä olevan ajan sadetta. Aito
nolla on numero. Sateelle ei lisätä omia rivejä.
Editedin `dailyPrecipitation` sisältää aikajärjestyksessä vain täydet tulevat
Suomen kalenterivuorokaudet: `date` on `YYYY-MM-DD` ja `amount` on ennustettu
millimetrimäärä ilman esityspyöristystä. Päivä edellyttää jokaista sen 23, 24
tai 25 yksilöllisestä tuntijaksosta. Jos päiviä ei ole, kenttä on `[]`;
sateeton täysi päivä saa numeerisen arvon `0`. HARMONIE ei sisällä kenttää.
Rajapintatestin ensimmäinen Edited-piste esimerkiksi on
`{"time":"2026-12-08T00:00:00Z","temperature":5,"windSpeed":null,"windGust":null,"windDirection":null,"weatherSymbol":null,"precipitation":0.3,"feelsLike":null}`.

Esimerkki, jossa vain Edited on käytettävissä (yksiköt ja lähdemerkinnät
lyhennetty esimerkissä):

```json
{
  "schemaVersion": 2,
  "serverTime": "2026-11-17T18:00:00Z",
  "requested": {"latitude": 60.434318, "longitude": 26.687825},
  "edited": {
    "units": {"temperature": "degC", "windSpeed": "m/s", "windGust": "m/s", "windDirection": "deg", "weatherSymbol": "index", "precipitation": "mm"},
    "status": "fresh", "fetchError": false, "fetchErrorAt": "2026-11-17T20:00:00Z",
    "attempt": {"lastAttemptAt": "2026-11-17T18:00:00Z", "result": "success", "errorCode": null},
    "metadata": {"returned": {"latitude": 60.43432, "longitude": 26.68783}, "analysisTime": "2026-11-17T17:00:00Z", "resultTime": "2026-11-17T17:10:00Z", "fetchedAt": "2026-11-17T18:00:00Z"},
    "coverage": {"temperature": "2026-11-17T19:00:00Z", "windSpeed": "2026-11-17T19:00:00Z", "windGust": null, "windDirection": null, "weatherSymbol": null, "precipitation": "2026-11-17T19:00:00Z"},
    "points": [{"time": "2026-11-17T19:00:00Z", "temperature": 5, "windSpeed": 4, "windGust": null, "windDirection": null, "weatherSymbol": null, "precipitation": 0.3}],
    "dailyPrecipitation": [],
    "source": {"name": "Ilmatieteen laitos", "dataset": "Edited-ennuste", "licence": "CC BY 4.0", "licenceUrl": "https://creativecommons.org/licenses/by/4.0/"}
  },
  "harmonie": {
    "units": {"temperature": "degC", "windSpeed": "m/s", "windGust": "m/s", "windDirection": "deg", "weatherSymbol": "index"},
    "status": "missing", "fetchError": true, "fetchErrorAt": "2026-11-17T20:00:00Z",
    "attempt": {"lastAttemptAt": "2026-11-17T18:00:00Z", "result": "error", "errorCode": "source_error"},
    "metadata": null,
    "coverage": {"temperature": null, "windSpeed": null, "windGust": null, "windDirection": null, "weatherSymbol": null},
    "points": [],
    "source": {"name": "Ilmatieteen laitos", "dataset": "HARMONIE (MEPS) -pistesääennuste", "licence": "CC BY 4.0", "licenceUrl": "https://creativecommons.org/licenses/by/4.0/"}
  }
}
```

## Ulapan aallokko

`GET /api/weather/offshore` palauttaa `schemaVersion: 1`, `serverTime`,
`requested` (nimi ja kuuteen desimaaliin pyöristetyt koordinaatit tai `null`),
`status` (`unconfigured`, `missing`, `fresh`, `stale` tai `invalid`),
`fetchError`, viimeisimmän `attempt`-tilan ja FMI/WAM-`source`-tiedot.
`metadata` sisältää palautetun sijainnin sekä erilliset `analysisTime`,
`resultTime` ja `fetchedAt` -ajat. `coverage.height` ja
`coverage.direction` ilmoittavat suureiden viimeiset kelvolliset ajat.
`points` sisältää UTC-tasatunnit ja kentät `height` (m) sekä `direction`
(tulosuunta asteina pohjoisesta myötäpäivään). Puuttuvat arvot ovat `null`.
Yli 12 tunnin ikäinen malliajo on vanhentunut; hakuhäiriö on erillinen tila.
