# Tasks

## 1. Lähdeaineisto ja jäsennys

- [x] 1.1 Tallenna rajattu Edited-sadenäyte testimökkipisteestä nykyisillä kentillä ja `Precipitation1h`-kentällä. Kirjaa tarkka pyyntö, UTC-hakuaika, näytteen kenttäviite, aikaleimojen rajat ja äärellisten arvojen saatavuus. Kirjaa hakuikkunan ja ennusteen osien rajoilta, ovatko sadearvojen ajat tasatunteja ja sisältääkö aineisto rivikohtaista kertymän kestoa.
- [x] 1.2 Lisää sadekenttä vain Editedin nykyiseen hakuun. Tarkista FMI-pyyntötestillä, että Edited pyytää kuusi määriteltyä kenttää, HARMONIE edelleen vain kolme tuulikenttää ja molempien piste, UTC-hakuikkuna ja `timestep=60` säilyvät.
- [x] 1.3 Jäsennä sade valinnaisena, nimettynä kenttänä. Testaa XML-näytteillä, että `0.3` ja `0` säilyvät ja puuttuva sarake, `NaN`, `+Inf`, `-Inf` ja negatiivinen sadearvo jättävät sateen puuttuvaksi muiden kelvollisten arvojen säilyessä. Testaa myös, että ristiriitainen kenttäviite aiheuttaa lähdevirheen.
- [x] 1.4 Säilytä Editedin nykyinen julkaisuehto. Testaa sääpalvelussa, että vain sadetta sisältävä vastaus hylätään ja viimeinen kelvollinen Edited-ennuste säilyy omilla lähdeajoillaan.
- [x] 1.5 Ohita täysin `NaN`-arvoinen Edited-rivi vasta rakenne- ja aikavalidoinnin jälkeen. Testaa, että kelvollinen `NaN`-rivi ei tuota ennustepistettä, mutta edellisen pisteen aikaleiman toistava tai sarjan aikarajan ylittävä `NaN`-rivi aiheuttaa lähdevirheen.

## 2. Välimuisti ja paikallinen rajapinta

- [x] 2.1 Välitä valinnainen sadearvo sääpalvelun kopioinnin ja Edited-välimuistin kautta. Testaa uudelleenkäynnistyksessä, että `0` ja `0.3` palautuvat alkuperäisine aikoineen ja vanha Edited-tallenne ilman sadekenttää luetaan muiden arvojen osalta ennallaan.
- [x] 2.2 Lisää version 2 rajapintaan Editedin `precipitation`-arvo, `mm`-yksikkö ja kenttäkohtainen kattavuus. Tarkista, että UTC-aikaleimalla `2026-12-08T00:00:00Z` palautuu numero `0.3` ja yksikkö `mm` sekä että aito nolla on numero, puute ja yhteisen aukkorivin sade ovat `null`, sade ei lisää omia rivejä ja HARMONIE-vastaus säilyy ennallaan. Päivitä `docs/api.md` kuvaamaan myös kuluva tunti ja vertaa sen esimerkkiä testivastaukseen.
- [x] 2.3 Laske sateen kelpoisuus ja kattavuus koko tuntijaksosta kuluvan tunnin alusta. Testaa rajapinnassa, että klo 12.30 UTC jaksot 12–13 ja 13–14 hyväksytään. Tasatunnille asetetulla palvelinkellolla varmista, että tasan ikkunan alussa alkavan tunnin ja tasan +48 h kohdalla päättyvän tunnin kelvolliset sadearvot palautuvat. Kun aineistossa on lisäksi +48 h rajan ylittävä tunti, sille ei palaudu sadearvoa ja sateen kattavuus päättyy edelleen +48 h kohdalle. Siirrä palvelinkelloa käyttämällä samaa tallennettua ennustetta ilman FMI-hakua: varmista, että viimeinen sadearvo ja kattavuus säilyvät tunnin aikana ja muuttuvat `null`-arvoiksi täsmälleen tunnin päättyessä. Tarkista myös, että kelvollinen nolla voi päättää sateen kattavuuden.
- [x] 2.4 Testaa tuntiaskeleen ja lyhyemmän kattavuuden säännöt UTC-testiaineistolla: tasatunnille klo 15.00 päättyvä `0.3` hyväksytään, vaikka klo 14.00:n lähderivi puuttuu. Klo 15.30 päättyvä sadearvo on `null`; sateen kattavuus päättyy klo 15.00 ja lämpötilan klo 18.00.

## 3. Tuntinäkymä

- [x] 3.1 Näytä Editedin sade ja paikallinen tuntiväli. Testaa, että UTC-aikaleima `2026-12-08T00:00:00Z` ja arvo `0.3` näkyvät Suomessa 8.12. klo 01–02 ja `0,3 mm`; että `2026-12-07T22:00:00Z` näkyy välillä 7.12. klo 23–8.12. klo 00; ja että syksyn samannimiset kellonajat erotetaan UTC-siirtymillä.
- [x] 3.2 Testaa selaimessa nolla, kenttäkohtainen sadepuute ja kokonaan puuttuva tunti: `0 mm` erottuu puutteesta eikä HARMONIEn tuulirivi täytä sadeaukkoa. Tarkista tuulivalintoja vaihdettaessa, että Editedin sadearvo ja lähdetila säilyvät, ja testiaineiston viimeiset kattavuusajat ovat sateelle klo 15.00 ja lämpötilalle klo 18.00.
- [x] 3.3 Testaa selaimen kellon eteneminen ilman uutta onnistunutta vastausta. Kun viimeisen sadejakson alku ohitetaan, tarkista, että koko tunnin sademäärä ja kattavuus säilyvät tunnin päättymiseen asti; tunnin päätyttyä ne poistuvat. Tarkista, että näkymä selittää arvon kuvaavan koko tuntia ja että muiden suureiden aikarajaus säilyy.
- [x] 3.4 Testaa version 2 vastaus ilman sadekenttiä: sateen arvo ja kattavuus näkyvät puuttuvina, mutta testin lämpötila ja tuuli näkyvät oikein.
- [x] 3.5 Testaa tuntisadetaulukon mobiiliesitys: uusi sarake on luettavissa olemassa olevan taulukon vieritysalueella ilman sivun vaakavieritystä.

## 4. Koko ketjun tarkistus

- [x] 4.1 Testaa koko ketju FMI-valepalvelimella: Editedistä tulevat `0 mm`, `0,3 mm` ja sadeaukko näkyvät selaimessa oikeilla tunneilla.
- [x] 4.2 Testaa koko ketjussa erikseen Editedin hakuvirhe ja vain sadetta sisältävän Edited-vastauksen hylkäys. Aseta testikello siten, että viimeisestä onnistuneesta Edited-hausta on alle kaksi tuntia ja välimuistin sadetunti on kokonaan tuleva. Varmista kummassakin, että Editedin häiriö näkyy heti epäonnistumisen jälkeen ja viimeinen kelvollinen sademäärä `0,3 mm`, sen kattavuusaika ja alkuperäinen viiteaika säilyvät. Aseta HARMONIEn tuulelle ja vedenkorkeudelle tunnetut uudet arvot ja tarkista niiden näkyminen.
- [x] 4.3 Aja `openspec validate --all --strict --no-interactive`, `go test -race ./...`, `go vet ./...` sekä `web`-hakemistossa `npm run check`, `npm run build` ja `npm test`. Kirjaa tulokset.

Kuluvan tunnin ikkunasäännön tarkistukset 2026-12-08: OpenSpec-validointi
5/5, `go test -race ./...`, `go vet ./...`, `npm run check` (0 virhettä ja
varoitusta), `npm run build` ja `npm test` (40/40) läpäisivät.

Edellisen ikkunasäännön tarkistukset 2026-12-08: OpenSpec-validointi 5/5, `go test -race ./...`
ja `go vet ./...` läpäisivät. Webin `npm run check` (0 virhettä ja
varoitusta), `npm run build` ja `npm test` (33/33) läpäisivät.

## Workflow follow-up

- Synkronoi tai arkistoi `use-edited-cottage-forecast` ennen tämän muutoksen vaatimusten synkronointia pääspesifikaatioon.
- [#13:n vuorokausikertymä](https://github.com/ottotur/weather-station/issues/13) on erillinen jatkotyö.
