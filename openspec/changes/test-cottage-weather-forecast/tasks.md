# Tasks

## 1. Lähde ja tulkinta

- [x] 1.1 Laadi ennen parserin toteutusta `docs/feasibility/weather-wind-xml-schema.md`: vertaa tallennettua mökkivastausta ensisijaisiin skeemoihin ja dokumentoi paikka–aika- ja arvojoukkojen yhdistäminen, kentät ja yksiköt, puuttuvat arvot, koordinaatisto, lähdeajat ja viittaukset. Erota näytteen osoittama, skeeman sallima ja sovelluksen hyväksymä rakenne; varmista, että dokumentti sisältää lähdeviitteet ja hyväksymis- ja hylkäystapausten testimatriisin.
- [ ] 1.2 Lisää rajattu FMI-pistekysely; testaa URL:n koordinaattijärjestys, neljä parametria, 60 min askel ja enintään 48 h ikkuna ilman oikeaa verkkopyyntöä.
- [ ] 1.3 Jäsennä nimettyjen kenttien multipointcoverage; testaa versionhallinnan `cottage.xml`-näytteellä arvot, yksiköt, sijainti, ajat ja kenttäjärjestyksen vaihtuminen.
- [ ] 1.4 Lisää synteettiset testit puuttuville arvoille, yksittäisille aukoille, epäkelvolle XML:lle, WFS-virheelle, aikaviitteille, koordinaattipoikkeamalle, väärälle yksikölle ja tuntemattomalle rakenteelle; varmista ettei aiempi kelvollinen tieto korvaudu virheellä.

## 2. Palvelu ja rajapinta

- [ ] 2.1 Toteuta erillinen ajastus ja säävälimuisti; testaa välitön ensihaku, 60 minuutin rytmi, päällekkäisyyden esto, hakuvirhe, atomisen tallennuksen häiriöt ja uudelleenkäynnistys sekä vedenkorkeuden riippumattomuus.
- [ ] 2.2 Toteuta lähdeaikojen, 12 tunnin tuoreusrajan ja kahden tunnin hakuhäiriörajan laskenta; testaa tarkat rajat, sama uudelleenhaettu ajo, tulevaisuuden malliaika, tyhjä käynnistys ja toipuminen.
- [ ] 2.3 Lisää itsenäinen JSON-rajapinta; testaa null-arvot, kenttäkohtaiset viimeiset ajat, sisäiset aukot, rajat nykyhetki ja +48 h, ajan kuluminen ja kokonaan tyhjä ennuste sekä aiemman Haminan rajapinnan regressio.
- [ ] 2.4 Dokumentoi rajapinnan kentät, yksiköt, lähdeajat, virhetilat ja kattavuus `docs/api.md`:ssä; tarkista esimerkit rajapintatestejä vasten.

## 3. Näkymä ja käyttäjädokumentaatio

- [ ] 3.1 Lisää testipisteen tuntitaulukko, yksiköt, tulosuunta, lähdemerkintä ja kenttäkohtainen kattavuus; varmista selaintesteillä arvot, 180° etelästä ja ettei 0° väitetä tyynikoodiksi.
- [ ] 3.2 Esitä lataus-, puute-, vanhentumis-, hakuhäiriö- ja yhteyskatkotilat; testaa osittaiset arvot, lyhyt kattavuus, kenttäkohtaiset aukot ja esteetön mobiilikokoinen esitys.
- [ ] 3.3 Testaa Europe/Helsinki-aikojen kesäaikasiirtymä ja UTC-siirtymien erottuminen; päivitä `docs/user.md` ja varmista sen kuvaus toteutettua näkymää vasten.

## 4. Kokonaisuuden hyväksyntä

- [ ] 4.1 Aja offline-ketjutesti tallennetusta FMI-näytteestä palvelun ja rajapinnan kautta näkymään; varmista myös lyhennetty ja osittain puuttuva synteettinen vastaus.
- [ ] 4.2 Aja `python3 docs/feasibility/evidence/weather-wind/verify.py`, `go test ./...` sekä projektin web-testit, tyyppitarkistus ja build; kirjaa tulokset ja korjaa regressiot.
- [ ] 4.3 Tarkista hyväksymisehdot spesifikaation kaikkia skenaarioita vasten, dokumentoi tekemättä jääneet aidon laitteen ja käyttöympäristön testit sekä varmista ettei niitä väitetä suoritetuiksi.
