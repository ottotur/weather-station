# Proposal

**Luonnos – odottaa FMI:n kirjallista vahvistusta ja sen tarkistamista testimökkipisteen näytteellä.**

## Why

Testimökin tuntiennusteessa näkyvät jo lämpötila, tuuli ja säätila, mutta ei ennustettua sademäärää. [#11](https://github.com/ottotur/weather-station/issues/11) lisää tuntisateen omana muutoksenaan, kun lähteen arvot voidaan kohdistaa oikeisiin tuntijaksoihin ja ilmoittaa oikein millimetreinä.

## What Changes

- Toteutetaan `use-edited-cottage-forecast`-muutoksen jälkeen. Lisätään `Precipitation1h` FMI:n Edited-piste-ennusteen pyyntöön samalla testimökkipisteellä (`60.434318, 26.687825`) ja tuntiaskeleella. Sadetieto kuuluu Editediin tuulen näyttövalinnasta riippumatta.
- Tavoitteena on näyttää dokumentoitu tuntiväli Suomen ajassa (`Europe/Helsinki`), ennustettu sademäärä millimetreinä ja sateen oma kattavuus. Varmennettu nolla, puuttuva arvo ja kokonaan puuttuva tunti erotetaan. Kattavuuteen lasketaan vain täydet tunnit, joille on kelvollinen sadearvo.
- Säilytetään nykyiset sääennusteen tuoreus- ja hakuhäiriötilat sekä vedenkorkeuden riippumattomuus. Kehityskoneen testeissä katetaan aikavälin kohdistus, aito nolla, puuttuva arvo, puuttuva tunti ja osittainen kattavuus.
- Vuorokausikertymä [#13](https://github.com/ottotur/weather-station/issues/13), sateen todennäköisyys, lopullinen mökkipiste ja Raspberry Pi -testaus jäävät ulkopuolelle. #13 riippuu tämän muutoksen varmennetusta tuntijaksotulkinnasta.

## Capabilities

### New Capabilities

Ei uusia kyvykkyyksiä.

### Modified Capabilities

- `cottage-weather-forecast`: täydentää `use-edited-cottage-forecast`-muutoksen Edited-hakua, paikallista säärajapintaa ja tuntinäkymää tuntisateella ja sen kattavuudella. Tuntisade käyttää Editedin lähdeaikoja ja hakutilaa.

## Impact

- Muutos koskee sääennusteen lähdehakua, säämallia ja välimuistia, `GET /api/weather/cottage` -rajapintaa, nykyistä tuntitaulukkoa ja niiden testejä.

## Sovittu tulkinta ja lähdevahvistus

Tuntisateen suunnittelun lähtökohtana on [`fmi-hass-custom`in tulkinta](https://github.com/kogeler/fmi-hass-custom/blob/abcff1711b7b225797576a31b5689089e6100cab/docs/maintenance/FORECAST_SEMANTICS.md#source-rationale): UTC-aikaleima päättää edeltävän tunnin, ja täyden tunnin arvo näytetään samalla lukuarvolla millimetreinä (`0.3` → `0,3 mm`). Aito nolla säilyy nollana; puuttuva tai epäkelpo arvo merkitään puuttuvaksi. Vajaa jakso jää kattavuuden ulkopuolelle.

[FMI:n Paikallissää-ohje](https://www.ilmatieteenlaitos.fi/saapalvelut-verkossa) tukee jakson loppuun kohdistamista verkkopalvelun ennusteessa. `fmi-hass-custom` käyttää editoitua Skandinavian piste-ennustetta, joten sen tulkinta on vertailukohta. [#11:n](https://github.com/ottotur/weather-station/issues/11) edellyttämä kirjallinen vahvistus juuri Edited-kyselylle on vielä avoinna.

[FMI:n kenttämetatieto](https://opendata.fmi.fi/meta?observableProperty=forecast&param=Precipitation1h&language=eng) antaa yksiköksi `mm/h`, tilastoksi `sum` ja jaksoksi `PT1H`. Edited palautti testimökkipisteen 48 tunnin tarkistuspyynnössä 7.12.2026 äärellisen arvon kaikille 49 aikaleimalle. Tämä osoittaa saatavuuden näytteessä; metatieto ja näyte eivät yksin ratkaise kertymäjakson ankkuria, millimetritulkintaa tai puuttuvien ja vajaiden jaksojen koodausta.

Tallenna FMI:n kirjallinen vastaus projektiin lähdeviitteineen ja tarkista yksikkö, aikaväli ja saatavuus rajatulla Edited-näytteellä testimökkipisteestä. Selvitä erityisesti, mitä hakuikkunan ja ennusteen reunoista voidaan todentaa. Jos aikaväliä tai yksikköä ei saada vahvistettua, palauta asia päätettäväksi. Jos puuttuvien tai vajaiden jaksojen tulkinta jää epäselväksi, pidä niistä riippuvat kohdat auki.

FMI:ltä pitää vielä vahvistaa sovitun aikaväli- ja yksikkötulkinnan soveltuvuus sekä se, miten lähteestä tunnistaa aidon nollan, puuttuvan arvon, puuttuvan tunnin ja vajaan jakson. Erityisesti on ratkaistava, miten sateen jaksot sovitetaan nykyiseen tulevien aikaleimojen rajaukseen, jos jakso leikkaa nykyhetken tai näyttöikkunan reunan. Delta, tekninen suunnitelma ja toteutustehtävät viimeistellään vasta, kun niiden lähdeoletukset on selvitetty.

## Tukipyyntöluonnos FMI:lle

Lähetyskanava: [FMI:n avoimen datan tuki](https://www.ilmatieteenlaitos.fi/tukipyynto-avoimesta-datasta). Pyyntöä ei ole lähetetty.

**Aihe:** Edited-piste-ennusteen `Precipitation1h`: tuntijakso, yksikkö ja puuttuvat jaksot

Hei! Pyydämme kirjallista tulkintaa `Precipitation1h`-kentälle tallennetussa WFS-kyselyssä `fmi::forecast::edited::weather::scandinavia::point::multipointcoverage`. Käytämme pistettä `60.434318, 26.687825` ja askelta `timestep=60`. Metatiedoissa kenttä on `sum`, `PT1H`, yksikkömerkintä `mm/h`.

1. Paikallissää-ohjeenne mukaan sademäärä kertyy edellisestä ajanhetkestä rivin ajanhetkeen. Päteekö sama tähän Edited-kyselyyn: päättääkö rivin UTC-aikaleima edeltävän tunnin? Voitteko vahvistaa esimerkin tarkat päivämäärä- ja kellorajat klo 00.00 UTC:n arvolle?
2. Voiko täyden tunnin arvon näyttää sellaisenaan millimetreinä (esim. `0.3` lähteessä = `0,3 mm` kyseisellä jaksolla), vai vaatiiko `mm/h`-merkintä muunnoksen? Jos vajaita jaksoja voi esiintyä, mitä niiden arvo ja yksikkö tarkoittavat?
3. Miten vastauksessa erotetaan aidosti sateeton täysi tunti, puuttuva arvo, kokonaan puuttuva tunti ja vajaa kertymäjakso? Voiko `0` tai muu äärellinen luku merkitä vajaata tai puuttuvaa kertymää? Miten tämä näkyy XML:ssä ennusteen ensimmäisellä ja viimeisellä tunnilla, lähituntien automaattiennusteen ja pidemmän ennusteen rajalla sekä `starttime`- ja `endtime`-rajoilla? Rajaavatko hakuajat vain palautettuja aikaleimoja vai voivatko ne lyhentää itse kertymäjaksoa? Esimerkkirivit tai tuotekohtainen lähdeviite auttaisivat. Kiitos!
