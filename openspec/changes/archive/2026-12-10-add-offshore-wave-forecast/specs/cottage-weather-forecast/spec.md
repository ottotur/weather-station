# Mökkisään ennuste

## MODIFIED Requirements

### Requirement: Rajattu pisteennusteen haku
Palvelimen SHALL hakea Edited- ja HARMONIE-piste-ennusteet samalle käynnistyksessä valitulle mökkisijainnille tuntiaskeleella ja enintään 48 tunnin hakuikkunalla. Mökkisijainnin SHALL olla määritettävissä samassa palvelimen asetustiedostossa kuin ulapan ennustepiste. Lämpötila, sääsymboli, tuntisade ja ”Tuntuu kuin” -ennuste SHALL hakea Editedistä, tuuli molemmista.

#### Scenario: Piste ja suureet
- **WHEN** palvelin hakee ennusteet
- **THEN** molemmat `multipointcoverage`-pyynnöt käyttävät samaa mökkipistettä leveysaste,pituusaste-järjestyksessä ja samaa UTC-hakuikkunaa. `fmi::forecast::edited::weather::scandinavia::point::multipointcoverage` pyytää vain `Temperature`, `WeatherSymbol3`, `WindSpeedMS`, `WindDirection`, `HourlyMaximumGust`, `Precipitation1h` ja `FeelsLike`. `fmi::forecast::harmonie::surface::point::multipointcoverage` pyytää vain `WindSpeedMS`, `WindDirection` ja `WindGust`.

#### Scenario: Mökkisijainti vaihtuu
- **WHEN** palvelin käynnistyy uudelleen ja mökin koordinaatit ovat kuuden desimaalin tarkkuudella muuttuneet mutta ulapan koordinaatit ovat ennallaan
- **THEN** molemmat mökkiennusteet haetaan uusille koordinaateille. Ulapan ennustepiste säilyy ennallaan.

#### Scenario: Mökkisijaintia ei ole asetettu
- **WHEN** palvelin käynnistyy ilman annettua asetustiedoston polkua tai käytetystä tiedostosta puuttuu mökkisijainti
- **THEN** mökkisää käyttää nykyistä oletuspistettä 60.434318, 26.687825.

### Requirement: Paikallinen tilarajapinta
`GET /api/weather/cottage` SHALL tarjota versioidun JSON-vastauksen myös puuttuvassa ja osittaisessa tilassa. Vastaus SHALL sisältää palvelinajan, käytössä olevan mökkisijainnin koordinaatit ja valinnaisen asetetun nimen sekä kummallekin lähteelle kentät, yksiköt, lähdeajat, tuoreuden, kenttäkohtaisen kattavuuden ja hakutilan. Puuttuvat ennustearvot SHALL esittää null-arvoina.

#### Scenario: Tyhjä käynnistys
- **WHEN** ennustetta ei ole tallessa eikä kumpikaan lähde vastaa
- **THEN** rajapinta palauttaa käytössä olevan mökkisijainnin koordinaatit, molempien lähteiden puuttuvat ennusteet ja hakutilat ilman tekaistuja arvoja.

#### Scenario: Vain toinen lähde onnistuu
- **WHEN** vain toinen lähde palauttaa kelvollisen ennusteen
- **THEN** paikallinen rajapinta tarjoaa onnistuneen lähteen tiedot ja epäonnistuneen lähteen tilan samassa vastauksessa.

### Requirement: Viimeisen kelvollisen ennusteen säilytys
Järjestelmän SHALL säilyttää kummankin lähteen viimeinen tarkistettu ennuste omassa pysyvässä välimuistissaan ja palauttaa se uudelleenkäynnistyksessä vain käytössä olevalle mökkisijainnille. Haku- tai tallennusvirhe ei SHALL hävittää aiempaa ennustetta eikä estää toisen lähteen tai vedenkorkeuden julkaisua.

#### Scenario: Katko ja uudelleenkäynnistys
- **WHEN** uusi haku epäonnistuu tai tallennus keskeytyy ennen korvausta ja palvelin käynnistyy uudelleen samalle sijainnille
- **THEN** kummankin lähteen viimeinen ehjä ennuste näytetään omalla tuoreustilallaan tai sen puuttuessa tieto ilmoitetaan puuttuvaksi.

#### Scenario: Vanha säävälimuisti
- **WHEN** palvelin käynnistyy päivityksen jälkeen ja käytössä on aiemman version kelvollinen HARMONIE-välimuisti samalle pisteelle
- **THEN** sen tuulitiedot ovat heti käytettävissä HARMONIEn tietoina alkuperäisine lähdeaikoineen. Lämpötila ja sääsymboli ovat puuttuvia, kunnes Editedistä saadaan vastaavat arvot.

#### Scenario: Sijainti vaihtuu eikä ensimmäinen haku onnistu
- **WHEN** palvelin käynnistyy uudelle mökkisijainnille eikä sille ole välimuistia tai kelvollista lähdevastausta
- **THEN** mökkisään tiedot näkyvät puuttuvina uudelle sijainnille. Edellisen mökkisijainnin ennustetta ei näytetä, eikä muuttumattoman ulappapisteen välimuistia sivuuteta.

## ADDED Requirements

### Requirement: Asetetun mökin nimi näkymässä
Näkymän SHALL näyttää asetettu mökin nimi mökkisään otsikossa. Kun asetettua
nimeä ei ole, otsikon SHALL olla ”Mökkisää”.

#### Scenario: Mökin nimi on asetettu
- **WHEN** paikallinen rajapinta palauttaa asetetun nimen ”Kesämökki”
- **THEN** mökkisään otsikossa näkyy ”Kesämökki”.

#### Scenario: Asetettua nimeä ei ole
- **WHEN** paikallinen rajapinta palauttaa nimettömän sijainnin tai aiemman version vastauksen ilman nimeä
- **THEN** otsikossa lukee ”Mökkisää”.
