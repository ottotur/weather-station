# Design

## Context

`internal/fmi` hakee nykyisin yhden multipointcoverage-vastauksen ja tarkistaa HARMONIEn prosessiviitteen. `internal/weather` pitää yhtä tilannekuvaa, `internal/cache` säilyttää sen tiedostossa `cottage-weather.json`, ja `GET /api/weather/cottage` tarjoaa tilan selaimelle. [Projektin pääspesifikaatio](../../specs/cottage-weather-forecast/spec.md) ei vielä sisällä [toteutetun säätilamuutoksen deltaa](../add-test-cottage-weather-condition/specs/cottage-weather-forecast/spec.md), joka muuttaa samaa hakuvaatimusta.

## Goals / Non-Goals

- Pidä lähde näkyvissä hausta näyttöön asti. Selaimen näyttövalinta ei muuta palvelimen hankkimia aineistoja.
- Säilytä näkymän aikarajaus, puuttuvien arvojen käsittely, paikalliset sääkuvakkeet ja vedenkorkeuden riippumattomuus. Aiemman HARMONIE-välimuistin tuuli saa näkyä päivityksen jälkeen.
- Älä lisää tuntisadetta tai muuta sen tulkintaa tässä muutoksessa. Palvelin säilyttää kummastakin lähteestä vain viimeisen kelvollisen ennusteen.

## Decisions

1. **Kaksi rajattua WFS-pyyntöä, yhteinen rakenteen jäsennys.** Käytä kummallekin samaa UTC-tasatunnista alkavaa 48 tunnin ikkunaa ja `timestep=60`. Odotettu prosessiviite ja kentät riippuvat lähteestä: Editedin `http://xml.fmi.fi/inspire/process/pal_skandinavia`, HARMONIEn `http://xml.fmi.fi/inspire/process/harmonie_scandinavia_surface`. Säilytä nykyiset sijainnin, prosessin, yksiköiden ja aikaviitteiden tarkistukset. Editedin joskus palauttamaa tyhjää `WindGust`-saraketta ei pyydetä; `HourlyMaximumGust` tarkistetaan omana suureenaan. Kelvollinen osittainen ennuste voidaan julkaista, mutta pelkät sääsymbolit eivät korvaa edellistä ennustetta.
2. **Lähdekohtainen tila ja pysyvä välimuisti.** Käynnistä haut yhdestä tuntiajastuksesta toisistaan riippumatta ja estä saman lähteen samanaikaiset haut. Näin hidas tai virheellinen vastaus ei estä toisen lähteen päivitystä. Käytä erillisiä tunnistettavia välimuisteja. Tunnista nykyinen `cottage-weather.json` vanhaksi HARMONIE-aineistoksi vasta aiempien eheys- ja pistetarkistusten jälkeen. Säilytä sen tuulen arvot ja lähdeajat; älä lue siitä Editedin yleisennustetta.
3. **Yksi paikallinen JSON-vastaus, lähteet erillisinä.** Pidä `GET /api/weather/cottage` ja nosta sen `schemaVersion` arvoon `2`. Palauta yhteinen palvelinaika ja pyydetty piste sekä erilliset `edited`- ja `harmonie`-ennusteet pisteineen, metatietoineen, kattavuuksineen ja tiloineen. Näin API ei joudu valitsemaan käyttäjän puolesta tai selittämään yhdelle lähteelle annetuilla metatiedoilla sekoitettua ennustetta.
4. **Vertailu selaimessa voimassaoloajan mukaan.** Yhdistä näkyvien sarjojen ennustetunnit UTC-avaimella, älä rivin järjestysnumerolla. Säilytä sisäiset aukot ja näytä paikallinen aika vasta esitysvaiheessa. Molemmat-tilassa saman tunnin tuuliryhmät ovat rinnakkain; kapeassa näkymässä ne voivat olla peräkkäin saman tunnin alla. Tallenna vain tuulen näyttövalinta selaimeen. Editedin lämpötila ja sääsymboli näkyvät valinnasta riippumatta.

## Risks / Trade-offs

- **Tuoreempi ei tarkoita tarkempaa tai koko jakson päivitystä.** [FMI:n julkaisuhistoria](https://en.ilmatieteenlaitos.fi/open-data-changelog) erottaa Editedin ensimmäisten yhdeksän tunnin automaattiennusteen pidemmän ennusteen päivityksestä. Älä päättele tuoreutta haun onnistumisesta äläkä käytä päivitysväliä ennusteen paremmuuden mittarina.
- **Kaksi tuulituotetta eivät ole puuskan osalta määritelmällisesti samat.** [FMI:n kenttämetatieto](https://opendata.fmi.fi/meta?observableProperty=forecast&param=HourlyMaximumGust,WindGust&language=eng) antaa molemmille tunnin maksimin, mutta kolmen sekunnin keskiarvotus on ilmoitettu vain `WindGust`-kentälle. 7.12.2026 testimökkipisteen 48 tunnin näytteessä Editedin `HourlyMaximumGust` oli saatavilla kaikilla 49 aikaleimalla, ja pyydetty `WindGust` oli kaikilla tyhjä. Suojaa toteutus oikeilla vastausnäytteillä ja testaa silti osittainen kattavuus.
- **Kaksi deltaa muuttaa samaa hakuvaatimusta.** Synkronoi tai arkistoi ensin toteutettu säätilamuutos ja sovita tämä delta päivitettyyn pääspesifikaatioon. Päivitä samalla säätilan vanhaa välimuistia koskeva skenaario vastaamaan lähteiden erottelua. Muutoin väärä synkronointijärjestys voi palauttaa hakuvaatimukseen yhden HARMONIE-lähteen.

## Migration Plan

Julkaise palvelin ja selain samana versiona. Ota käyttöön lähdekohtainen välimuisti jättämällä aiemman version `cottage-weather.json` luettavaksi siirtymässä. Jos julkaisu perutaan, vanha versio voi käyttää alkuperäistä välimuistiaan tai hakea uuden HARMONIE-ennusteen; se ei käytä Editedin välimuistia.
