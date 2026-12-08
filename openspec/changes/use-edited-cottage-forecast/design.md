# Design

## Context

`internal/fmi` hakee nykyisin yhden multipointcoverage-vastauksen ja tarkistaa HARMONIEn prosessiviitteen. `internal/weather` pitää yhtä tilannekuvaa, `internal/cache` säilyttää sen tiedostossa `cottage-weather.json`, ja `GET /api/weather/cottage` tarjoaa tilan selaimelle. [Pääspesifikaatio](../../specs/cottage-weather-forecast/spec.md) sisältää [toteutetun säätilamuutoksen](../archive/2026-12-08-add-test-cottage-weather-condition/proposal.md). Uusi delta muuttaa sen haku- ja yhteensopivuusvaatimukset kahdelle lähteelle.

## Goals / Non-Goals

- Pidä lähde näkyvissä hausta näyttöön asti. Selaimen näyttövalinta ei muuta palvelimen hankkimia aineistoja.
- Säilytä näkymän aikarajaus, puuttuvien arvojen käsittely, paikalliset sääkuvakkeet ja vedenkorkeuden riippumattomuus. Aiemman HARMONIE-välimuistin tuuli saa näkyä päivityksen jälkeen.
- Älä lisää tuntisadetta tai muuta sen tulkintaa tässä muutoksessa. Palvelin säilyttää kummastakin lähteestä vain viimeisen kelvollisen ennusteen.

## Decisions

1. **Kaksi rajattua WFS-pyyntöä, yhteinen rakenteen jäsennys.** Molemmat kyselyt käyttävät samaa multipointcoverage-rakennetta, joten kaksi erillistä jäsennintä monistaisi sijainnin, aikaviitteiden ja kattavuuden tarkistukset. Käytä kummallekin samaa UTC-tasatunnista alkavaa 48 tunnin ikkunaa ja `timestep=60`. Odotettu prosessiviite ja kentät riippuvat lähteestä: Editedin `http://xml.fmi.fi/inspire/process/pal_skandinavia`, HARMONIEn `http://xml.fmi.fi/inspire/process/harmonie_scandinavia_surface`. Tarkista yksiköt ja tunnista Editedin `HourlyMaximumGust` omana suureenaan. Muuten kelvollinen Edited-vastaus voidaan julkaista ilman sääsymbolia, mutta pelkät sääsymbolit eivät korvaa edellistä ennustetta.
2. **Lähdekohtainen tila ja pysyvä välimuisti.** Käynnistä haut yhdestä tuntiajastuksesta toisistaan riippumatta ja estä saman lähteen samanaikaiset haut. Selaimen näyttövalinnan ohjaama FMI-haku lisäisi viivettä tilaa vaihdettaessa, ja yhteinen välimuistimerkintä sitoisi toisistaan riippumattomien ennusteiden tallennuksen yhteen. Tunnista nykyinen `cottage-weather.json` vanhaksi HARMONIE-aineistoksi vasta aiempien eheys- ja pistetarkistusten jälkeen. Säilytä siitä tuuli ja lähdeajat; lämpötila ja sääsymboli odottavat Editediä.
3. **Yksi paikallinen JSON-vastaus, lähteet erillisinä.** Pidä `GET /api/weather/cottage` ja nosta sen `schemaVersion` arvoon `2`. Palauta yhteinen palvelinaika ja pyydetty piste sekä erilliset `edited`- ja `harmonie`-ennusteet pisteineen, metatietoineen, kattavuuksineen ja tiloineen. Kaksi paikallista rajapintaa vaatisi kaksi selainpyyntöä ja erillisen käsittelyn osittaiselle saatavuudelle. Yksi vastaus tarjoaa molemmat lähdetilat samalla palvelinajalla.
4. **Vertailu selaimessa voimassaoloajan mukaan.** Palvelimella valmiiksi yhdistetyt rivit sitoisivat rajapinnan selaimen näyttövalintoihin. Palauta lähteiden sarjat erillisinä ja yhdistä näkyvät ennustetunnit selaimessa UTC-avaimella. Säilytä sisäiset aukot ja muunna ajat Suomen aikaan esitysvaiheessa. Näytä lähteen `analysisTime` nimettynä viiteaikana. Molemmat-tilassa saman tunnin tuuliryhmät ovat rinnakkain; kapeassa näkymässä ne voivat olla peräkkäin saman tunnin alla. Tallenna vain tuulen näyttövalinta selaimeen. Editedin lämpötila ja sääsymboli näkyvät valinnasta riippumatta.

## Risks / Trade-offs

- **Tuoreempi ei tarkoita tarkempaa tai koko jakson päivitystä.** [FMI:n julkaisuhistoria](https://en.ilmatieteenlaitos.fi/open-data-changelog) erottaa Editedin ensimmäisten yhdeksän tunnin automaattiennusteen pidemmän ennusteen päivityksestä. Älä päättele tuoreutta haun onnistumisesta äläkä käytä päivitysväliä ennusteen paremmuuden mittarina.
- **Puuskakentillä on eri metatiedot.** [FMI:n kenttämetatieto](https://opendata.fmi.fi/meta?observableProperty=forecast&param=WindSpeedMS,WindDirection,HourlyMaximumGust,WindGust&language=eng) määrittelee nopeuden ja suunnan tunnin keskiarvoiksi. Puuskakentillä on tunnin maksimi, mutta kolmen sekunnin keskiarvotus on ilmoitettu vain `WindGust`-kentälle. 7.12.2026 [Edited-testikyselyssä](https://opendata.fmi.fi/wfs?service=WFS&version=2.0.0&request=GetFeature&storedquery_id=fmi::forecast::edited::weather::scandinavia::point::multipointcoverage&latlon=60.434318%2C26.687825&timestep=60&starttime=2026-12-07T23%3A00%3A00Z&endtime=2026-12-09T23%3A00%3A00Z&parameters=HourlyMaximumGust%2CWindGust) `HourlyMaximumGust` oli saatavilla kaikilla 49 aikaleimalla ja `WindGust` kaikilla tyhjä. Käytä kyselyä uudelleen nykyhetkestä alkavalla UTC-ikkunalla; vanha aikaväli ei takaa saman näytteen saatavuutta. Testaa myös osittainen kattavuus.

## Migration Plan

Julkaise palvelin ja selain samana versiona. Ota käyttöön lähdekohtainen välimuisti jättämällä aiemman version `cottage-weather.json` luettavaksi siirtymässä. Jos julkaisu perutaan, vanha versio voi käyttää alkuperäistä välimuistiaan tai hakea uuden HARMONIE-ennusteen; se ei käytä Editedin välimuistia.
