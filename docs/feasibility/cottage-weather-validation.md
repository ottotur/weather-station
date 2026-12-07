# Testimökin sääennusteen tarkistukset

Tarkistettu 18.11.2026 muutokselle `test-cottage-weather-forecast`.
Nämä tulokset koskevat kehitysympäristöä ja tallennettuja tai synteettisiä
lähdevastauksia, eivät FMI:n jatkuvaa saatavuutta.

## Suoritetut tarkistukset

| Tarkistus | Tulos |
| --- | --- |
| `python3 docs/feasibility/evidence/weather-wind/verify.py` | Läpi; alkuperäisten näytteiden SHA-256 ja sisältö |
| `go test ./...` | Läpi |
| `go test -race ./internal/weather ./internal/cache ./internal/fmi ./internal/httpapi` | Läpi |
| `npm run check` hakemistossa `web` | Läpi, ei varoituksia |
| `npm run build` hakemistossa `web` | Läpi |
| `npm test` hakemistossa `web` | 22/22 läpi, mukaan lukien offline-ketjutesti |
| `openspec validate test-cottage-weather-forecast --strict` | Läpi |

## Spesifikaation skenaariot

| Skenaario | Näyttö |
| --- | --- |
| Piste ja neljä suuretta | `TestCottageWeatherQuery`: koordinaatit, kentät, tunti ja 48 h ilman verkkopyyntöä |
| Useita selaimia ja hidas lähde | Säähaun `TestNoOverlappingRefresh`, keskitetty ajastus sekä paikallista rajapintaa käyttävä selain; selain ei tee FMI-pyyntöä |
| Virheellinen vastaus, viite ja kattavuussääntö | `TestCottageWeatherInvalidResponses`, `TestCottageWeatherMetadataQueryOrder` sekä `TestCottageWeatherInvalidResponsePreservesPublishedForecast` |
| Palautettu sijainti ja aikaviitteet | Näytetesti, `TestCottageDistanceLimit`, koordinaattipoikkeaman, aikaviitteen ja aikajärjestelmän synteettiset testit |
| Tulosuunta ja epävarma tyynikoodi | `web/tests/cottage-weather.spec.ts`: 180 etelästä, 0 ilman tyynitulkintaa |
| Yksittäinen kenttä ja kokonainen tunti puuttuu | `TestCottageWeatherMissingValues`, `TestCottageWeatherHourGap`, rajapinta- ja selaintestit |
| Osittainen loppu ja ajan kuluminen | `TestCottageWeatherAPI` sekä lyhyen, osittaisen XML:n offline-ketjutesti |
| Vanha ajo haetaan uudelleen | `TestStatusAndFetchErrorBoundaries` |
| Hakuhäiriön raja ja toipuminen | `TestStatusAndFetchErrorBoundaries`, `TestRefreshPreservesForecast` |
| Säilytys ja uudelleenkäynnistys | `TestCottageAtomicWritesAndIsolation` ja `TestCottageWeatherInvalidResponsePreservesPublishedForecast` |
| Tyhjä käynnistys | `TestCottageWeatherAPIEmpty` ja selaintesti `tyhjä ennuste` |
| Kesäaikasiirtymä | Mobiilikokoinen selaintesti erottaa UTC+3- ja UTC+2-ajat |
| Palvelinyhteyden katkos | Sääennusteen selaintesti säilyttää edellisen vastauksen ja varoittaa, ettei tuoreutta voi varmistaa |

## Katselmoinnin jälkeiset tarkennukset

- Yhteyskatkossa selain poistaa menneet rivit ja päivittää kenttäkohtaisen
  kattavuuden viimeisen palvelinaikaleiman ja kuluneen ajan perusteella.
- Lähteen ja välimuistin koordinaatit tarkistetaan samalla EPSG:4326:n
  kelvollisuus- ja alle metrin etäisyystarkistuksella.
- Ajastin ylläpitää kiinteää tunnin rytmiä ja ohittaa keskeneräisen haun
  aikana osuvat vuorot. Vastaus tarkistetaan uudelleen hakuajan kuluttua
  ennen tallennusta: mennyt ennuste ei korvaa aiempaa.
- Testipiste välitetään käynnistyksestä kyselyyn, parseriin, välimuistiin ja
  rajapintaan `weather.Location`-arvona. Nykyinen oletus ei muuttunut.
  Konfiguraatiotiedostoa tai aallonkorkeuden mittauspistettä ei vielä
  toteutettu; myöhempi muutos voi tuoda kohdetiedot samaan liitoskohtaan.
- Näille lisättiin koordinaatti-, hidas haku-, ajastus-, kohteen vaihto- ja
  yhteyskatkotestit. Rajapinnan lisäksi testataan, ettei toisen pisteen
  välimuistia hyväksytä nykyisen pisteen aineistoksi.
- Myöhemmässä katselmoinnissa täsmennettiin XML:n inline-rakenteen
  yksiselitteisyyttä, ajasta riippuvien näyttötilojen rajoja ja tuulitilastojen
  selitystä. Suureiden kelpoisuussäännöt ja yksiköt on keskitetty;
  sää- ja vedenkorkeuden ajastukset pidetään erillisinä.
- Aika- ja sijaintiominaisuuksien ristiriitaiset sisällöt ja viitteet
  hylätään sääparserissa. Testit kattavat myös yksiselitteiset paikalliset
  aikaviitteet ja näytteen sijaintimetatiedon sekä viimeisen kelvollisen
  ennusteen säilymisen. Vedenkorkeuden parseria ei muutettu.
- Koordinaattielementtien erikseen ilmoitetut `srsName`- ja `srsDimension`-
  arvot tarkistetaan ylempää rakennetta vasten. Synteettiset testit kattavat
  ristiriitaiset ja vastaavat arvot sekä aiemman ennusteen säilymisen;
  syntetisoidut attribuutit eivät ole väite FMI:n käyttämästä esityksestä.
- Säävastauksen toistetut XML-attribuutit hylätään. Synteettiset testit
  kattavat koordinaattien ja ylempien piste-elementtien toistot,
  nimiavaruusetuliitteiden vaihtumisen ja aiemman ennusteen säilymisen.
- Säilytystestissä virheellisen vastauksen ennustearvo eroaa kelvollisesta:
  jokaisen vastauksen jälkeen verrataan sekä muistitilaa että välimuistitiedoston
  tavuja ja tarkistetaan uudelleenkäynnistyksen tulos. Erillinen positiivinen
  testi hyväksyy saman nimiavaruuden toisella etuliitteellä.

Kenttäviitteiden ja malliajan rajatut tulkinnat eivät ole yleinen
XSD-validointi tai vahvistus kaikista FMI:n käyttämistä muodoista.
Puuttuvien arvojen synteettiset testit eivät osoita FMI:n todellista
puuttuvan arvon koodausta.

## Tekemättä ja hyväksymättä

- Oikean puhelimen selain-, VM- ja Raspberry Pi -testejä ei tehty.
- Oikean laitteen suorituskykyä, verkon katkoksia käyttöympäristössä,
  pitkittäistä FMI-saatavuutta tai tuotantokäyttöönottoa ei hyväksytty.
- Lopullista mökkisijaintia ja ennusteen edustavuutta ei vahvistettu.
- Yhdistäminen `main`iin edellyttää erillistä PR:ää, vaadittujen
  CI-tarkistusten onnistumista ja käyttäjän nimenomaista hyväksyntää.
