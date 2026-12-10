# Spec Delta

## ADDED Requirements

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
