# Proposal

## Why

Testimökin tuntiennuste kertoo jo lämpötilan ja tuulen, mutta säätilaa ei voi nähdä yhdellä silmäyksellä. [Testimökkipisteen HARMONIE-näyte](../../../../docs/feasibility/weather-wind.md#4-testimökkipisteen-ennustenäyte) sisältää dokumentoidun `WeatherSymbol3`-kentän, josta voidaan näyttää sekä säätilan teksti että kuvake.

## What Changes

- Haetaan `WeatherSymbol3` nykyisessä testimökkipisteen ennustepyynnössä ja näytetään tunnetusta koodista suomenkielinen säätila sekä paikallisesti tarjottava kuvake nykyisessä tuntitaulukossa.
- Näytetään säätilan oma kattavuus ja tuntikohtaiset puutteet. Säilytetään lämpötilan ja tuulen esitys, näkyvät tuoreus- ja häiriötilat sekä sääennusteen ja vedenkorkeuden riippumattomuus.
- Rajaus koskee kehityskoneen testipistettä ja nykyistä tulevien tuntien näkymää. Kuluvan tunnin etusivuyhteenveto, lopullinen sijainti ja Raspberry Pi -testaus jäävät myöhemmäksi.
- Sateen ja näennäisen lämpötilan jatkotyöt ovat [#11 tuntisade](https://github.com/ottotur/weather-station/issues/11), [#13 vuorokausikertymä](https://github.com/ottotur/weather-station/issues/13) ja [#12 näennäinen lämpötila](https://github.com/ottotur/weather-station/issues/12). Niiden toteutus alkaa säätilan jälkeen ja vasta kunkin lähdekysymysten selvittyä.

## Capabilities

### New Capabilities

Ei uusia kyvykkyyksiä.

### Modified Capabilities

- `cottage-weather-forecast`: täydentää nykyistä hakua, paikallista rajapintaa ja tuntinäkymää säätilalla.

## Impact

- FMI:n nykyiseen HARMONIE-hakuun lisätään yksi parametri. Säämalli, säävälimuisti, `GET /api/weather/cottage`, tuntitaulukko ja niiden testit täydentyvät. Vanha säävälimuisti säilyy luettavana.
- Kuvakkeet toimitetaan sovelluksen mukana. Vedenkorkeuden haku, välimuisti ja rajapintasopimus säilyvät erillisinä.
