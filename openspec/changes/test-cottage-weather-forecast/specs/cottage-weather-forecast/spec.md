# Spec Delta

## Purpose

Tarjota testimökkipisteelle jäljitettävä lämpötila- ja tuuliennuste niin, että käyttäjä näkee todellisen kattavuuden ja epävarmuudet.

## ADDED Requirements

### Requirement: Rajattu pisteennusteen haku
Palvelimen SHALL hakea FMI:n HARMONIE-piste-ennuste koordinaateille 60.434318, 26.687825, tuntiaskeleella ja enintään 48 tunnin hakuikkunalla. Pyynnön suureet SHALL rajoittaa kenttiin `Temperature`, `WindSpeedMS`, `WindGust` ja `WindDirection`.

#### Scenario: Piste ja suureet
- **WHEN** palvelin hakee ennusteen
- **THEN** pyyntö kohdistuu testimökkipisteeseen leveysaste,pituusaste-järjestyksessä ja sisältää vain neljä nimettyä kenttää.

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
