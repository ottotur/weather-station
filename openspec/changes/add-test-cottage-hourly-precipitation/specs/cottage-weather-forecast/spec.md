# Spec Delta

## MODIFIED Requirements

### Requirement: Rajattu pisteennusteen haku
Palvelimen SHALL hakea Edited- ja HARMONIE-piste-ennusteet samalle testimökkipisteelle (oletus 60.434318, 26.687825) tuntiaskeleella ja enintään 48 tunnin hakuikkunalla. Lämpötila, sääsymboli ja tuntisade SHALL hakea Editedistä, tuuli molemmista.

#### Scenario: Piste ja suureet
- **WHEN** palvelin hakee ennusteet
- **THEN** molemmat `multipointcoverage`-pyynnöt käyttävät samaa pistettä leveysaste,pituusaste-järjestyksessä ja samaa UTC-hakuikkunaa. `fmi::forecast::edited::weather::scandinavia::point::multipointcoverage` pyytää vain `Temperature`, `WeatherSymbol3`, `WindSpeedMS`, `WindDirection`, `HourlyMaximumGust` ja `Precipitation1h`. `fmi::forecast::harmonie::surface::point::multipointcoverage` pyytää vain `WindSpeedMS`, `WindDirection` ja `WindGust`.

## ADDED Requirements

### Requirement: Editedin tuntisateen aikaväli ja yksikkö
Tuntisade SHALL esittää Editedin UTC-aikaleimaan päättyvän edeltävän tunnin ennustettuna sademääränä millimetreinä. Rajapinnan SHALL välittää lukuarvo ilman kerrointa tai pyöristystä. Näkymä MAY pyöristää arvon enintään kahteen desimaaliin, jolloin hyvin pieni positiivinen määrä voi näkyä `0 mm`:nä; puuttuva arvo SHALL esittää siitä erillisenä. Näkymän SHALL esittää välin molemmat rajat `Europe/Helsinki`-ajassa ja erottaa päivämäärät ja UTC-siirtymät tarvittaessa.

#### Scenario: UTC-vuorokauden raja
- **WHEN** kelvollisen täyden tunnin arvo `0.3` on aikaleimalla `2026-12-08T00:00:00Z`
- **THEN** rajapinta palauttaa numeron `0.3` yksikössä `mm` samalla UTC-aikaleimalla, ja näkymä näyttää ennustetun määrän `0,3 mm` Suomessa 8.12. klo 01–02.

#### Scenario: Suomen vuorokauden raja
- **WHEN** sadejakso päättyy `2026-12-07T22:00:00Z`
- **THEN** väli näytetään Suomen ajassa 7.12. klo 23–8.12. klo 00.

#### Scenario: Toistuva paikallistunti
- **WHEN** eri UTC-aikaleimoihin päättyvät sadejaksot osuvat syksyn toistuvalle paikallistunnille
- **THEN** jaksot pysyvät erillisinä ja näytetyt UTC-siirtymät erottavat samannimiset kellonajat.

### Requirement: Tuntisateen puuttuvat arvot
Editedin rajapinnan SHALL palauttaa sadearvo `mm`-yksikössä tai `null` ja säilyttää aito nolla. Sateelle ei SHALL keksiä korvaavia arvoja eikä ennustepisteitä. Kokonaan `NaN`-arvoista koostuva lähderivi ei SHALL muodostaa ennustepistettä; yhteinen aukkorivi voi edelleen osoittaa puuttuvan tunnin.

#### Scenario: Nolla ja muuttujakohtainen puute
- **WHEN** täyden tunnin sadearvo on `0` ja toisella tunnilla sadearvo on `NaN` tai puuttuu, mutta lämpötila on saatavilla
- **THEN** ensimmäiselle tunnille näytetään `0 mm`, toiselle puuttuva sade (`null`) ja saatavilla oleva lämpötila.

#### Scenario: Koko tunti puuttuu
- **WHEN** kahden Edited-pisteen välistä puuttuu tunti tai sen lähderivi sisältää vain `NaN`-arvoja
- **THEN** väli näkyy ennusteaukkona ilman sateelle keksittyä arvoa, vaikka samalla tunnilla on HARMONIEn tuulitietoa.

### Requirement: Täysien tuntien sadekattavuus
Sateen kattavuuteen ja tuntisateena näytettäviin arvoihin SHALL hyväksyä vain kelvolliset täydet tunnit, joiden koko väli mahtuu kuluvan UTC-tunnin alusta palvelinaikaan + 48 h ulottuvaan ennusteikkunaan. Jo alkanut kuluva tunti SHALL näyttää koko tunnin ennusteena, ei jäljellä olevan ajan sateena. Editedin rajapinnan SHALL ilmoittaa ikkunan viimeinen hyväksytty päättymisaika tai `null`. Näkymän SHALL näyttää sateen ajantasainen kattavuus ja sisäiset aukot myös API-vastausten välillä.

#### Scenario: Kuluva tunti näytetään
- **WHEN** palvelinaika on klo 12.30 UTC ja sadearvot päättyvät klo 13.00 ja 14.00 UTC
- **THEN** kelvolliset klo 12–13 ja 13–14 näytetään ja lasketaan mukaan kattavuuteen. Klo 12–13 arvo tarkoittaa koko tunnin määrää. Muiden suureiden aikarajaus säilyy.

#### Scenario: Tasatunnista poikkeava arvo ja lyhyempi kattavuus
- **WHEN** viimeinen hyväksytty täysi tunti päättyy klo 15.00, seuraava sadearvo päättyy tasatunnista poiketen klo 15.30 ja lämpötila jatkuu klo 18.00:aan
- **THEN** sateen kattavuus päättyy klo 15.00, klo 15.30:n sadearvoa ei esitetä täyden tunnin määränä ja lämpötilan kattavuus päättyy edelleen klo 18.00.

#### Scenario: Täysi tunti aukon jälkeen
- **WHEN** tasatunnille päättyvä kelvollinen sadearvo on kokonaan ennusteikkunassa, mutta edeltävä lähderivi puuttuu
- **THEN** kyseinen sadearvo hyväksytään sovitun tuntitulkinnan mukaan ja edeltävä tunti jää aukoksi.

#### Scenario: Näkymän kello etenee ilman uutta vastausta
- **WHEN** näkymän palvelinaikaan perustuva kello ohittaa viimeisen näytetyn sadejakson alun eikä uutta API-vastausta ole
- **THEN** koko tunnin sademäärä ja kattavuus säilyvät jakson loppuun asti. Kun kello saavuttaa jakson lopun, sademäärä poistuu eikä sateelle ilmoiteta tulevia arvoja; muiden suureiden aikarajaus säilyy.

### Requirement: Tuntisateen lähdetila ja yhteensopivuus
Tuntisateen SHALL käyttää Editedin lähdeaikoja, tuoreutta ja hakutilaa tuulen näyttövalinnasta riippumatta. Sateen saatavuus ei SHALL muuttaa Editedin julkaisuehtoja eikä HARMONIEn tai vedenkorkeuden tilaa.

#### Scenario: Vain HARMONIEn tuuli näkyvissä
- **WHEN** käyttäjä valitsee tuulelle HARMONIEn
- **THEN** sade ja sen lähdetila näytetään edelleen Editedistä.

#### Scenario: Sadekenttä tai vanhan välimuistin sadearvo puuttuu
- **WHEN** muuten kelvollisesta Edited-vastauksesta puuttuu sadekenttä tai palvelin lukee ennen muutosta tallennetun kelvollisen Edited-välimuistin
- **THEN** muut kelvolliset kentät säilyvät alkuperäisine aikoineen ja sade näkyy puuttuvana.

#### Scenario: Saatavilla on vain sadearvoja
- **WHEN** Edited-vastauksessa on sadearvoja mutta ei yhtään kelvollista tulevaa lämpötila- tai tuuliarvoa
- **THEN** Edited-haku epäonnistuu nykyisten julkaisuehtojen mukaisesti, viimeinen kelvollinen Edited-ennuste säilyy ja HARMONIE sekä vedenkorkeus pysyvät riippumattomina.

#### Scenario: Vain Edited-haku epäonnistuu
- **WHEN** Edited-haku epäonnistuu, edellisen kelvollisen ennusteen sateella on vielä kokonainen tuleva tunti ja HARMONIEn sekä vedenkorkeuden haut onnistuvat
- **THEN** näkymä näyttää Editedin hakuhäiriön sekä viimeksi talletetun sademäärän, kattavuuden ja alkuperäisen viiteajan. HARMONIEn ja vedenkorkeuden onnistuneiden hakujen arvot näkyvät omilla tiedoillaan.

#### Scenario: Vanha rajapintavastaus ilman sadekenttää
- **WHEN** selain saa version 2 vastauksen ilman uusia sadekenttiä
- **THEN** sade ja sen kattavuus näkyvät puuttuvina ja muut ennustetiedot näkyvät normaalisti.
