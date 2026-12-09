# Proposal

## Why

Testimökin ennusteessa näkyy ilman lämpötila, mutta käyttäjä ei näe, miltä sää ennusteen mukaan tuntuu. [#12](https://github.com/ottotur/weather-station/issues/12) täydentää tuntinäkymää FMI:n omalla näennäisen lämpötilan ennusteella käyttäjän hyväksymän lähdetulkinnan perusteella.

## What Changes

- Lisätään tuntitaulukkoon Editedin ”Tuntuu kuin” -arvo ilman lämpötilan rinnalle. Näytetään oletettu yksikkö °C, lähdetila, todellinen kattavuus ja puuttuvat tunnit tuulivalinnasta riippumatta.
- Laajennetaan nykyistä Edited-hakua ja säärajapinnan Edited-osiota yhdellä valinnaisella ennustesuureella. HARMONIE säilyy vain tuulivertailun lähteenä aiemmin sovitun työnjaon mukaisesti. Tämä korvaa issue #12:n aiemman ehdotuksen HARMONIEsta ensisijaisena lähteenä.
- FMI:n virallista vastausta ei pyydetä käyttäjän päätöksellä. Toteutus alkaa vasta, kun havainnot ja vahvistamattomat oletukset on dokumentoitu, kenttä ja sen metatietoviite on tarkistettu rajatulla Edited-näytteellä testimökkipisteestä ja käyttäjä on hyväksynyt dokumentoidun lähdetulkinnan. Jos näyte on ristiriidassa oletusten kanssa, lähdevalinta palautetaan käyttäjälle.
- Oma laskenta, toinen lähde, verkkosivun kaavinta, lopullisen mökkipisteen valinta ja Raspberry Pi -hyväksyntä jäävät rajauksen ulkopuolelle.

## Capabilities

### New Capabilities

Ei uusia kyvykkyyksiä.

### Modified Capabilities

- `cottage-weather-forecast`: Editedin `FeelsLike`-kentän haku, julkaisu ja näyttö lähdetilan ja oman kattavuuden kanssa.

## Impact

Muutos koskee `internal/fmi`-, `internal/weather`- ja `internal/httpapi`-paketteja, Editedin välimuistia ja `web/src/CottageWeather.svelte`-näkymää. `GET /api/weather/cottage` säilyy versiossa 2. HARMONIEn tuuliennuste ja vedenkorkeus pysyvät riippumattomina.
