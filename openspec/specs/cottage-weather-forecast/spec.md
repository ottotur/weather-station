# cottage-weather-forecast Specification

## Purpose

Tarjota testimökkipisteelle jäljitettävä lämpötila- ja tuuliennuste niin, että käyttäjä näkee todellisen kattavuuden ja epävarmuudet.

## Requirements

### Requirement: Rajattu pisteennusteen haku
Palvelimen SHALL hakea FMI:n HARMONIE-piste-ennuste koordinaateille 60.434318, 26.687825, tuntiaskeleella ja enintään 48 tunnin hakuikkunalla. Pyynnön suureet SHALL rajoittaa kenttiin `Temperature`, `WindSpeedMS`, `WindGust`, `WindDirection` ja `WeatherSymbol3`.

#### Scenario: Piste ja suureet
- **WHEN** palvelin hakee ennusteen
- **THEN** pyyntö kohdistuu testimökkipisteeseen leveysaste,pituusaste-järjestyksessä ja sisältää vain viisi nimettyä kenttää samassa pyynnössä.

### Requirement: Keskitetty päivitys
Palvelimen SHALL aloittaa haku käynnistyessä ja sen jälkeen 60 minuutin välein riippumatta selainten määrästä. Saman aineiston päällekkäiset haut SHALL estää; epäonnistuminen ei SHALL käynnistää tiheää uusintasilmukkaa.

#### Scenario: Useita selaimia ja hidas lähde
- **WHEN** useita selaimia avaa näkymän aiemman FMI-haun ollessa kesken
- **THEN** selainpyynnöt eivät aloita FMI-hakuja eikä päällekkäistä hakua synny.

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
Ennusteen SHALL esittää lämpötila °C, keskituuli ja puuska m/s sekä tuulen tulosuunta asteina. Keskituuli ja suunta ovat tunnin keskiarvoja, puuska tunnin suurin kolmen sekunnin keskituuli; niitä ei SHALL esittää havaintoina.

#### Scenario: Tulosuunta
- **WHEN** lähteen kelvollinen tuulensuunta on 180 astetta
- **THEN** näkymä kertoo tuulen tulevan etelästä, ei puhaltavan etelään.

#### Scenario: Tyynen tulkinta epävarma
- **WHEN** suunta on nolla astetta tai tuuli on nolla
- **THEN** nollaa ei tulkita automaattisesti tyynen erikoiskoodiksi eikä puuttuvaa suuntaa pohjoiseksi.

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
Rajapinnan SHALL palauttaa vain voimassaoloajat välillä nykyhetki ≤ aika ≤ nykyhetki + 48 h ja ilmoittaa kullekin suureelle viimeinen näytettävä äärellinen aika tai sen puuttuminen. Näkymän SHALL esittää kattavuus suureittain ja ilmaista lyhyempi ennuste sekä sisäiset aukot.

#### Scenario: Osittainen loppu
- **WHEN** lämpötila ulottuu 40 tunnin päähän mutta puuska vain 20 tunnin päähän
- **THEN** molempien todelliset viimeiset ajat näytetään eikä kummallekaan luvata täyttä 48 tuntia.

#### Scenario: Aika kuluu ilman uutta hakua
- **WHEN** ennusteen aikaleima on mennyt nykyhetken ohi
- **THEN** sitä ei enää esitetä tulevana ennusteena riippumatta ennusteen tuoreustilasta.

### Requirement: Erilliset lähdeajat ja vanhentuminen
Järjestelmän SHALL säilyttää `analysisTime`, `resultTime`, hakuaika ja ennusteen voimassaoloajat erillisinä. Ennuste SHALL merkitä vanhentuneeksi, kun malliviiteajan ikä ylittää 12 tuntia; täsmälleen 12 tunnin ikäinen ennuste on vielä tuore.

#### Scenario: Vanha ajo haetaan uudelleen
- **WHEN** yli 12 tuntia vanha malliajo haetaan uudelleen onnistuneesti
- **THEN** ennuste pysyy vanhentuneena eikä uutta hakua tai tulosaikaa esitetä malliajon julkaisuaikana.

### Requirement: Hakuhäiriön riippumaton esitys
Järjestelmän SHALL ilmoittaa viimeisimmän hakuyrityksen tulos erillään ennusteen tuoreudesta. Hakuhäiriö SHALL näyttää viimeistään, kun viimeisestä onnistuneesta hausta on kulunut vähintään kaksi tuntia; ilman onnistunutta hakua aikaraja lasketaan käynnistyksestä.

#### Scenario: Raja ja toipuminen
- **WHEN** onnistuneesta hausta on tasan kaksi tuntia eikä uudempaa onnistumista ole
- **THEN** hakuhäiriö näkyy, vaikka malliajo olisi vielä tuore; seuraava onnistunut haku poistaa häiriön.

### Requirement: Viimeisen kelvollisen ennusteen säilytys
Järjestelmän SHALL säilyttää viimeinen tarkistettu ennuste erillisessä pysyvässä välimuistissa ja palauttaa se uudelleenkäynnistyksessä. Haku- tai tallennusvirhe ei SHALL hävittää aiemmin julkaistua ennustetta eikä estää vedenkorkeustiedon tarjoamista.

#### Scenario: Katko ja uudelleenkäynnistys
- **WHEN** uusi haku epäonnistuu tai tallennus keskeytyy ennen korvausta ja palvelin käynnistyy uudelleen
- **THEN** viimeinen ehjä ennuste näytetään omalla tuoreustilallaan tai sen puuttuessa tieto ilmoitetaan puuttuvaksi.

### Requirement: Paikallinen tilarajapinta
Palvelimen SHALL tarjota sääennuste paikallisena JSON-rajapintana myös puuttuvassa ja osittaisessa tilassa; vastaus SHALL sisältää palvelinajan, testipisteen, kentät, yksiköt, lähdeajat, tuoreuden, kenttäkohtaisen kattavuuden ja hakutilan. Puuttuvat arvot SHALL esittää null-arvoina.

#### Scenario: Tyhjä käynnistys
- **WHEN** ennustetta ei ole tallessa eikä lähde vastaa
- **THEN** rajapinta palauttaa puuttuvan ennusteen ja hakutilan ilman tekaistuja arvoja.

### Requirement: Ymmärrettävä näkymä ja lähdemerkintä
Näkymän SHALL esittää tuntikohtaiset arvot, puutteet, tuoreus ja hakuhäiriö luettavasti myös mobiilikoossa. Aikojen SHALL käyttää Europe/Helsinki-aikavyöhykettä ja erottaa tarvittaessa UTC-siirtymä. Näkymän SHALL mainita Ilmatieteen laitoksen avoin data, HARMONIE (MEPS) -pistesääennuste ja CC BY 4.0.

#### Scenario: Kesäaikasiirtymä
- **WHEN** kaksi eri ennusteaikaa esitetään samalla paikallisella kellonajalla kesäajan päättyessä
- **THEN** aikavyöhykkeen UTC-siirtymä erottaa ajat toisistaan.

#### Scenario: Palvelinyhteys katkeaa
- **WHEN** selain ei saa paikallista rajapintaa mutta vanha vastaus on näkyvissä
- **THEN** näkymä ilmoittaa yhteyden katkeamisesta ja siitä ettei tietojen tuoreutta voi varmistaa.

### Requirement: Tuntikohtainen säätila
Näkymän SHALL näyttää nykyisessä tuntitaulukossa FMI:n dokumentoitua `WeatherSymbol3`-koodia vastaava suomenkielinen säätilateksti ja paikallinen kuvake. Säätilan SHALL olla ymmärrettävä pelkän tekstin perusteella.

#### Scenario: Tunnettu koodi
- **WHEN** näytettävän tunnin koodi on `3`
- **THEN** rivillä näkyy ”Pilvistä” ja sitä vastaava kuvake ilman ulkoista selainhakua.

#### Scenario: Tuntematon tai puuttuva arvo
- **WHEN** tuntirivin koodi on tuntematon, ei-kokonaisluku tai puuttuu
- **THEN** säätila merkitään puuttuvaksi ilman korvaavaa säätilaa tai kuvaketta, ja saatavilla olevat lämpötila- ja tuuliarvot näytetään.

### Requirement: Säätilan kattavuus ja yhteensopivuus
Nykyisen säärajapinnan SHALL palauttaa säätilan tunnettu koodi tai `null` ja sen oma viimeinen näytettävä voimassaoloaika tai `null`. Näkymän SHALL näyttää kattavuus erikseen. Sääsymbolin saatavuus ei SHALL muuttaa nykyisten kenttien julkaisu- tai tuoreusehtoja eikä vedenkorkeuden tilaa.

#### Scenario: Säätila kattaa lyhyemmän jakson
- **WHEN** viimeinen tunnettu säätilakoodi on aikaisempi kuin viimeinen kelvollinen lämpötila
- **THEN** säätilalle näytetään oma viimeinen aika, ja myös myöhemmät lämpötila-arvot näkyvät.

#### Scenario: Lisäkenttä puuttuu
- **WHEN** muuten kelvollisessa lähdevastauksessa ei ole `WeatherSymbol3`-kenttää tai palvelin lukee ennen muutosta tallennetun kelvollisen säävälimuistin
- **THEN** lämpötila ja tuuli ovat käytettävissä alkuperäisine aikoineen ja säätila näkyy puuttuvana.

#### Scenario: Ainoastaan sääsymbolit ovat saatavilla
- **WHEN** lähdevastauksessa on tulevia sääsymboleita mutta ei yhtään kelvollista tulevaa lämpötila- tai tuuliarvoa
- **THEN** haku ilmoitetaan epäonnistuneeksi ja viimeinen kelvollinen sääennuste säilyy.

#### Scenario: Säähaun virhe
- **WHEN** uusi säävastaus on rakenteeltaan virheellinen tai sääsymbolin kenttäviite on ristiriitainen
- **THEN** nykyinen säätietojen hakuhäiriö näytetään, viimeinen kelvollinen ennuste säilyy omalla tuoreustilallaan ja vedenkorkeuden tarjoaminen jatkuu riippumatta virheestä.
