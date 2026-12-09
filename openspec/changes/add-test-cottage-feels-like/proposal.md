# Proposal

## Why

Testimökin ennusteessa näkyy ilman lämpötila, mutta käyttäjä ei näe, miltä sää ennusteen mukaan tuntuu. [#12](https://github.com/ottotur/weather-station/issues/12) täydentää tuntinäkymää FMI:n omalla näennäisen lämpötilan ennusteella, jos lähteen merkitys ja saatavuus varmistuvat.

## What Changes

- Lisätään tuntitaulukkoon HARMONIE-lähteinen ”Tuntuu kuin” -arvo Editedin lämpötilan rinnalle. Näytetään vahvistettu yksikkö, lähdetila, todellinen kattavuus ja puuttuvat tunnit tuulivalinnasta riippumatta.
- Laajennetaan nykyistä HARMONIE-hakua ja säärajapinnan HARMONIE-osiota yhdellä valinnaisella ennustesuureella.
- Toteutus alkaa vasta, kun FMI:n kenttäsopimus on dokumentoitu, kenttä ja sen metatietoviite on tarkistettu rajatulla testimökkipisteen näytteellä ja käyttäjä on hyväksynyt lähdetulkinnan. Jos ehdot eivät täyty, lähdevalinta palautetaan käyttäjälle.
- Oma laskenta, toinen lähde, verkkosivun kaavinta, lopullisen mökkipisteen valinta ja Raspberry Pi -hyväksyntä jäävät rajauksen ulkopuolelle.

## Capabilities

### New Capabilities

Ei uusia kyvykkyyksiä.

### Modified Capabilities

- `cottage-weather-forecast`: HARMONIEn `FeelsLike`-kentän haku, julkaisu ja näyttö lähdetilan ja oman kattavuuden kanssa.

## Impact

Muutos koskee `internal/fmi`-, `internal/weather`- ja `internal/httpapi`-paketteja, HARMONIEn välimuistia ja `web/src/CottageWeather.svelte`-näkymää. `GET /api/weather/cottage` säilyy versiossa 2. Editedin kentät ja vedenkorkeus pysyvät riippumattomina.
