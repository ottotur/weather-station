# Proposal

## Why

Testimökin ennusteessa näkyy ilman lämpötila, mutta käyttäjä ei näe, miltä sää ennusteen mukaan tuntuu. [#12](https://github.com/ottotur/weather-station/issues/12) täydentää tuntinäkymää FMI:n omalla näennäisen lämpötilan ennusteella, jos Edited-kentän merkitys ja saatavuus varmistuvat.

## What Changes

- Lisätään tuntitaulukkoon Editedin ”Tuntuu kuin” -arvo ilman lämpötilan rinnalle. Näytetään vahvistettu yksikkö, lähdetila, todellinen kattavuus ja puuttuvat tunnit tuulivalinnasta riippumatta.
- Laajennetaan nykyistä Edited-hakua ja säärajapinnan Edited-osiota yhdellä valinnaisella ennustesuureella. HARMONIE säilyy vain tuulivertailun lähteenä aiemmin sovitun työnjaon mukaisesti. Tämä korvaa issue #12:n aiemman ehdotuksen HARMONIEsta ensisijaisena lähteenä.
- Toteutus alkaa vasta, kun FMI:n Edited-kenttäsopimus on dokumentoitu, kenttä ja sen metatietoviite on tarkistettu rajatulla Edited-näytteellä testimökkipisteestä ja käyttäjä on hyväksynyt lähdetulkinnan. Jos ehdot eivät täyty, lähdevalinta palautetaan käyttäjälle.
- Oma laskenta, toinen lähde, verkkosivun kaavinta, lopullisen mökkipisteen valinta ja Raspberry Pi -hyväksyntä jäävät rajauksen ulkopuolelle.

## Capabilities

### New Capabilities

Ei uusia kyvykkyyksiä.

### Modified Capabilities

- `cottage-weather-forecast`: Editedin `FeelsLike`-kentän haku, julkaisu ja näyttö lähdetilan ja oman kattavuuden kanssa.

## Impact

Muutos koskee `internal/fmi`-, `internal/weather`- ja `internal/httpapi`-paketteja, Editedin välimuistia ja `web/src/CottageWeather.svelte`-näkymää. `GET /api/weather/cottage` säilyy versiossa 2. HARMONIEn tuuliennuste ja vedenkorkeus pysyvät riippumattomina.
