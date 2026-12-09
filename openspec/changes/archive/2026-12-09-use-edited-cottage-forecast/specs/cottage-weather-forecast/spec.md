# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: Rajattu pisteennusteen haku
Palvelimen SHALL hakea Edited- ja HARMONIE-piste-ennusteet samalle testimökkipisteelle (oletus 60.434318, 26.687825) tuntiaskeleella ja enintään 48 tunnin hakuikkunalla. Lämpötila ja sääsymboli SHALL hakea Editedistä, tuuli molemmista.

#### Scenario: Piste ja suureet
- **WHEN** palvelin hakee ennusteet
- **THEN** molemmat `multipointcoverage`-pyynnöt käyttävät samaa pistettä leveysaste,pituusaste-järjestyksessä ja samaa UTC-hakuikkunaa. `fmi::forecast::edited::weather::scandinavia::point::multipointcoverage` pyytää vain `Temperature`, `WeatherSymbol3`, `WindSpeedMS`, `WindDirection` ja `HourlyMaximumGust`. `fmi::forecast::harmonie::surface::point::multipointcoverage` pyytää vain `WindSpeedMS`, `WindDirection` ja `WindGust`.

### Requirement: Keskitetty päivitys
Palvelimen SHALL aloittaa kummankin lähteen haku käynnistyessä ja sen jälkeen 60 minuutin välein riippumatta selainten määrästä tai näyttövalinnoista. Saman lähteen päällekkäiset haut SHALL estää; hakuvirhe ei SHALL käynnistää tiheää uusintasilmukkaa.

#### Scenario: Useita selaimia ja hidas lähde
- **WHEN** useita selaimia avaa näkymän tai vaihtaa näyttövalintaa aiemman FMI-haun ollessa kesken
- **THEN** selainpyynnöt eivät aloita FMI-hakuja eikä samalle lähteelle synny päällekkäistä hakua. Toisen lähteen päivitys ei odota hidasta hakua.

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
Järjestelmän SHALL säilyttää kummankin lähteen viimeinen tarkistettu ennuste omassa pysyvässä välimuistissaan ja palauttaa se uudelleenkäynnistyksessä. Haku- tai tallennusvirhe ei SHALL hävittää aiempaa ennustetta eikä estää toisen lähteen tai vedenkorkeuden julkaisua.

#### Scenario: Katko ja uudelleenkäynnistys
- **WHEN** uusi haku epäonnistuu tai tallennus keskeytyy ennen korvausta ja palvelin käynnistyy uudelleen
- **THEN** kummankin lähteen viimeinen ehjä ennuste näytetään omalla tuoreustilallaan tai sen puuttuessa tieto ilmoitetaan puuttuvaksi.

#### Scenario: Vanha säävälimuisti
- **WHEN** palvelin käynnistyy päivityksen jälkeen ja käytössä on aiemman version kelvollinen HARMONIE-välimuisti samalle pisteelle
- **THEN** sen tuulitiedot ovat heti käytettävissä HARMONIEn tietoina alkuperäisine lähdeaikoineen. Lämpötila ja sääsymboli ovat puuttuvia, kunnes Editedistä saadaan vastaavat arvot.

### Requirement: Paikallinen tilarajapinta
`GET /api/weather/cottage` SHALL tarjota versioidun JSON-vastauksen myös puuttuvassa ja osittaisessa tilassa. Vastaus SHALL sisältää palvelinajan ja testipisteen sekä kummallekin lähteelle kentät, yksiköt, lähdeajat, tuoreuden, kenttäkohtaisen kattavuuden ja hakutilan. Puuttuvat arvot SHALL esittää null-arvoina.

#### Scenario: Tyhjä käynnistys
- **WHEN** ennustetta ei ole tallessa eikä kumpikaan lähde vastaa
- **THEN** rajapinta palauttaa molempien lähteiden puuttuvat ennusteet ja hakutilat ilman tekaistuja arvoja.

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
