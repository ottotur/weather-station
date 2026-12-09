# Tasks

## 1. Lähteen vahvistus ennen koodimuutoksia

- [ ] 1.1 Pyydä FMI:n avoimen datan tuelta `FeelsLike`-kenttäsopimus kyselyssä `fmi::forecast::edited::weather::scandinavia::point::multipointcoverage`: kyselytuki, määritelmä, yksikkö, menetelmä tai viite, syötteet, ajallinen tulkinta, säteilyn osuus sekä puuttuvien syötteiden ja arvojen käsittely. Kirjaa päivätty vastaus ja viitteet `docs/feasibility/fmi-feels-like.md`:hen.
- [ ] 1.2 Tarkista rajatulla testimökkipisteen Edited-näytteellä `FeelsLike` yhdessä nykyisten Edited-kenttien kanssa. Kirjaa kysely, kentän metatietoviite, aikaleima ja vastaavuus vahvistettuun sopimukseen.
- [ ] 1.3 Pyydä käyttäjän hyväksyntä dokumentoidulle lähdetulkinnalle ennen kohtaa 2. Jos FMI:n vastaus tai näyte ei täytä ehtoja, palauta lähdevalinta käyttäjälle ja jätä toteutustehtävät avoimiksi.

## 2. Haku, välimuisti ja säärajapinta

- [ ] 2.1 Lisää `FeelsLike` vain Edited-hakuun. Todennus: `internal/fmi`-testit tarkistavat molempien lähteiden pyyntöparametrit, kelvollisen negatiivisen arvon ja aidon nollan säilymisen, epäkelvon arvon muuttumisen puuttuvaksi sekä ristiriitaisen viitteen tai yksikön hylkäyksen. Kun sarake puuttuu, testaa että tunnetut Edited-lämpötila- ja tuuliarvot edelleen hyväksytään.
- [ ] 2.2 Välitä valinnainen arvo `internal/weather`-tilannekuvaan ja Edited-välimuistiin. Todennus: `internal/weather`- ja `internal/cache`-testeissä arvo säilyy uudelleenkäynnistyksessä, vanha Edited-välimuisti säilyttää aiemmat arvot ja lähdeajat ilman `FeelsLike`-arvoa, ja HARMONIE-välimuistista julkaistaan vain tuuliarvoja. Testaa, ettei pelkkä `FeelsLike` korvaa viimeistä kelvollista Edited-ennustetta.
- [ ] 2.3 Lisää Edited-osion `points[].feelsLike`, `units.feelsLike` ja `coverage.feelsLike`. Todennus: `internal/httpapi`-testit tarkistavat version 2, luvun ja `null`-arvon, vahvistetun yksikön, nykyhetken ja 48 tunnin rajat, tuulta lyhyemmän kattavuuden sekä `coverage.feelsLike: null`, kun kelvollisia tulevia arvoja ei ole. Tarkista, ettei HARMONIE-osioon ilmesty uusia kenttiä.
- [ ] 2.4 Testaa epäonnistunut Edited-päivitys valmiiksi tallennetulla kelvollisella ennusteella ja ristiriitaisella `FeelsLike`-viitteellä. Tarkista epäonnistunut hakuyritys, normaalin aikarajan mukaan näkyvä hakuhäiriö sekä edellisen ennusteen säilyminen alkuperäisine arvoineen, lähdeaikoineen ja niiden mukaisella tuoreustilalla.

## 3. Tuntinäkymä ja hyväksyntä kehityskoneella

- [ ] 3.1 Lisää Editedin ”Tuntuu kuin” -sarake lämpötilan viereen ja oma kattavuusrivi. Tarkista selaimessa kaikilla tuulivalinnoilla, että molemmat lämpötila-arvot näkyvät erillisinä oikealla UTC-tuntirivillä ja tuulisarakkeet noudattavat valintaa. Tarkista vahvistettu yksikkö, aito nolla sekä ”Puuttuu” tunnilla, jolla on vain HARMONIEn tuulta.
- [ ] 3.2 Käytä Editedin nykyistä lähdetilaa ja näkymän kelloa kattavuuden näyttämiseen. Tarkista selaimessa, että viimeisen voimassaoloajan ohitus paikallisen yhteyskatkon aikana vaihtaa kattavuustekstiksi ”ei tulevia arvoja” muuttamatta edelleen kelvollista tuulikattavuutta. Tarkista vanhalla version 2 vastauksella, että ”Tuntuu kuin” ja sen kattavuus näkyvät puuttuvina ja aiemmat ennustearvot säilyvät näkyvissä.
- [ ] 3.3 Aja kehityskoneella `go test ./...`, `go test -race ./...`, `go vet ./...` sekä hakemistossa `web` komennot `npm run check` ja `npm run build`. Varmista paikallisella testiaineistolla, että ristiriitaisen `FeelsLike`-viitteen aiheuttama Edited-häiriö ei estä HARMONIEn tuulen eikä Haminan vedenkorkeuden näyttöä, ja että edellisen Edited-ennusteen edelleen voimassa olevat kentät näkyvät. Kirjaa tulokset `docs/acceptance.md`:hen.
