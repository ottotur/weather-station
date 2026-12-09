# Tasks

## 1. Lähteen vahvistus ennen koodimuutoksia

- [ ] 1.1 Pyydä FMI:n avoimen datan tuelta HARMONIE-ennusteen `FeelsLike`-kenttäsopimus: kyselytuki, määritelmä, yksikkö, menetelmä tai viite, syötteet, ajallinen tulkinta, säteilyn osuus sekä puuttuvien syötteiden ja arvojen käsittely. Kirjaa päivätty vastaus ja viitteet `docs/feasibility/fmi-feels-like.md`:hen.
- [ ] 1.2 Tarkista rajatulla testimökkipisteen HARMONIE-näytteellä `FeelsLike` samoilla tuulikentillä kuin nykyisessä haussa. Kirjaa kysely, kentän metatietoviite, aikaleima ja vastaavuus vahvistettuun sopimukseen.
- [ ] 1.3 Pyydä käyttäjän hyväksyntä dokumentoidulle lähdetulkinnalle ennen kohtaa 2. Jos FMI:n vastaus tai näyte ei täytä ehtoja, palauta lähdevalinta käyttäjälle ja jätä toteutustehtävät avoimiksi.

## 2. Haku, välimuisti ja säärajapinta

- [ ] 2.1 Lisää `FeelsLike` nykyiseen HARMONIE-hakuun ja hyväksy vain vahvistetun kenttäsopimuksen mukainen viite. Todennus: `internal/fmi`-testit tarkistavat molempien lähteiden pyyntöparametrit, kelvollisen arvon ja aidon nollan, puuttuvan sarakkeen ja epäkelvon arvon sekä ristiriitaisen viitteen hylkäyksen.
- [ ] 2.2 Välitä valinnainen arvo `internal/weather`-tilannekuvaan ja HARMONIE-välimuistiin. Todennus: `internal/weather`- ja `internal/cache`-testeissä arvo säilyy uudelleenkäynnistyksessä, vanha välimuisti säilyttää tuulen ja pelkkä `FeelsLike` ei korvaa viimeistä kelvollista ennustetta.
- [ ] 2.3 Lisää HARMONIE-osion `points[].feelsLike`, `units.feelsLike` ja `coverage.feelsLike`. Todennus: `internal/httpapi`-testit tarkistavat version 2, luvun ja `null`-arvon, vahvistetun yksikön, nykyhetken ja 48 tunnin rajat, tuulta lyhyemmän kattavuuden ja sen, ettei Edited-osioon ilmesty uusia kenttiä.

## 3. Tuntinäkymä ja hyväksyntä kehityskoneella

- [ ] 3.1 Lisää HARMONIEn ”Tuntuu kuin” -sarake lämpötilan viereen ja oma kattavuusrivi. Todennus: selaimessa samalla UTC-ajalla näkyvät eri lähteiden arvot; myös HARMONIE-arvon sisältävä tunti ilman Edited-pistettä näkyy Edited-tuulivalinnalla. Tarkista jokainen tuulivalinta, yksikkö, nolla ja ”Puuttuu”.
- [ ] 3.2 Käytä HARMONIEn nykyistä lähdetilaa ja näkymän kelloa kattavuuden näyttämiseen. Todennus: selaimessa viimeinen ”Tuntuu kuin” -aika poistuu ohitushetken jälkeen ilman uutta vastausta; vanha version 2 vastaus toimii ja haun tai paikallisyhteyden häiriö näkyy ennusteen rinnalla.
- [ ] 3.3 Aja kehityskoneella `go test ./...`, `go test -race ./...`, `go vet ./...` sekä hakemistossa `web` komennot `npm run check` ja `npm run build`. Varmista paikallisella testiaineistolla, että HARMONIEn häiriö ei estä Editedin lämpötilan, säätilan tai tuntisateen eikä Haminan vedenkorkeuden näyttöä. Kirjaa tulokset `docs/acceptance.md`:hen.
