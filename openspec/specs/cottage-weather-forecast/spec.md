# cottage-weather-forecast Specification

## Purpose

Tarjota testimökkipisteelle jäljitettävä lämpötila- ja tuuliennuste niin, että käyttäjä näkee todellisen kattavuuden ja epävarmuudet.

## Requirements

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

### Requirement: Keskitetty päivitys
Palvelimen SHALL aloittaa kummankin lähteen haku käynnistyessä ja sen jälkeen 60 minuutin välein riippumatta selainten määrästä tai näyttövalinnoista. Saman lähteen päällekkäiset haut SHALL estää; hakuvirhe ei SHALL käynnistää tiheää uusintasilmukkaa.

#### Scenario: Useita selaimia ja hidas lähde
- **WHEN** useita selaimia avaa näkymän tai vaihtaa näyttövalintaa aiemman FMI-haun ollessa kesken
- **THEN** selainpyynnöt eivät aloita FMI-hakuja eikä samalle lähteelle synny päällekkäistä hakua. Toisen lähteen päivitys ei odota hidasta hakua.

### Requirement: Lähdeaineiston turvallinen tarkistus
Ennen julkaisua järjestelmän SHALL tarkistaa vastauksen rakenne, piste, aikaleimat, suureiden nimet ja yksiköt sekä arvojen kelvollisuus. Virheellinen, väärään pisteeseen kohdistuva tai kokonaan ilman tulevia kelvollisia arvoja oleva vastaus ei SHALL korvata viimeistä kelvollista ennustetta.

#### Scenario: Virheellinen vastaus
- **WHEN** lähde palauttaa HTTP 200 -vastauksena WFS-virheen tai ristiriitaisen yksikön
- **THEN** haku ilmoitetaan epäonnistuneeksi ja aiempi tarkistettu ennuste säilyy.

#### Scenario: Kenttäviite ja kattavuussääntö
- **WHEN** kenttien viitteet vastaavat dokumentoitua FMI-metatietoa, vaikka URL-kyselyparametrien järjestys poikkeaa näytteestä, ja `coverageFunction` sisältää näytteen `Linear`-säännön
- **THEN** yksiköt tulkitaan dokumentoidun kenttäkohtaisen sopimuksen mukaan ilman ajonaikaista metatietohakua.

#### Scenario: Tuntematon viite tai puuttuva kattavuussääntö
- **WHEN** kenttäviite tai yksikkö on tuntematon tai ristiriitainen, tai `coverageFunction` puuttuu tai sisältää tuntemattoman säännön
- **THEN** vastaus hylätään eikä aiempaa kelvollista ennustetta korvata.

#### Scenario: Palautetun pisteen etäisyys
- **WHEN** palautetun pisteen metrinen etäisyys pyydetystä pisteestä on alle yksi metri ja muut sijainnin tarkistukset täyttyvät
- **THEN** pyöristysero hyväksytään; tasan yhden metrin tai suurempi etäisyys hylätään.

#### Scenario: Malliaika ja paikalliset aikaviitteet
- **WHEN** malliaikaparametri on näytteen kaltainen ja yksiselitteinen tai aika viittaa saman dokumentin yksiselitteiseen oikeantyyppiseen aikaobjektiin
- **THEN** vastaava aika hyväksytään muiden aikavalidointien täyttyessä; ulkoista viitettä ei haeta.

#### Scenario: Epäselvä malliaika tai aikaviite
- **WHEN** malliaikaparametri on moniselitteinen tai aikaviite on ulkoinen, puuttuva tai moniselitteinen
- **THEN** vastaus hylätään ilman ulkoisen viitteen hakua.

### Requirement: Suureiden merkitys
Ennusteen SHALL esittää lämpötila °C, keskituuli ja puuska m/s sekä tuulen tulosuunta asteina. Molemmissa lähteissä tuulen nopeus ja tulosuunta ovat tunnin keskiarvoja. Arvot SHALL esittää ennusteina. HARMONIEn `WindGust` tarkoittaa tunnin suurinta kolmen sekunnin keskituulta. Editedin `HourlyMaximumGust` SHALL esittää tunnin suurimpana puuskana ilman oletusta samasta keskiarvotusjaksosta.

#### Scenario: Tulosuunta
- **WHEN** lähteen kelvollinen tuulensuunta on 180 astetta
- **THEN** näkymä kertoo tuulen tulevan etelästä, ei puhaltavan etelään.

#### Scenario: Tyynen tulkinta epävarma
- **WHEN** suunta on nolla astetta tai tuuli on nolla
- **THEN** nollaa ei tulkita automaattisesti tyynen erikoiskoodiksi eikä puuttuvaa suuntaa pohjoiseksi.

#### Scenario: Puuskakentät eivät korvaa toisiaan
- **WHEN** Editedin `HourlyMaximumGust` puuttuu ja HARMONIEn `WindGust` on saatavilla
- **THEN** Editedin puuska merkitään puuttuvaksi ja HARMONIEn puuska näytetään vain omalla lähteellään.

### Requirement: Puuttuvien arvojen säilyttäminen
Järjestelmän SHALL käsitellä puuttuvat, nil-, NaN-, äärettömät ja tuntemattomat arvot puuttuvina eikä SHALL muuntaa niitä nolliksi tai korvata niitä laskennallisesti. Aikavälien aukot ja yksittäisten kenttien puutteet SHALL säilyttää erillisinä.

#### Scenario: Yhden kentän aukko
- **WHEN** tunnin lämpötila ja keskituuli ovat saatavilla mutta puuska puuttuu
- **THEN** saatavilla olevat arvot näytetään ja puuska merkitään puuttuvaksi ilman arvioitua korvausarvoa.

#### Scenario: Epäkelpo tuuliarvo
- **WHEN** keskituuli tai puuska on negatiivinen tai tuulensuunta on alueen 0–360° ulkopuolella
- **THEN** vain kyseinen arvo käsitellään puuttuvana eikä sitä korvata laskennallisesti.

#### Scenario: Koko tunti puuttuu
- **WHEN** lähdesarjassa on kahden tunnin mittainen aikaleimaväli
- **THEN** väli ilmaistaan aukkona eikä sitä täytetä keksityillä ennustearvoilla.

### Requirement: Todellinen tuleva kattavuus
Rajapinnan SHALL palauttaa vain voimassaoloajat välillä nykyhetki ≤ aika ≤ nykyhetki + 48 h ja ilmoittaa kullekin lähteelle ja suureelle viimeinen näytettävä äärellinen aika tai sen puuttuminen. Näkymän SHALL esittää näkyvien sarjojen todellinen kattavuus ja sisäiset aukot.

#### Scenario: Osittainen loppu
- **WHEN** lämpötila ulottuu 40 tunnin päähän mutta yhden lähteen puuska vain 20 tunnin päähän
- **THEN** molempien todelliset viimeiset ajat näytetään eikä kummallekaan luvata täyttä 48 tuntia.

#### Scenario: Aika kuluu ilman uutta hakua
- **WHEN** ennusteen aikaleima on mennyt nykyhetken ohi
- **THEN** sitä ei enää esitetä tulevana ennusteena riippumatta ennusteen tuoreustilasta.

### Requirement: Erilliset lähdeajat ja vanhentuminen
Järjestelmän SHALL säilyttää kummankin lähteen `analysisTime`, `resultTime`, hakuaika ja ennusteen voimassaoloajat erillisinä. Lähteen ennuste SHALL merkitä vanhentuneeksi, kun sen viiteajan ikä ylittää 12 tuntia; täsmälleen 12 tunnin ikäinen ennuste on vielä tuore.

#### Scenario: Vanha ajo haetaan uudelleen
- **WHEN** yli 12 tuntia vanha ennuste haetaan uudelleen onnistuneesti
- **THEN** sama ennuste pysyy vanhentuneena eikä uutta hakua tai tulosaikaa esitetä viiteaikana. Toisen lähteen tuoreus ei muutu.

### Requirement: Hakuhäiriön riippumaton esitys
Järjestelmän SHALL ilmoittaa kummankin lähteen viimeisimmän hakuyrityksen tulos erillään ennusteen tuoreudesta. Hakuhäiriö SHALL näyttää viimeistään, kun kyseisen lähteen viimeisestä onnistuneesta hausta on kulunut vähintään kaksi tuntia; ilman onnistunutta hakua aikaraja lasketaan käynnistyksestä.

#### Scenario: Raja ja toipuminen
- **WHEN** yhden lähteen onnistuneesta hausta on tasan kaksi tuntia eikä uudempaa onnistumista ole
- **THEN** kyseisen lähteen hakuhäiriö näkyy, vaikka ennuste olisi vielä tuore. Saman lähteen seuraava onnistunut haku poistaa häiriön.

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

### Requirement: Paikallinen tilarajapinta
`GET /api/weather/cottage` SHALL tarjota versioidun JSON-vastauksen myös puuttuvassa ja osittaisessa tilassa. Vastaus SHALL sisältää palvelinajan, käytössä olevan mökkisijainnin koordinaatit ja valinnaisen asetetun nimen sekä kummallekin lähteelle kentät, yksiköt, lähdeajat, tuoreuden, kenttäkohtaisen kattavuuden ja hakutilan. Puuttuvat ennustearvot SHALL esittää null-arvoina.

#### Scenario: Tyhjä käynnistys
- **WHEN** ennustetta ei ole tallessa eikä kumpikaan lähde vastaa
- **THEN** rajapinta palauttaa käytössä olevan mökkisijainnin koordinaatit, molempien lähteiden puuttuvat ennusteet ja hakutilat ilman tekaistuja arvoja.

#### Scenario: Vain toinen lähde onnistuu
- **WHEN** vain toinen lähde palauttaa kelvollisen ennusteen
- **THEN** paikallinen rajapinta tarjoaa onnistuneen lähteen tiedot ja epäonnistuneen lähteen tilan samassa vastauksessa.

### Requirement: Ymmärrettävä näkymä ja lähdemerkintä
Näkymän SHALL esittää tuntikohtaiset arvot, puutteet, nimetty ennusteen viiteaika, tuoreus ja hakuhäiriö lähteittäin luettavasti myös mobiilikoossa. Aikojen SHALL käyttää Europe/Helsinki-aikavyöhykettä ja erottaa tarvittaessa UTC-siirtymä. Näkymän SHALL nimetä FMI:n Edited-ennuste ja HARMONIE (MEPS) -pistesääennuste sekä mainita Ilmatieteen laitoksen avoin data ja CC BY 4.0.

#### Scenario: Kesäaikasiirtymä
- **WHEN** kaksi eri ennusteaikaa esitetään samalla paikallisella kellonajalla kesäajan päättyessä
- **THEN** aikavyöhykkeen UTC-siirtymä erottaa ajat toisistaan.

#### Scenario: Palvelinyhteys katkeaa
- **WHEN** selain ei saa paikallista rajapintaa mutta vanha vastaus on näkyvissä
- **THEN** näkymä ilmoittaa yhteyden katkeamisesta ja siitä ettei tietojen tuoreutta voi varmistaa.

#### Scenario: Lähteiden viiteajat vertailussa
- **WHEN** Molemmat-tila on käytössä ja FMI-haut on tehty samanaikaisesti mutta ennusteiden viiteajat eroavat
- **THEN** näkymä näyttää molemmat viiteajat omilla lähdenimillään Suomen ajassa; hakuaikaa tai tulosaikaa ei esitetä viiteaikana.

#### Scenario: Lähteen viiteaika puuttuu
- **WHEN** Molemmat-tila on käytössä ja toisella lähteellä ei ole ennustetta
- **THEN** puuttuvan lähteen viiteaika merkitään puuttuvaksi ja toimivan lähteen viiteaika näytetään.

### Requirement: Tuntikohtainen säätila
Näkymän SHALL näyttää nykyisessä tuntitaulukossa FMI:n dokumentoitua `WeatherSymbol3`-koodia vastaava suomenkielinen säätilateksti ja paikallinen kuvake. Säätilan SHALL olla ymmärrettävä pelkän tekstin perusteella.

#### Scenario: Tunnettu koodi
- **WHEN** näytettävän tunnin koodi on `3`
- **THEN** rivillä näkyy ”Pilvistä” ja sitä vastaava kuvake ilman ulkoista selainhakua.

#### Scenario: Tuntematon tai puuttuva arvo
- **WHEN** tuntirivin koodi on tuntematon, ei-kokonaisluku tai puuttuu
- **THEN** säätila merkitään puuttuvaksi ilman korvaavaa säätilaa tai kuvaketta, ja saatavilla olevat lämpötila- ja tuuliarvot näytetään.

### Requirement: Säätilan kattavuus ja yhteensopivuus
Säärajapinnan SHALL palauttaa Editedin tunnettu säätilakoodi tai `null` ja sen oma viimeinen näytettävä voimassaoloaika tai `null`. Näkymän SHALL näyttää säätilan kattavuus erikseen. Sääsymbolin saatavuus ei SHALL muuttaa muiden kenttien julkaisu- tai tuoreusehtoja eikä vedenkorkeuden tilaa.

#### Scenario: Säätila kattaa lyhyemmän jakson
- **WHEN** viimeinen tunnettu säätilakoodi on aikaisempi kuin viimeinen kelvollinen lämpötila
- **THEN** säätilalle näytetään oma viimeinen aika, ja myös myöhemmät lämpötila-arvot näkyvät.

#### Scenario: Lisäkenttä puuttuu
- **WHEN** muuten kelvollisessa Edited-vastauksessa ei ole `WeatherSymbol3`-kenttää
- **THEN** vastaus hyväksytään, kelvolliset lämpötila- ja tuuliarvot julkaistaan alkuperäisine aikoineen ja säätila näkyy puuttuvana.

#### Scenario: Ainoastaan sääsymbolit ovat saatavilla
- **WHEN** Edited-vastauksessa on tulevia sääsymboleita mutta ei yhtään kelvollista tulevaa lämpötila- tai tuuliarvoa
- **THEN** Edited-haku ilmoitetaan epäonnistuneeksi ja viimeinen kelvollinen Edited-ennuste säilyy.

#### Scenario: Säähaun virhe
- **WHEN** uusi Edited-vastaus on rakenteeltaan virheellinen tai sääsymbolin kenttäviite on ristiriitainen
- **THEN** Editedin hakuhäiriö näytetään, viimeinen kelvollinen Edited-ennuste säilyy omalla tuoreustilallaan ja HARMONIEn sekä vedenkorkeuden tarjoaminen jatkuu riippumatta virheestä.

### Requirement: Käyttäjän valitsema tuuliennusteen vertailu
Mökin tuntinäkymän SHALL tarjota tuulelle valinnat Edited, HARMONIE ja Molemmat. Ilman tallennettua kelvollista valintaa oletus SHALL olla Molemmat. Selain SHALL säilyttää käyttäjän valinta seuraavaa avaamista varten. Valinta SHALL vaikuttaa vain tuulitietoihin.

#### Scenario: Kahden lähteen vertailu
- **WHEN** käyttäjä avaa näkymän ensimmäistä kertaa tai valitsee Molemmat
- **THEN** tuulen nopeus, tulosuunta ja puuska näkyvät lähteittäin samalla voimassaolotunnilla, joka kohdistetaan UTC-aikaleiman perusteella ja esitetään Suomen ajassa.

#### Scenario: Valinta säilyy
- **WHEN** käyttäjä valitsee HARMONIEn ja avaa näkymän uudelleen
- **THEN** vain HARMONIEn tuulitiedot näkyvät ja lämpötila sekä sääsymboli pysyvät Editedistä.

#### Scenario: Lähteiden kattavuudet eroavat
- **WHEN** vain toinen lähde palauttaa vertailtavalle tunnille tuulitietoja
- **THEN** tunti säilyy vertailussa, saatavilla oleva tuuli näytetään omalla lähteellään ja toisen lähteen arvot merkitään puuttuviksi.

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

### Requirement: Tulevan kalenterivuorokauden sadekertymä

Järjestelmän SHALL laskea ennustettu sadekertymä millimetreinä saman Edited-ennusteen kelvollisista tuntisateista kahden peräkkäisen `Europe/Helsinki`-keskiyön välille. Mukaan SHALL ottaa vain nykyistä paikallispäivää myöhemmät päivät nykyisen ennusteikkunan sisältä.

#### Scenario: Keskiyöhön päättyvä tunti
- **WHEN** sadejakso ulottuu Suomessa klo 23:sta seuraavan päivän klo 00:aan
- **THEN** sen sadearvo kuuluu alkamisensa päivälle eikä keskiyöstä alkavalle päivälle.

#### Scenario: Kellonsiirto muuttaa jaksojen lukumäärää
- **WHEN** tuleva päivä on tavallinen vuorokausi, kesäajan alkamispäivä tai kesäajan päättymispäivä
- **THEN** kertymään tarvitaan vastaavasti 24, 23 tai 25 eri UTC-tuntijaksoa; syksyn kaksi klo 03 alkavaa jaksoa lasketaan kumpikin kerran.

#### Scenario: Vuorokausi alkaa
- **WHEN** selaimen palvelinaikaan perustuva kello saavuttaa näytetyn päivän alkukeskiyön ilman uutta rajapintavastausta
- **THEN** päivän kertymää ei enää esitetä tulevan vuorokauden ennusteena.

### Requirement: Täyden vuorokausikertymän julkaisu

Rajapinnan SHALL palauttaa version 2 `edited.dailyPrecipitation`-taulukossa vain tulevat päivät, joiden jokaiselle UTC-tuntijaksolle on yksi kelvollinen sadearvo. Päivät SHALL palauttaa aikajärjestyksessä kentillä `date` (`YYYY-MM-DD` Suomen ajassa) ja `amount` (mm). Jos täysiä päiviä ei ole, taulukon SHALL olla tyhjä.

#### Scenario: Puuttuva tai epäkelpo tunti
- **WHEN** päivä sisältää puuttuvan tai epäkelvon tunnin, jää hakuikkunan reunalla vajaaksi tai saman tunnin toisto peittää aukon
- **THEN** päivää ei lisätä `dailyPrecipitation`-taulukkoon eikä aukkoa korvata nollalla.

#### Scenario: Kelvollinen nollakertymä
- **WHEN** päivän kaikki odotetut tuntisateet ovat nollia
- **THEN** rajapinta palauttaa päivän `amount`-kentässä luvun `0` ja näkymä näyttää `0 mm`.

### Requirement: Vuorokausikertymän esitys ja lähdetila

Näkymän SHALL näyttää päivämäärä ja määrä ennustettuna sadekertymänä sekä käyttää Editedin viiteaikaa, tuoreutta ja hakutilaa tuulivalinnasta riippumatta.

#### Scenario: Täysiä tulevia vuorokausia ei ole
- **WHEN** yhdellekään tulevalle päivälle ei ole täyttä kattavuutta tai vanhasta rajapintavastauksesta puuttuvat vuorokausikertymät
- **THEN** näkymä ilmoittaa, ettei täysien tulevien vuorokausien kertymiä ole saatavilla, ja muut ennusteet näkyvät normaalisti.

#### Scenario: Viimeisin Edited-haku epäonnistuu
- **WHEN** viimeinen kelvollinen Edited-ennuste kattaa tulevan vuorokauden edelleen kokonaan, mutta uusi haku epäonnistuu
- **THEN** näkymä näyttää viimeisen kelvollisen summan sen alkuperäisellä Edited-viiteajalla, viiteajasta määräytyvällä tuoreustilalla ja Editedin hakuhäiriömerkinnällä. Vedenkorkeus ja HARMONIE säilyvät riippumattomina.

### Requirement: Kuluvan paikallispäivän jäljellä olevat sadejaksot

Näkymän SHALL rajata kertymä `Europe/Helsinki`-ajassa kuluvan päivän jäljellä oleviin täysiin tunteihin. Mukaan SHALL ottaa jaksot, jotka alkavat aikaisintaan näkymän palvelinaikaan perustuvalla nykyhetkellä ja päättyvät viimeistään seuraavaan paikalliseen keskiyöhön. Jaksot yksilöidään UTC-päättymisajoilla. Näkymän SHALL päivittää rajaus kellon edetessä myös ilman uutta rajapintavastausta.

#### Scenario: Tasatunti ja jo alkanut tunti
- **WHEN** Suomen paikallisaika on tasan 14.00 tai sen jälkeen ennen klo 15.00
- **THEN** tasan klo 14.00 jakso 14.00–15.00 kuuluu kertymään; heti alkamisen jälkeen ensimmäinen mukaan kuuluva jakso on 15.00–16.00. Klo 14.00 päättyvä jakso ei kuulu kumpaankaan kertymään eikä vajaan tunnin määrää arvioida. Tuntitaulukko näyttää kuluvan tunnin edelleen nykyisten sääntöjensä mukaan.

#### Scenario: Palvelinaika juuri tasatunnin jälkeen
- **WHEN** palvelimen aikaleima on tasatunnin jälkeen, vaikka erotus on alle millisekunnin
- **THEN** tasatunnilla alkanut jakso ei kuulu kertymään.

#### Scenario: Päivän viimeinen täysi tunti
- **WHEN** Suomen paikallisaika on tasan klo 23.00 ja Editedillä on sadearvo seuraavan päivän klo 00.00 päättyvälle tunnille
- **THEN** kertymässä on vain klo 23.00–00.00 jakso; kun kello on ohittanut klo 23.00 mutta ei vielä keskiyötä, näkymä kertoo, ettei päivässä ole jäljellä täysiä tunteja, eikä näytä millimetrimäärää.

#### Scenario: Paikallispäivä vaihtuu ilman uutta vastausta
- **WHEN** näkymän kello saavuttaa Suomen keskiyön eikä uutta rajapintavastausta saada
- **THEN** näkymä ei enää näytä edellisen päivän aikaväliä tai kertymää. Yhteenveto käyttää uuden päivän rajoja ja viimeksi saatuja Editedin tuntisateita; uusi päivä poistuu täysien tulevien vuorokausien listalta.

#### Scenario: Kevään ja syksyn kellonsiirto
- **WHEN** jäljellä oleva aikaväli kattaa kellonsiirron
- **THEN** keväällä ohitettua paikallisen kellon tuntia ei käsitellä puutteena ja syksyllä molemmat klo 03.00 alkavat tunnit otetaan mukaan kerran, jos ne eivät ole vielä alkaneet. Kertymä päättyy kummassakin tapauksessa seuraavaan Suomen keskiyöhön.

### Requirement: Kuluvan päivän sade-ennusteen kattavuus

Näkymän SHALL näyttää summa millimetreinä vain, jos saman Edited-vastauksen jokaiselle mukaan kuuluvalle jaksolle on täsmälleen yksi kelvollinen, äärellinen ja ei-negatiivinen sadearvo. Jos kattavuus on vajaa, näkymän SHALL ilmoittaa, ettei ennustettua sadekertymää ole saatavilla kyseiselle aikavälille.

#### Scenario: Puuttuva tai epäkelpo tunti
- **WHEN** yksikin odotettu tuntirivi tai sen sademäärä puuttuu, arvo on epäkelpo, päättymisaika toistuu tai ennuste ei yllä keskiyöhön
- **THEN** näkymä ilmoittaa kertymän puuttuvan ja näyttää tavoitellun aikavälin; osittaista summaa tai nollaa ei näytetä kertymänä. Muut saatavilla olevat ennustetiedot näkyvät normaalisti.

#### Scenario: Kelvollinen nollakertymä
- **WHEN** jäljellä on vähintään yksi täysi tunti ja jokaisen mukaan kuuluvan tunnin kelvollinen arvo on nolla
- **THEN** näkymä näyttää `0 mm` ennusteena kyseiselle aikavälille.

### Requirement: Kuluvan päivän sade-ennusteen esitys ja lähdetila

Näkymän SHALL nimetä yhteenveto Editedin sade-ennusteeksi kuluvan päivän jäljellä oleville täysille tunneille, erillään tulevien vuorokausien kertymistä. Aikavälin kummatkin rajat SHALL näyttää Suomen ajassa päivämäärineen ja UTC-siirtymineen, kun aikaväli on olemassa. Näkymän SHALL käyttää Editedin viiteaikaa, tuoreutta ja häiriömerkintöjä tuulivalinnasta riippumatta.

#### Scenario: Editedin haku epäonnistuu
- **WHEN** käyttäjä valitsee tuulelle HARMONIEn ja viimeisin Edited-haku epäonnistuu, mutta viimeksi saatu Edited-ennuste kattaa vielä koko jäljellä olevan aikavälin
- **THEN** kertymä näkyy Editedin ennusteena alkuperäisine viiteaikoineen, tuoreustiloineen ja hakuhäiriömerkintöineen.

#### Scenario: Yhteys paikalliseen palvelimeen katkeaa
- **WHEN** selain ei saa uutta rajapintavastausta ja sillä on edellinen vastaus
- **THEN** yhteenveto päivittyy edellisen vastauksen tietojen ja palvelinaikaan perustuvan kellon mukaan ja näkymä kertoo, ettei tuoreutta voi varmistaa.

### Requirement: Asetetun mökin nimi näkymässä
Näkymän SHALL näyttää asetettu mökin nimi mökkisään otsikossa. Kun asetettua
nimeä ei ole, otsikon SHALL olla ”Mökkisää”.

#### Scenario: Mökin nimi on asetettu
- **WHEN** paikallinen rajapinta palauttaa asetetun nimen ”Kesämökki”
- **THEN** mökkisään otsikossa näkyy ”Kesämökki”.

#### Scenario: Asetettua nimeä ei ole
- **WHEN** paikallinen rajapinta palauttaa nimettömän sijainnin tai aiemman version vastauksen ilman nimeä
- **THEN** otsikossa lukee ”Mökkisää”.
