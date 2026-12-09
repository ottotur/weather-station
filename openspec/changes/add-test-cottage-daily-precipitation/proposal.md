# Proposal

## Why

Tuntisade auttaa ajoittamaan tekemistä, mutta koko päivän sademäärän arviointi vaatii tuntien laskemista yhteen. [Issue #13](https://github.com/ottotur/weather-station/issues/13) lisää testimökin ennusteeseen selkeän päiväkohtaisen yhteenvedon.

## What Changes

- Näytä tulevan Suomen kalenterivuorokauden ennustettu sadekertymä, kun Edited kattaa päivän kaikki tunnit.
- Erota puuttuva kertymä aidosta nollasta ja näytä kertymä nykyisten Editedin lähdetietojen yhteydessä.
- Jätä osakertymät pois. Kuluvan päivän jäljellä olevien tuntien ennuste kuuluu jatkotehtävään [#21](https://github.com/ottotur/weather-station/issues/21).

## Capabilities

### New Capabilities

### Modified Capabilities

- `cottage-weather-forecast`: Lisää täydet tulevat vuorokausikertymät olemassa olevan tuntisateen pohjalta.

## Impact

- Mökin säärajapinnan Edited-osio ja selainennuste. Nykyinen 48 tunnin lähdehaku ja välimuisti riittävät silloin kun ne kattavat päivän kokonaan.
