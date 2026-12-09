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
