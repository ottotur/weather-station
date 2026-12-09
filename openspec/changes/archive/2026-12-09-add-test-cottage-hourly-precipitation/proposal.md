# Proposal

Katso [vaatimusdelta](specs/cottage-weather-forecast/spec.md), [tekninen suunnitelma](design.md) ja [toteutustehtävät](tasks.md).

## Why

Testimökin tuntiennusteessa näkyvät jo lämpötila, tuuli ja säätila, mutta ei ennustettua sademäärää. [#11](https://github.com/ottotur/weather-station/issues/11) lisää tuntisateen omana muutoksenaan.

## What Changes

- Lisätään `Precipitation1h` [`use-edited-cottage-forecast`-muutoksessa](../use-edited-cottage-forecast/proposal.md) käyttöön otettuun Edited-piste-ennusteen pyyntöön samalla testimökkipisteellä (`60.434318, 26.687825`) ja tuntiaskeleella. Sadetieto tulee Editedistä tuulen näyttövalinnasta riippumatta.
- Näytetään tuntiväli Suomen ajassa (`Europe/Helsinki`), ennustettu sademäärä millimetreinä ja sateen oma kattavuus. Aito nolla, puuttuva arvo ja kokonaan puuttuva tunti erotetaan.
- Säilytetään nykyiset sääennusteen tuoreus- ja hakuhäiriötilat sekä vedenkorkeuden riippumattomuus. Kehityskoneen testeissä katetaan aikavälin kohdistus, aito nolla, puuttuva arvo, puuttuva tunti ja osittainen kattavuus.
- Vuorokausikertymä [#13](https://github.com/ottotur/weather-station/issues/13), sateen todennäköisyys, lopullinen mökkipiste ja Raspberry Pi -testaus jäävät ulkopuolelle. #13 seuraa #11:tä ja hyödyntää sen tuntijaksotulkintaa.

## Capabilities

### New Capabilities

Ei uusia kyvykkyyksiä.

### Modified Capabilities

- `cottage-weather-forecast`: täydentää `use-edited-cottage-forecast`-muutoksen Edited-hakua, paikallista säärajapintaa ja tuntinäkymää tuntisateella ja sen kattavuudella. Tuntisade käyttää Editedin lähdeaikoja ja hakutilaa.

## Impact

- Muutos koskee sääennusteen lähdehakua, säämallia ja välimuistia, `GET /api/weather/cottage` -rajapintaa, nykyistä tuntitaulukkoa ja niiden testejä.

## Sovittu tulkinta

- **Aikaväli:** Editedin UTC-aikaleima päättää edeltävän tunnin. Esimerkiksi `2026-12-08T00:00:00Z` kuuluu jaksolle 7.12. klo 23–8.12. klo 00 UTC, eli 8.12. klo 01–02 Suomen ajassa.
- **Yksikkö:** Täyden tunnin sadearvo välitetään rajapinnassa millimetreinä ilman kerrointa tai pyöristystä. Näkymä saa pyöristää arvon enintään kahteen desimaaliin (`0.3` → `0,3 mm`); hyvin pieni positiivinen määrä voi näkyä `0 mm`:nä.
- **Puuttuvat:** `0` säilyy nollana. Puuttuva tai `NaN`-sadearvo välitetään rajapinnassa `null`-arvona. Kokonaan `NaN`-arvoista koostuva lähderivi jätetään pois ennustepisteistä. Sateelle ei luoda korvaavia rivejä; nykyiset säätaulukon aukkorivit voivat edelleen osoittaa puuttuvan tunnin.
- **Kattavuus:** Mukaan lasketaan kelvolliset täydet tunnit kuluvan UTC-tunnin alusta enintään palvelinaikaan + 48 h. Myös jo alkanut kuluva tunti näytetään sen päättymiseen asti koko tunnin ennusteena, ei jäljellä olevan ajan sateena. Tasatunnille päättyvä kelvollinen sadearvo tulkitaan täydeksi tunniksi; lähdeaineistosta ei voi varmistaa, onko yksittäinen kertymäjakso todellisuudessa vajaa.

Päätökset perustuvat [`fmi-hass-custom`in](https://github.com/kogeler/fmi-hass-custom/blob/abcff1711b7b225797576a31b5689089e6100cab/docs/maintenance/FORECAST_SEMANTICS.md#source-rationale) käytäntöön samalle Edited-kyselylle (`fmi::forecast::edited::weather::scandinavia::point::multipointcoverage`). [FMI:n Paikallissää-ohje](https://www.ilmatieteenlaitos.fi/saapalvelut-verkossa) tukee jakson loppuun kohdistamista verkkopalvelussa, ja [kenttämetatieto](https://opendata.fmi.fi/meta?observableProperty=forecast&param=Precipitation1h&language=eng) antaa yksiköksi `mm/h`, tilastoksi `sum` ja jaksoksi `PT1H`. Kyse on projektin hyväksymästä tulkinnasta; erillistä FMI:n kirjallista vahvistusta ei edellytetä.

Todenna kentän saatavuus tallentamalla rajattu Edited-sadenäyte testimökkipisteestä. [Tekninen suunnitelma](design.md#decisions) kuvaa, mitä lähdeaineistosta voi päätellä jakson pituudesta ja miten liikkuva ennusteikkuna rajaa sadearvot.
