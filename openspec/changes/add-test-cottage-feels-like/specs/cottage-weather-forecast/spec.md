# Spec Delta

## MODIFIED Requirements

### Requirement: Rajattu pisteennusteen haku
Palvelimen SHALL hakea Edited- ja HARMONIE-piste-ennusteet samalle testimökkipisteelle (oletus 60.434318, 26.687825) tuntiaskeleella ja enintään 48 tunnin hakuikkunalla. Lämpötila, sääsymboli ja tuntisade SHALL hakea Editedistä, tuuli molemmista ja ”Tuntuu kuin” -ennuste HARMONIEsta.

#### Scenario: Piste ja suureet
- **WHEN** palvelin hakee ennusteet
- **THEN** molemmat `multipointcoverage`-pyynnöt käyttävät samaa pistettä leveysaste,pituusaste-järjestyksessä ja samaa UTC-hakuikkunaa. `fmi::forecast::edited::weather::scandinavia::point::multipointcoverage` pyytää vain `Temperature`, `WeatherSymbol3`, `WindSpeedMS`, `WindDirection`, `HourlyMaximumGust` ja `Precipitation1h`. `fmi::forecast::harmonie::surface::point::multipointcoverage` pyytää vain `WindSpeedMS`, `WindDirection`, `WindGust` ja `FeelsLike`.

## ADDED Requirements

### Requirement: HARMONIEn tuntuu kuin -ennusteen esitys
Näkymän SHALL näyttää ”Tuntuu kuin” erillään Editedin ilman lämpötilasta. Arvo SHALL nimetä HARMONIEn ennusteeksi ja esittää FMI:n vahvistamassa yksikössä UTC-voimassaoloajan mukaan kohdistetulla tuntirivillä. Tuulivalinta ei SHALL piilottaa arvoa, sen kattavuutta eikä HARMONIEn lähdetilaa.

#### Scenario: Ennuste molemmista lähteistä samalle tunnille
- **WHEN** Editedillä on ilman lämpötila ja HARMONIElla kelvollinen `FeelsLike` samalle voimassaoloajalle
- **THEN** molemmat arvot näkyvät erillisinä samalla rivillä myös Edited-tuulivalinnalla.

#### Scenario: HARMONIE-arvo ilman Edited-riviä
- **WHEN** voimassaoloajalle on kelvollinen `FeelsLike` mutta ei Edited-pistettä, ja tuulelle on valittu Edited
- **THEN** HARMONIE-arvo näkyy omalla tuntirivillään, Editedin kentät näkyvät puuttuvina ja HARMONIEn tuulisarakkeet pysyvät piilossa.

### Requirement: Tuntuu kuin -ennusteen puutteet ja kattavuus
Version 2 säärajapinnan SHALL palauttaa HARMONIEn `points[].feelsLike` lukuna tai `null`-arvona, `units.feelsLike` vahvistettuna yksikkönä ja `coverage.feelsLike` viimeisenä näytettävänä voimassaoloaikana tai `null`-arvona. Näkymän SHALL näyttää puuttuvat tunnit ilman korvausarvoa ja ilmoittaa suureen oma tuleva kattavuus.

#### Scenario: Puuttuva tunti ja todellinen nolla
- **WHEN** yhdellä tunnilla `FeelsLike` puuttuu tai on epäkelpo ja toisella tunnilla arvo on kelvollinen nolla
- **THEN** ensimmäisellä tunnilla lukee ”Puuttuu” ja toisella näytetään nolla vahvistetussa yksikössä. Kattavuus perustuu vain kelvollisiin tuleviin arvoihin.

#### Scenario: Kattavuus päättyy ennen tuuliennustetta
- **WHEN** viimeinen kelvollinen `FeelsLike` päättyy ennen viimeistä tuuliarvoa ja näkymän palvelinaikaan perustuva kello ohittaa sen ilman uutta vastausta
- **THEN** ”Tuntuu kuin” -kattavuus ilmoitetaan ensin omalla viimeisellä ajallaan ja sitten sanoin ”ei tulevia arvoja”. Tuulen kattavuus pysyy omana tietonaan.

#### Scenario: Vanha välimuisti tai rajapintavastaus
- **WHEN** aiemmin tallennetussa HARMONIE-ennusteessa ei ole `FeelsLike`-kenttää tai päivitetty selain saa version 2 vastauksen ilman uusia kenttiä
- **THEN** ”Tuntuu kuin” ja sen kattavuus näkyvät puuttuvina ja aiemmin saatavilla olleet ennustetiedot näkyvät normaalisti.

### Requirement: Tuntuu kuin -kentän lähdetila ja julkaisuehdot
HARMONIEn `FeelsLike` SHALL käyttää saman vastauksen viiteaikaa, tuoreutta ja hakutilaa. Valinnaisen kentän saatavuus ei SHALL muuttaa HARMONIEn nykyisiä tuuleen perustuvia julkaisuehtoja eikä Editedin tai vedenkorkeuden tilaa.

#### Scenario: Valinnainen sarake puuttuu
- **WHEN** muuten kelvollisessa HARMONIE-vastauksessa ei ole `FeelsLike`-kenttää
- **THEN** tuulitiedot julkaistaan nykyisillä ehdoilla ja ”Tuntuu kuin” ilmoitetaan puuttuvaksi.

#### Scenario: Vastauksessa on vain tuntuu kuin -arvoja
- **WHEN** vastauksessa on tulevia `FeelsLike`-arvoja, mutta ei yhtään kelvollista tulevaa tuuliarvoa
- **THEN** HARMONIE-haku epäonnistuu nykyisten julkaisuehtojen mukaan ja viimeinen kelvollinen HARMONIE-ennuste säilyy.

#### Scenario: Lähdeviite on ristiriitainen
- **WHEN** `FeelsLike`-kentän metatietoviite tai yksikkö on ristiriidassa vahvistetun kenttäsopimuksen kanssa
- **THEN** HARMONIE-haku ilmoitetaan epäonnistuneeksi ja viimeinen kelvollinen ennuste näytetään alkuperäisine lähdeaikoineen ja tuoreustiloineen. Edited ja vedenkorkeus jatkavat omilla tiloillaan.
