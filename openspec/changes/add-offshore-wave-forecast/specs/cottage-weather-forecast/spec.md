# Mökkisään ennuste

## MODIFIED Requirements

### Requirement: Rajattu pisteennusteen haku
Palvelimen SHALL hakea Edited- ja HARMONIE-piste-ennusteet samalle käynnistyksessä valitulle mökkisijainnille tuntiaskeleella ja enintään 48 tunnin hakuikkunalla. Mökkisijainnin SHALL olla määritettävissä samassa palvelimen asetustiedostossa kuin ulapan ennustepiste. Lämpötila, sääsymboli, tuntisade ja ”Tuntuu kuin” -ennuste SHALL hakea Editedistä, tuuli molemmista.

#### Scenario: Piste ja suureet
- **WHEN** palvelin hakee ennusteet
- **THEN** molemmat `multipointcoverage`-pyynnöt käyttävät samaa mökkipistettä leveysaste,pituusaste-järjestyksessä ja samaa UTC-hakuikkunaa. `fmi::forecast::edited::weather::scandinavia::point::multipointcoverage` pyytää vain `Temperature`, `WeatherSymbol3`, `WindSpeedMS`, `WindDirection`, `HourlyMaximumGust`, `Precipitation1h` ja `FeelsLike`. `fmi::forecast::harmonie::surface::point::multipointcoverage` pyytää vain `WindSpeedMS`, `WindDirection` ja `WindGust`.

#### Scenario: Mökkisijainti vaihtuu
- **WHEN** palvelin käynnistyy uudelleen asetustiedostolla, jossa mökin koordinaatit ovat muuttuneet mutta ulapan koordinaatit ovat ennallaan
- **THEN** molemmat mökkiennusteet haetaan uusille koordinaateille eikä vanhan mökkisijainnin välimuistia julkaista uudelle sijainnille. Ulapan ennustepiste säilyy ennallaan.

#### Scenario: Mökkisijaintia ei ole asetettu
- **WHEN** palvelin käynnistyy ilman annettua asetustiedoston polkua tai käytetystä tiedostosta puuttuu mökkisijainti
- **THEN** mökkisää käyttää nykyistä oletuspistettä 60.434318, 26.687825.

### Requirement: Paikallinen tilarajapinta
`GET /api/weather/cottage` SHALL tarjota versioidun JSON-vastauksen myös puuttuvassa ja osittaisessa tilassa. Vastaus SHALL sisältää palvelinajan ja käytössä olevan mökkisijainnin koordinaatit sekä kummallekin lähteelle kentät, yksiköt, lähdeajat, tuoreuden, kenttäkohtaisen kattavuuden ja hakutilan. Puuttuvat arvot SHALL esittää null-arvoina.

#### Scenario: Tyhjä käynnistys
- **WHEN** ennustetta ei ole tallessa eikä kumpikaan lähde vastaa
- **THEN** rajapinta palauttaa käytössä olevan mökkisijainnin koordinaatit, molempien lähteiden puuttuvat ennusteet ja hakutilat ilman tekaistuja arvoja.

#### Scenario: Vain toinen lähde onnistuu
- **WHEN** vain toinen lähde palauttaa kelvollisen ennusteen
- **THEN** paikallinen rajapinta tarjoaa onnistuneen lähteen tiedot ja epäonnistuneen lähteen tilan samassa vastauksessa.
