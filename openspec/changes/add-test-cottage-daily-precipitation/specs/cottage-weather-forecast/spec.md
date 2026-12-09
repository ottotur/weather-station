## ADDED Requirements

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

### Requirement: Vuorokausikertymän kattavuus ja esitys

Rajapinnan ja näkymän SHALL julkaista vuorokausisumma vain, kun jokaiselle päivän UTC-tuntijaksolle on yksi kelvollinen sadearvo. Näkymän SHALL nimetä päivämäärä ja määrä ennustetuksi sadekertymäksi sekä käyttää Editedin viiteaikaa, tuoreutta ja hakutilaa tuulivalinnasta riippumatta.

#### Scenario: Puuttuva tai epäkelpo tunti
- **WHEN** päivä sisältää puuttuvan tai epäkelvon tunnin, jää hakuikkunan reunalla vajaaksi tai saman tunnin toisto peittää aukon
- **THEN** päivältä ei julkaista numeerista summaa, eikä aukkoa korvata nollalla.

#### Scenario: Kelvollinen nollakertymä
- **WHEN** päivän kaikki odotetut tuntisateet ovat nollia
- **THEN** päivän ennustetuksi sadekertymäksi näytetään `0 mm`.

#### Scenario: Täysiä tulevia vuorokausia ei ole
- **WHEN** yhdellekään tulevalle päivälle ei ole täyttä kattavuutta tai vanhasta rajapintavastauksesta puuttuvat vuorokausikertymät
- **THEN** näkymä ilmoittaa, ettei täysien tulevien vuorokausien kertymiä ole saatavilla, ja muut ennusteet näkyvät normaalisti.

#### Scenario: Viimeisin Edited-haku epäonnistuu
- **WHEN** viimeinen kelvollinen Edited-ennuste kattaa tulevan vuorokauden edelleen kokonaan, mutta uusi haku epäonnistuu
- **THEN** summa voidaan näyttää viimeisen kelvollisen ennusteen viiteajalla ja tuoreustilalla sekä hakuhäiriömerkinnällä. Vedenkorkeus ja HARMONIE säilyvät riippumattomina.
