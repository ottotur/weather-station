# Spec Delta

## MODIFIED Requirements

### Requirement: Rajattu pisteennusteen haku
Palvelimen SHALL hakea Edited- ja HARMONIE-piste-ennusteet samalle testimökkipisteelle (oletus 60.434318, 26.687825) tuntiaskeleella ja enintään 48 tunnin hakuikkunalla. Lämpötila, sääsymboli, tuntisade ja ”Tuntuu kuin” -ennuste SHALL hakea Editedistä, tuuli molemmista.

#### Scenario: Piste ja suureet
- **WHEN** palvelin hakee ennusteet
- **THEN** molemmat `multipointcoverage`-pyynnöt käyttävät samaa pistettä leveysaste,pituusaste-järjestyksessä ja samaa UTC-hakuikkunaa. `fmi::forecast::edited::weather::scandinavia::point::multipointcoverage` pyytää vain `Temperature`, `WeatherSymbol3`, `WindSpeedMS`, `WindDirection`, `HourlyMaximumGust`, `Precipitation1h` ja `FeelsLike`. `fmi::forecast::harmonie::surface::point::multipointcoverage` pyytää vain `WindSpeedMS`, `WindDirection` ja `WindGust`.

## ADDED Requirements

### Requirement: Editedin tuntuu kuin -ennusteen esitys
Näkymän SHALL näyttää ”Tuntuu kuin” Editedin ennusteena oletetussa °C-yksikössä omassa sarakkeessaan ilman lämpötilan rinnalla. Arvo SHALL kohdistaa UTC-voimassaoloajan mukaan ja näyttää sen kattavuuden ja Editedin lähdetilan tuulivalinnasta riippumatta.

#### Scenario: Tuulen lähteeksi valitaan HARMONIE
- **WHEN** Editedillä on ilman lämpötila ja kelvollinen `FeelsLike` samalle voimassaoloajalle ja tuulelle valitaan HARMONIE
- **THEN** molemmat Edited-arvot näkyvät erillisinä samalla tuntirivillä, ja tuulisarakkeissa näkyy vain HARMONIEn tuuli.

#### Scenario: Saatavilla on vain HARMONIEn tuuli
- **WHEN** näkyvällä tuntirivillä on HARMONIEn tuulitietoja mutta ei Edited-pistettä
- **THEN** ”Tuntuu kuin” näkyy puuttuvana ja HARMONIEn saatavilla olevat tuuliarvot näkyvät.

### Requirement: Tuntuu kuin -ennusteen puutteet ja kattavuus
Version 2 säärajapinnan Edited-osion SHALL palauttaa `points[].feelsLike` lukuna tai `null`-arvona, `units.feelsLike` oletettuna °C-yksikkönä ja `coverage.feelsLike` viimeisenä näytettävänä voimassaoloaikana tai `null`-arvona. Näkymän SHALL näyttää puuttuvat tunnit ilman korvausarvoa ja ilmoittaa suureen oma tuleva kattavuus.

#### Scenario: Puuttuva tunti ja todellinen nolla
- **WHEN** yhdellä tunnilla `FeelsLike` puuttuu tai on epäkelpo ja toisella tunnilla arvo on kelvollinen nolla
- **THEN** ensimmäisellä tunnilla lukee ”Puuttuu” ja toisella näytetään nolla oletetussa yksikössä. Kattavuus perustuu vain kelvollisiin tuleviin arvoihin.

#### Scenario: Kattavuus päättyy ennen tuuliennustetta
- **WHEN** viimeinen kelvollinen `FeelsLike` päättyy ennen viimeistä tuuliarvoa ja näkymän palvelinaikaan perustuva kello ohittaa sen ilman uutta vastausta
- **THEN** ”Tuntuu kuin” -kattavuus ilmoitetaan ensin omalla viimeisellä ajallaan ja sitten sanoin ”ei tulevia arvoja”. Tuulen kattavuus pysyy omana tietonaan.

#### Scenario: Vanha välimuisti tai rajapintavastaus
- **WHEN** aiemmin tallennetussa Edited-ennusteessa ei ole `FeelsLike`-kenttää tai päivitetty selain saa version 2 vastauksen ilman uusia kenttiä
- **THEN** ”Tuntuu kuin” ja sen kattavuus näkyvät puuttuvina ja aiemmin saatavilla olleet ennustetiedot näkyvät normaalisti.

### Requirement: Tuntuu kuin -kentän lähdetila ja julkaisuehdot
Editedin `FeelsLike` SHALL käyttää saman vastauksen viiteaikaa, tuoreutta ja hakutilaa. Valinnaisen kentän saatavuus ei SHALL muuttaa Editedin nykyisiä lämpötilaan ja tuuleen perustuvia julkaisuehtoja eikä HARMONIEn tai vedenkorkeuden tilaa.

#### Scenario: Valinnainen sarake puuttuu
- **WHEN** muuten kelvollisessa Edited-vastauksessa ei ole `FeelsLike`-kenttää
- **THEN** saatavilla olevat Edited-arvot julkaistaan nykyisillä ehdoilla ja ”Tuntuu kuin” ilmoitetaan puuttuvaksi.

#### Scenario: Vastauksessa on vain tuntuu kuin -arvoja
- **WHEN** Edited-vastauksessa on tulevia `FeelsLike`-arvoja, mutta ei yhtään kelvollista tulevaa lämpötila- tai tuuliarvoa
- **THEN** Edited-haku epäonnistuu nykyisten julkaisuehtojen mukaan ja viimeinen kelvollinen Edited-ennuste säilyy.

#### Scenario: Lähdeviite on ristiriitainen
- **WHEN** `FeelsLike`-kentän metatietoviite tai ilmoitettu yksikkö on ristiriidassa näytteeseen ja hyväksyttyyn oletukseen perustuvan tulkinnan kanssa
- **THEN** Editedin hakuyritys ilmoitetaan epäonnistuneeksi ja viimeinen kelvollinen ennuste näytetään alkuperäisine lähdeaikoineen ja niiden mukaisella tuoreustilalla. Editedin hakuhäiriö näkyy välittömästi; palvelimen lokiin kirjataan selkeä syy sekä viiteristiriidassa odotettu ja saatu viite. HARMONIE sekä vedenkorkeus jatkavat omilla tiloillaan.
