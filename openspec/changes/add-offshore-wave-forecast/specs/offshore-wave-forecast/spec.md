# Ulapan aallokkoennuste

## Purpose

Tarjota valitulle ulapan ennustepisteelle arvio kuluvan tunnin aallokosta ja näyttää,
miten merkitsevä aallonkorkeus ja aallokon tulosuunta muuttuvat ennustejaksolla.

## ADDED Requirements

### Requirement: Mökin ja ulapan sijaintiasetukset
Palvelimen SHALL tukea yhtä asetustiedostoa, jossa mökin sijainti ja ulapan
ennustepiste määritetään erillisinä kohteina. Kummallekin SHALL voida antaa
nimi, leveysaste ja pituusaste. Palvelimen SHALL lukea ja tarkistaa annetut
asetukset käynnistyksessä.

#### Scenario: Molemmat sijainnit annetaan samassa tiedostossa
- **WHEN** asetustiedostossa on mökin nimi ja koordinaatit sekä ulapan ennustepisteen nimi ja siitä poikkeavat koordinaatit
- **THEN** mökkisään haku käyttää mökin koordinaatteja ja aallokkoennusteen haku ulappapisteen koordinaatteja. Aallokkonäkymä näyttää ulappapisteelle annetun nimen.

#### Scenario: Annetut koordinaatit ovat virheelliset
- **WHEN** asetustiedostossa määritellyltä kohteelta puuttuu koordinaatti tai koordinaatti on sallitun vaihteluvälin ulkopuolella
- **THEN** palvelin ilmoittaa käynnistyksessä, minkä kohteen asetus on virheellinen, eikä hae ennustetta sille oletuskoordinaateilla.

### Requirement: Ulappapisteen aallokkoennuste
Järjestelmän SHALL tarjota asetetulle ulapan ennustepisteelle Ilmatieteen
laitoksen WAM-piste-ennusteen merkitsevä aallonkorkeus metreinä ja aallokon
tulosuunta.
Näkymän SHALL nimetä piste ja lähde sekä esittää tiedot ennusteena.

#### Scenario: Testiulappapisteen lähdetiedot
- **WHEN** asetettu ulapan ennustepiste on Lilla Krokö (60.414616, 26.697395) ja WAM palauttaa sille `SigWaveHeight`-arvon 1.53 ja `WaveDirection`-arvon 159 samalle ennusteajalle
- **THEN** paikallinen rajapinta tarjoaa arvot metreinä ja asteina samalle ajalle, ja näkymä nimeää tiedot Lilla Krokön WAM-ennusteeksi.

#### Scenario: Ulappapiste vaihtuu
- **WHEN** palvelin käynnistyy uudelleen asetustiedostolla, jossa ulappapisteen koordinaatit ovat muuttuneet mutta mökin koordinaatit ovat ennallaan
- **THEN** aallokkoennuste haetaan uusille koordinaateille eikä vanhan ulappapisteen välimuistia julkaista uudelle pisteelle. Mökin ennustepiste säilyy ennallaan.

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
- **WHEN** näkymässä on vanhentuneen malliajon arvoja
- **THEN** näkymä merkitsee ne vanhentuneiksi ja näyttää niiden alkuperäisen ennusteajan.

#### Scenario: Ennustetta ei ole saatavilla
- **WHEN** aallokkoennustetta ei ole saatavilla yhdellekään näytettävälle tunnille
- **THEN** aallokko-osio kertoo ennusteen puuttuvan ja muut sää- ja vedenkorkeustiedot näkyvät edelleen saatavuutensa mukaisesti.
