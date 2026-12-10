# offshore-wave-forecast Specification

## Purpose

Tarjota valitulle ulapan ennustepisteelle arvio kuluvan tunnin aallokosta ja näyttää,
miten merkitsevä aallonkorkeus ja aallokon tulosuunta muuttuvat ennustejaksolla.

## Requirements

### Requirement: Mökin ja ulapan sijaintiasetukset
Palvelimen SHALL tukea yhtä asetustiedostoa, jossa mökin sijainti ja ulapan
ennustepiste määritetään erillisinä kohteina. Määritetyllä kohteella SHALL
olla leveysaste ja pituusaste; nimi on ulappapisteelle pakollinen ja mökille
valinnainen. Palvelimen SHALL tarkistaa asetukset käynnistyksessä ja käyttää
kummallekin pisteelle samoja kuuteen desimaaliin pyöristettyjä koordinaatteja
haussa, rajapinnassa ja välimuistin pisteen tunnistamisessa.

#### Scenario: Molemmat sijainnit annetaan samassa tiedostossa
- **WHEN** asetustiedostossa on mökin nimi ja koordinaatit sekä ulapan ennustepisteen nimi ja siitä poikkeavat koordinaatit
- **THEN** mökkisään haku käyttää mökin koordinaatteja ja aallokkoennusteen haku ulappapisteen koordinaatteja. Aallokkonäkymä näyttää ulappapisteelle annetun nimen.

#### Scenario: Annetut koordinaatit ovat virheelliset
- **WHEN** asetustiedostossa määritellyltä kohteelta puuttuu koordinaatti tai koordinaatti on sallitun vaihteluvälin ulkopuolella
- **THEN** palvelin keskeyttää käynnistyksen ja ilmoittaa, minkä kohteen asetus on virheellinen.

#### Scenario: Koordinaattien muutos huomioitua tarkkuutta pienempi
- **WHEN** palvelin käynnistyy uudelleen ja pisteen koordinaatit pyöristyvät samoiksi kuin aiemmin kuuden desimaalin tarkkuudella
- **THEN** FMI-pyynnön ja paikallisen rajapinnan koordinaatit pysyvät samoina sekä aiempi saman pisteen kelvollinen välimuisti on käytettävissä.

#### Scenario: Ulappapistettä ei ole asetettu
- **WHEN** palvelin käynnistyy ilman annettua asetustiedoston polkua tai käytetystä tiedostosta puuttuu ulappapiste
- **THEN** palvelin ei hae WAM-ennustetta, paikallinen rajapinta kertoo, ettei ulappapistettä ole asetettu, ja aallokko-osio näyttää saman tiedon. Mökkisää ja vedenkorkeus toimivat edelleen.

#### Scenario: Annettua asetustiedostoa ei voi lukea
- **WHEN** erikseen määritetty asetustiedosto puuttuu, ei ole luettavissa tai on rakenteeltaan virheellinen
- **THEN** palvelin keskeyttää käynnistyksen ja ilmoittaa asetustiedoston virheen.

### Requirement: Ulappapisteen aallokkoennuste
Järjestelmän SHALL tarjota asetetulle ulapan ennustepisteelle Ilmatieteen
laitoksen WAM-piste-ennusteen merkitsevä aallonkorkeus metreinä ja aallokon
tulosuunta.
Näkymän SHALL nimetä piste ja lähde sekä esittää tiedot ennusteena.

#### Scenario: Testiulappapisteen lähdetiedot
- **WHEN** asetettu ulapan ennustepiste on Lilla Krokö (60.414616, 26.697395) ja WAM palauttaa sille `SigWaveHeight`-arvon 1.53 ja `WaveDirection`-arvon 159 samalle ennusteajalle
- **THEN** paikallinen rajapinta tarjoaa arvot metreinä ja asteina samalle ajalle, ja näkymä nimeää tiedot Lilla Krokön WAM-ennusteeksi.

#### Scenario: Ulappapiste vaihtuu
- **WHEN** palvelin käynnistyy uudelleen ja ulappapisteen koordinaatit ovat kuuden desimaalin tarkkuudella muuttuneet mutta mökin koordinaatit ovat ennallaan
- **THEN** aallokkoennuste haetaan uusille koordinaateille eikä vanhan ulappapisteen välimuistia julkaista uudelle pisteelle. Mökin ennustepiste ja sen kelvollinen välimuisti säilyvät käytössä.

#### Scenario: Lähde palauttaa väärän pisteen
- **WHEN** WAM-vastauksen palautetun pisteen tai aikasarjan sijainnin etäisyys pyydetystä pisteestä on tasan yksi metri tai enemmän tai sijaintia ei voida vahvistaa
- **THEN** järjestelmä hylkää vastauksen eikä korvaa sillä viimeistä kelvollista ennustetta.

#### Scenario: Koordinaatit pyöristyvät
- **WHEN** vastauksen sijainti poikkeaa pyydetystä alle metrin ja aineisto on muuten kelvollinen
- **THEN** pyöristysero hyväksytään ja näkymä nimeää asetetun pisteen.

#### Scenario: Merkitsevän aallonkorkeuden selite
- **WHEN** käyttäjä lukee aallokkoyhteenvedon
- **THEN** selite kertoo, että merkitsevä aallonkorkeus kuvaa aallokkoa kokonaisuutena eikä tarkoita korkeinta yksittäistä aaltoa.

### Requirement: Kuluvan tunnin yhteenveto ja tuntitaulukko
Näkymän SHALL näyttää yhteenvedossa kuluvan tunnin ennuste voimassaoloaikoineen
sekä tarjota avattava tuntitaulukko kuluvasta tunnista enintään 48 tuntia
nykyhetkestä eteenpäin. Näkymän SHALL näyttää todellinen kattavuus ja säilyttää
aineiston aukot. Näytettävien aikojen SHALL olla Suomen paikallisaikaa.

#### Scenario: Kuluva tunti
- **WHEN** Suomen paikallisaika on 21.05 ja ennusteessa on arvot klo 21.00 ja 22.00
- **THEN** yhteenvedossa käytetään klo 21.00:n arvoja ja näytetään niiden ennusteaika.

#### Scenario: Kuluva tunti puuttuu
- **WHEN** kuluvan tunnin ennuste puuttuu mutta seuraavan tunnin ennuste on saatavilla
- **THEN** yhteenveto ilmoittaa kuluvan tunnin ennusteen puuttuvan ja seuraava tunti näkyy taulukossa omalla ajallaan.

#### Scenario: Ennusteessa on aukko tai lyhyempi kattavuus
- **WHEN** ennuste kattaa vain 28 tuntia ja yksi tunti puuttuu välistä
- **THEN** taulukko näyttää todellisen kattavuuden ja merkitsee puuttuvan tunnin; aukkoa tai loppujaksoa ei täytetä arvioilla.

#### Scenario: Kesäaika päättyy
- **WHEN** kaksi eri ennusteaikaa osuu samaan suomalaiseen kellonaikaan kesäajan päättyessä
- **THEN** näkymä erottaa ne UTC-siirtymällä.

#### Scenario: Kello etenee ilman uutta vastausta
- **WHEN** näkymän palvelinaikaan perustuva kello siirtyy seuraavaan tuntiin mutta uusi vastaus viivästyy
- **THEN** aiempaa tuntia ei enää esitetä kuluvana tuntina eikä tulevana ennusteena.

### Requirement: Avoimen näkymän päivitys
Näkymän SHALL tarkistaa paikallinen aallokkorajapinta avattaessa, noin
minuutin välein ja sivulle palattaessa. Selain ei SHALL hakea WAM-ennustetta
suoraan FMI:ltä.

#### Scenario: Uusi malliajo avoimella sivulla
- **WHEN** palvelin julkaisee uuden malliajon sivun ollessa avoinna
- **THEN** sen uusi viiteaika ja ennustearvot näkyvät seuraavan määräaikaisen rajapintahaun jälkeen ilman sivun uudelleenlatausta.

#### Scenario: Selaimen välilehdelle palataan
- **WHEN** käyttäjä palaa aallokkonäkymän välilehdelle ennen seuraavaa määräaikaista rajapintahakua
- **THEN** näkymä tarkistaa uuden aallokkoennusteen paikalliselta palvelimelta heti.

### Requirement: Tulosuunnan esitys ja valmius suuntanuoleen
Paikallisen rajapinnan SHALL välittää kelvollinen aallokon tulosuunta lukuna
asteina pohjoisesta myötäpäivään. Arvo ilmaisee suunnan, josta aallokko tulee.
Näkymän SHALL esittää tulosuunta ymmärrettävänä tekstinä.

#### Scenario: Aallokko tulee etelästä
- **WHEN** lähteen kelvollinen tulosuunta on 180°
- **THEN** rajapinta välittää luvun 180 ja näkymä kertoo aallokon tulevan etelästä. Myöhemmin etenemissuuntaa osoittava nuoli voidaan johtaa tästä arvosta osoittamaan pohjoiseen.

#### Scenario: Suunta puuttuu
- **WHEN** ennustetunnilla on kelvollinen aallonkorkeus mutta tulosuunta puuttuu tai on epäkelpo
- **THEN** rajapinta välittää korkeuden ja suunnaksi `null`; näkymä näyttää korkeuden ja merkitsee suunnan puuttuvaksi.

#### Scenario: Suunta on nolla astetta
- **WHEN** ennustetunnilla on kelvollinen tulosuunta 0°
- **THEN** rajapinta säilyttää arvon 0 ja näkymä kertoo aallokon tulevan pohjoisesta.

### Requirement: Puuttuva tai vanhentunut ennuste
Näkymän SHALL erottaa saatavilla oleva tuore ennuste, vanhentunut ennuste ja
puuttuva ennuste toisistaan. Puuttuvaa aallonkorkeutta ei SHALL näyttää
nollana.

#### Scenario: Korkeus puuttuu
- **WHEN** ennustetunnilla on kelvollinen tulosuunta mutta aallonkorkeus puuttuu
- **THEN** rajapinta välittää korkeudeksi `null` ja näkymä merkitsee korkeuden puuttuvaksi.

#### Scenario: Vanhentunut aineisto
- **WHEN** WAM-malliajon viiteajasta on kulunut yli 12 tuntia
- **THEN** näkymä merkitsee jäljellä olevat arvot vanhentuneiksi ja näyttää malliajon viiteajan. Täsmälleen 12 tunnin kohdalla ennuste on vielä tuore, eikä saman ajon uudelleen hakeminen muuta sen ikää.

#### Scenario: Ennustetta ei ole saatavilla
- **WHEN** aallokkoennustetta ei ole saatavilla yhdellekään näytettävälle tunnille
- **THEN** aallokko-osio kertoo ennusteen puuttuvan ja muut sää- ja vedenkorkeustiedot näkyvät edelleen saatavuutensa mukaisesti.

#### Scenario: Paikallinen yhteys katkeaa
- **WHEN** selain ei saa yhteyttä paikalliseen rajapintaan mutta edellinen ennuste on yhä näkyvissä
- **THEN** näkymä näyttää paikallisen yhteyshäiriön eikä esitä sitä WAM-hakuhäiriönä.

### Requirement: Paikallinen aallokkorajapinta
`GET /api/weather/offshore` SHALL palauttaa palvelinaika, asetetun pisteen
tiedot tai tieto sen puuttumisesta, lähde, lähdeajat, tuoreus, hakutila ja
voimassa olevat tuntirivit UTC-aikoina. Kattavuuden SHALL ilmoittaa kummankin
suureen viimeinen kelvollinen aika tai `null`.

#### Scenario: Suureiden kattavuudet eroavat
- **WHEN** viimeinen kelvollinen tulosuunta on klo 22.00 UTC ja viimeinen kelvollinen korkeus klo 23.00 UTC
- **THEN** rajapinta ilmoittaa loppuajat erikseen ja palauttaa klo 23.00:n korkeusarvon ilman keksittyä suuntaa.

### Requirement: Aallokkoennusteen päivitys ja säilytys
Palvelimen SHALL hakea WAM-ennuste asetetulle pisteelle käynnistyksessä ja sen jälkeen 60 minuutin välein. Hakujen SHALL olla riippumattomia selaimista ja muista ennusteista. Palvelimen SHALL säilyttää viimeinen tarkistettu ennuste samalle pisteelle myös uudelleenkäynnistyksen yli. Uusi aineisto SHALL julkaista vain, jos näytettävällä aikavälillä on ainakin yksi kelvollinen aallonkorkeus. Näkymän SHALL näyttää viimeisimmän valmistuneen hakuyrityksen häiriö erikseen ennusteen tuoreudesta.

#### Scenario: Selaimet avaavat näkymän hakujen välissä
- **WHEN** useita selaimia avaa näkymän käynnistyshaun päätyttyä ennen seuraavaa ajastusvuoroa
- **THEN** selainpyynnöt eivät käynnistä WAM-hakuja ja seuraavalla vapaalla ajastusvuorolla käynnistyy yksi WAM-haku.

#### Scenario: Useita selaimia ja hidas haku
- **WHEN** useita selaimia avaa näkymän tai uusi ajastusvuoro alkaa edellisen WAM-haun ollessa kesken
- **THEN** uusia päällekkäisiä WAM-hakuja ei synny eivätkä mökin ja vedenkorkeuden haut odota WAM-hakua.

#### Scenario: Haku epäonnistuu ja palautuu
- **WHEN** viimeisin WAM-hakuyritys epäonnistuu ja aiemmassa saman pisteen ennusteessa on edelleen näytettäviä arvoja
- **THEN** näkymä näyttää arvot alkuperäisine aikoineen ja hakuhäiriön. Seuraava onnistunut päivitys poistaa häiriön.

#### Scenario: Uudessa aineistossa on vain tulosuuntia
- **WHEN** uusi WAM-vastaus sisältää näytettävälle aikavälille kelvollisia tulosuuntia mutta ei yhtään kelvollista aallonkorkeutta
- **THEN** päivitys ilmoitetaan epäonnistuneeksi. Viimeisen kelvollisen ennusteen korkeudet ja suunnat säilyvät alkuperäisine aikoineen tai ennuste ilmoitetaan puuttuvaksi, jos käyttökelpoista aiempaa ennustetta ei ole.

#### Scenario: Tallennusvirhe ja uudelleenkäynnistys
- **WHEN** uuden kelvollisen WAM-vastauksen tallennus epäonnistuu ennen välimuistin korvausta ja palvelin käynnistyy uudelleen samalle pisteelle
- **THEN** palvelin palauttaa aiemman kelvollisen ennusteen eikä näytä päättyneitä tunteja.
