# Proposal

## Why

Testimökin ennusteessa näkyvät tuntisateet ja täysien tulevien vuorokausien kertymät, mutta tämän päivän jäljellä oleva sade pitää laskea itse. [Issue #21](https://github.com/ottotur/weather-station/issues/21) täydentää [#13:n](https://github.com/ottotur/weather-station/issues/13) vuorokausikertymiä omalla yhteenvedollaan.

## What Changes

- Näytä Editedin ennustettu sademäärä kuluvan Suomen kalenteripäivän jäljellä oleville täysille tunneille omana yhteenvetonaan. Näytä aikaväli ensimmäisestä vielä alkamatta olevasta tai juuri alkavasta tunnista seuraavaan paikalliseen keskiyöhön.
- Näytä määrä vain, jos jokaisen mukaan kuuluvan tunnin sadearvo on saatavilla. Erota nollakertymä, puuttuva tieto ja tilanne, jossa täysiä tunteja ei enää ole.
- Käytä Editedin nykyistä viiteaikaa, tuoreutta ja häiriömerkintöjä. Päivitä yhteenveto kellon edetessä myös ilman uutta vastausta.

## Capabilities

### New Capabilities

Ei uusia kyvykkyyksiä.

### Modified Capabilities

- `cottage-weather-forecast`: kuluvan paikallispäivän jäljellä olevien täysien tuntien sade-ennuste.

## Impact

Muutos koskee testimökin selainnäkymää ja sen testejä. Nykyinen rajapinta sisältää tarvittavat tuntiarvot; FMI-haku, välimuisti, tuntitaulukon merkitys ja tulevien vuorokausien kertymät säilyvät ennallaan.
