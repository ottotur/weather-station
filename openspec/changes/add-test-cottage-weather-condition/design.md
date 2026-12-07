# Design

## Context

Katso tavoite [ehdotuksesta](proposal.md) ja käyttäytyminen [spesifikaatiosta](specs/cottage-weather-forecast/spec.md). `internal/fmi/weather.go` tunnistaa jo testinäytteen sääsymbolin kenttäviitteen, mutta haku ei pyydä kenttää eikä parseri julkaise sen arvoa. Sääpalvelu, `cottage-weather.json`, `GET /api/weather/cottage` ja `web/src/CottageWeather.svelte` muodostavat oman ketjunsa vedenkorkeuden rinnalla.

## Goals / Non-Goals

**Goals:** Kuljetetaan koodi samasta malliajosta nykyiseen tuntinäkymään, säilytetään vanhat tallenteet yhteensopivina ja pidetään kenttäkohtainen puute erillään lähdehäiriöstä.

**Non-Goals:** Erillinen säähaku, selainhaku FMI:ltä, uusi symboliformaatti tai sään ja vedenkorkeuden yhteinen tilamalli.

## Decisions

1. **Sama lähdevastaus.** Lisätään pyyntöön `WeatherSymbol3` ja käytetään nykyistä nimettyjen kenttien ja FMI-metatietoviitteiden tarkistusta. Arvo hyväksytään vain, jos se on FMI:n `WeatherSymbol3`-taulukon kokonaislukukoodi (`index`). Puuttuva sarake tai yksittäinen puuttuva tai tuntematon koodi ei tee muuten kelvollisesta vastauksesta virheellistä. Ristiriitainen metatieto ja virheellinen rakenne hylätään kuten nykyisin. Lämpötila- ja tuulikenttien vaatimukset säilyvät eikä pelkillä symboleilla korvata aiempaa ennustetta. Sama pyyntö pitää koodin ja muut arvot samassa malliajossa, eikä erillistä ajastusta tai virhetilaa tarvita.
2. **Lisäävä välimuisti- ja API-muutos.** Viedään valinnainen `weatherSymbol`-kokonaislukukoodi ennustepisteen, kopioinnin ja välimuistin kautta rajapintaan. Rajapinta palauttaa aina `points[].weatherSymbol` ja `coverage.weatherSymbol` (koodi/aika tai `null`) sekä `units.weatherSymbol: "index"`. Kattavuus lasketaan nykyisestä tulevien pisteiden ikkunasta. Vanhat kentät, ajat ja tilat eivät muutu. Versionvaihtoa tai uutta välimuistitiedostoa ei tarvita lisäävän kentän vuoksi; v1-tallenteessa sen puuttuminen tarkoittaa puuttuvaa säätilaa.
3. **Yksi säätilasarake.** Suomenkielinen teksti perustuu [FMI:n pikaohjeen WeatherSymbol3-taulukkoon](https://www.ilmatieteenlaitos.fi/latauspalvelun-pikaohje). Käytetään vastaavaa [FMI:n WeatherSymbol3-kuvastoa](https://github.com/fmidev/opendata-resources/tree/master/symbols/WeatherSymbol3), kiinnitetään lähdeversio ja toimitetaan kuvat sekä [lisenssi-ilmoitus](https://github.com/fmidev/opendata-resources/blob/master/LICENCE.md) paikallisesti. Näkyvä teksti välittää merkityksen, joten kuvake ei toista sitä avustavalle teknologialle. Kuvan osoite valitaan tunnetun koodin perusteella. SmartSymbol-koodeja tai yövariantteja ei käytetä.

## Risks / Trade-offs

- FMI:n näytteessä esiintyy vain kolme koodia → tarkista tekstien ja kuvakkeiden vastaavuus kaikkia dokumentoituja koodeja vasten ja testaa muut arvot synteettisesti.
- Uusi sarake leventää mobiilitaulukkoa → säilytä nykyinen näppäimistöllä vieritettävä taulukkoalue ja testaa, ettei sivu ala vieriä sivusuunnassa.
- Vanha ennuste voi olla ainoa saatavilla oleva → näytä sen alkuperäinen tuoreustila ja erottele säätilan puute hakuhäiriöstä.

## Migration Plan

Nykyinen v1-säävälimuisti ladataan ilman muunnosta. Säätila täydentyy seuraavasta kelvollisesta lähdevastauksesta, joka sisältää tunnettuja koodeja. Jos palataan aiempaan sovellusversioon, se voi sivuuttaa lisäkentät ja hyödyntää samoja aiempia sääarvoja. Vedenkorkeuden tiedostoihin ei kohdistu muutoksia.
