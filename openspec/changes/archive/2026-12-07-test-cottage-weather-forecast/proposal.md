# Proposal

## Why

Testimökille tarvitaan pieni, todelliseen lähdeaineistoon perustuva lämpötila- ja tuuliennuste vedenkorkeusnäkymän rinnalle. Selvitys `docs/feasibility/weather-wind.md` osoitti neljän ydinsuureen saatavuuden yhdessä näytteessä, mutta ei jatkuvaa 48 tunnin kattavuutta tai tarkkaa julkaisurytmiä.

## What Changes

- Ehdotetaan testipisteen 60.434318, 26.687825 tuntiennustetta: lämpötila, keskituuli, puuska ja tuulen tulosuunta.
- Näytetään vain todelliset saatavilla olevat tulevat arvot enintään 48 tunnin ajalta sekä kenttäkohtaiset puutteet ja kattavuus.
- Ehdotetaan keskitettyä tunnin hakuväliä, kahden tunnin hakuhäiriörajaa ja 12 tunnin malliviiteaikaan perustuvaa vanhentumisrajaa; nämä ovat suunnittelupäätöksiä, eivät FMI:n takuita.
- Määritellään lähdetiedon tarkistus, välimuisti, paikallinen rajapinta, selkeä näkymä ja toistettavat häiriö- ja hyväksymistestit.
- Rajauksen ulkopuolella ovat ulappapiste, Rankin havainnot, sade, sääsymbolit, lopullinen sijainti, laitehyväksyntä ja käyttöönoton järjestäminen.

## Capabilities

### New Capabilities

- `cottage-weather-forecast`: Testimökkipisteen rajatun sääennusteen hankinta, tilan ja kattavuuden välitys sekä käyttäjälle esittäminen.

### Modified Capabilities

Ei muutettavia pääspesifikaatioita. Keskeneräisen vedenkorkeusmuutoksen käyttäytyminen säilyy ennallaan.

## Impact

Myöhempi toteutus koskisi Go-palvelimen FMI-asiakasta, ajastusta, pysyvää välimuistia ja paikallista HTTP-rajapintaa sekä Svelte-näkymää ja testejä. Lähde on FMI:n avoin data; sen lisenssi ja käyttörajat on huomioitava. Tämä muutos tuottaa vain suunnitelman, ei sovelluskoodia tai käyttöönottoa.
