# Spec Delta

## MODIFIED Requirements

### Requirement: Rajattu pisteennusteen haku
Palvelimen SHALL hakea Edited- ja HARMONIE-piste-ennusteet samalle testimökkipisteelle (oletus 60.434318, 26.687825) tuntiaskeleella ja enintään 48 tunnin hakuikkunalla. Lämpötila, sääsymboli ja tuntisade SHALL hakea Editedistä, tuuli molemmista.

#### Scenario: Piste ja suureet
- **WHEN** palvelin hakee ennusteet
- **THEN** molemmat `multipointcoverage`-pyynnöt käyttävät samaa pistettä leveysaste,pituusaste-järjestyksessä ja samaa UTC-hakuikkunaa. `fmi::forecast::edited::weather::scandinavia::point::multipointcoverage` pyytää vain `Temperature`, `WeatherSymbol3`, `WindSpeedMS`, `WindDirection`, `HourlyMaximumGust` ja `Precipitation1h`. `fmi::forecast::harmonie::surface::point::multipointcoverage` pyytää vain `WindSpeedMS`, `WindDirection` ja `WindGust`.

## ADDED Requirements

### Requirement: Editedin tuntisateen aikaväli ja yksikkö
Tuntisade SHALL esittää Editedin UTC-aikaleimaan päättyvän edeltävän tunnin ennustettuna sademääränä millimetreinä ilman lukuarvon muunnosta. Näkymän SHALL esittää välin molemmat rajat `Europe/Helsinki`-ajassa ja erottaa UTC-siirtymät tarvittaessa. Tuulen näyttövalinta ei SHALL vaihtaa sateen lähdettä.

#### Scenario: UTC-vuorokauden raja
- **WHEN** kelvollisen täyden tunnin arvo `0.3` on aikaleimalla `2026-12-08T00:00:00Z`
- **THEN** näkymä näyttää ennustetun määrän `0,3 mm` Suomessa 8.12. klo 01–02 ja rajapinnan UTC-aikaleima pysyy ennallaan.

#### Scenario: Toistuva paikallistunti
- **WHEN** eri UTC-aikaleimoihin päättyvät sadejaksot osuvat syksyn toistuvalle paikallistunnille
- **THEN** jaksot pysyvät erillisinä ja näytetyt UTC-siirtymät erottavat samannimiset kellonajat.

#### Scenario: Vain HARMONIEn tuuli näkyvissä
- **WHEN** käyttäjä valitsee tuulelle HARMONIEn
- **THEN** sade ja sen lähdetila näytetään edelleen Editedistä.

### Requirement: Tuntisateen puuttuvat arvot
Editedin rajapinnan SHALL palauttaa sadearvo `mm`-yksikössä tai `null` ja säilyttää aito nolla. Sateelle ei SHALL keksiä korvaavia arvoja eikä ennustepisteitä. Kokonaan `NaN`-arvoista koostuva lähderivi ei SHALL muodostaa ennustepistettä; yhteinen aukkorivi voi edelleen osoittaa puuttuvan tunnin.

#### Scenario: Nolla ja muuttujakohtainen puute
- **WHEN** täyden tunnin sadearvo on `0` ja toisella tunnilla sadearvo on `NaN` tai puuttuu, mutta lämpötila on saatavilla
- **THEN** ensimmäiselle tunnille näytetään `0 mm`, toiselle puuttuva sade (`null`) ja saatavilla oleva lämpötila.

#### Scenario: Koko tunti puuttuu
- **WHEN** kahden Edited-pisteen välistä puuttuu tunti tai sen lähderivi sisältää vain `NaN`-arvoja
- **THEN** väli näkyy ennusteaukkona ilman sateelle keksittyä arvoa, vaikka samalla tunnilla on HARMONIEn tuulitietoa.

### Requirement: Täysien tuntien sadekattavuus
Sateen kattavuuteen ja tuntisateena näytettäviin arvoihin SHALL hyväksyä vain kelvolliset täydet tunnit, joiden koko väli on palvelinajan ja palvelinajan + 48 h välissä. Editedin rajapinnan SHALL ilmoittaa sateen viimeinen hyväksytty päättymisaika tai `null`. Näkymän SHALL näyttää sateen oma kattavuus ja sisäiset aukot.

#### Scenario: Tunti leikkaa näyttöikkunan reunaa
- **WHEN** palvelinaika on klo 12.30 UTC ja sadearvot päättyvät klo 13.00 ja 14.00 UTC
- **THEN** klo 12–13 ei näytetä tuntisateena eikä lasketa mukaan kattavuuteen, mutta kelvollinen klo 13–14 näytetään. Muiden suureiden aikarajaus säilyy.

#### Scenario: Vajaa jakso ja lyhyempi kattavuus
- **WHEN** viimeinen hyväksytty täyden tunnin sadearvo on klo 15.00, seuraava jakso tiedetään vajaaksi ja lämpötila jatkuu klo 18.00:aan
- **THEN** sateen kattavuus päättyy klo 15.00, vajaan jakson sadearvoa ei esitetä täyden tunnin määränä ja lämpötilan kattavuus päättyy edelleen klo 18.00.

### Requirement: Tuntisateen lähdetila ja yhteensopivuus
Tuntisateen SHALL käyttää Editedin lähdeaikoja, tuoreutta ja hakutilaa. Sateen saatavuus ei SHALL muuttaa Editedin julkaisuehtoja eikä HARMONIEn tai vedenkorkeuden tilaa.

#### Scenario: Sadekenttä tai vanhan välimuistin sadearvo puuttuu
- **WHEN** muuten kelvollisesta Edited-vastauksesta puuttuu sadekenttä tai palvelin lukee ennen muutosta tallennetun kelvollisen Edited-välimuistin
- **THEN** muut kelvolliset kentät säilyvät alkuperäisine aikoineen ja sade näkyy puuttuvana.

#### Scenario: Saatavilla on vain sadearvoja
- **WHEN** Edited-vastauksessa on sadearvoja mutta ei yhtään kelvollista tulevaa lämpötila- tai tuuliarvoa
- **THEN** Edited-haku epäonnistuu nykyisten julkaisuehtojen mukaisesti, viimeinen kelvollinen Edited-ennuste säilyy ja HARMONIE sekä vedenkorkeus pysyvät riippumattomina.
