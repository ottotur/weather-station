# Tasks

## 1. Lähdeaineisto ja jäsennys

- [ ] 1.1 Tallenna rajattu Edited-sadenäyte testimökkipisteestä nykyisillä kentillä ja `Precipitation1h`-kentällä. Kirjaa tarkka pyyntö, UTC-hakuaika ja näytteen kenttäviite, aikaleimojen rajat ja äärellisten arvojen saatavuus. Kirjaa, mitä reunoista ja ennusteen osien rajalta voi todeta näytteestä.
- [ ] 1.2 Lisää sadekenttä vain Editedin nykyiseen hakuun. Tarkista FMI-pyyntötestillä, että Edited pyytää kuusi määriteltyä kenttää, HARMONIE edelleen vain kolme tuulikenttää ja molempien piste, UTC-hakuikkuna ja `timestep=60` säilyvät.
- [ ] 1.3 Jäsennä sade valinnaisena, nimettynä kenttänä. Testaa XML-näytteillä, että `0.3` ja `0` säilyvät, puuttuva sarake, `NaN` ja negatiivinen sadearvo eivät tuota sademäärää ja rivin muut kelvolliset arvot jäävät käyttöön. Testaa, että kokonaan `NaN`-arvoista koostuva Edited-rivi ohitetaan ja ristiriitainen kenttäviite tai päällekkäinen aikaleima aiheuttaa lähdevirheen.
- [ ] 1.4 Säilytä Editedin nykyinen julkaisuehto. Testaa sääpalvelussa, että vain sadetta sisältävä vastaus hylätään ja viimeinen kelvollinen Edited-ennuste säilyy omilla lähdeajoillaan.

## 2. Välimuisti ja paikallinen rajapinta

- [ ] 2.1 Välitä valinnainen sadearvo sääpalvelun kopioinnin ja Edited-välimuistin kautta. Testaa uudelleenkäynnistyksessä, että `0` ja `0.3` palautuvat alkuperäisine aikoineen ja vanha Edited-tallenne ilman sadekenttää luetaan muiden arvojen osalta ennallaan.
- [ ] 2.2 Lisää version 2 rajapintaan Editedin `precipitation`-arvo, `mm`-yksikkö ja kenttäkohtainen kattavuus. Testaa, että aito nolla on numero, puute ja yhteisen aukkorivin sade ovat `null`, sade ei lisää omia rivejä ja HARMONIE-vastaus säilyy ennallaan. Päivitä `docs/api.md` ja vertaa sen esimerkkiä testivastaukseen.
- [ ] 2.3 Laske sateen kelpoisuus ja kattavuus koko tuntijaksosta. Testaa rajapinnassa, että klo 12.30 UTC jakso 12–13 jää pois ja 13–14 hyväksytään, täsmälleen ikkunan rajoille mahtuva tunti hyväksytään, tiedossa oleva vajaa jakso jää pois ja lämpötila näkyy sateen rajauksesta riippumatta. Tarkista, että kelvollinen nolla voi päättää sateen kattavuuden ja ilman hyväksyttyjä tunteja kattavuus on `null`.

## 3. Tuntinäkymä

- [ ] 3.1 Näytä Editedin sade ja sen paikallinen tuntiväli nykyisessä säätaulukossa. Testaa selaimessa, että `2026-12-08T00:00:00Z` ja `0.3` näkyvät Suomessa 8.12. klo 01–02 ja `0,3 mm`, ja että syksyn samannimiset kellonajat erotetaan UTC-siirtymillä.
- [ ] 3.2 Näytä sateen aito nolla, kenttäkohtainen puute, kokonaan puuttuva tunti ja lyhyempi kattavuus. Testaa selaimessa, että `0 mm` erottuu puutteesta, HARMONIEn tuulirivi ei täytä sadeaukkoa ja sateen arvo, kattavuus ja Editedin lähdetila säilyvät tuulivalintaa vaihdettaessa. Tarkista lisäksi taulukon käytettävyys mobiilileveydellä.

## 4. Koko ketjun tarkistus

- [ ] 4.1 Laajenna kehityskoneen FMI-valepalvelimeen perustuvaa koko ketjun testiä: Editedin nolla, sadekertymä ja aukko näkyvät selaimessa, ja Editedin hakuvirheessä viimeinen kelvollinen ennuste ja häiriötila näkyvät samalla kun HARMONIE ja vedenkorkeus toimivat. Aja `openspec validate --all --strict --no-interactive`, `go test -race ./...`, `go vet ./...` sekä `web`-hakemistossa `npm run check`, `npm run build` ja `npm test`.

## Workflow follow-up

- Synkronoi tai arkistoi `use-edited-cottage-forecast` ennen tämän muutoksen vaatimusten synkronointia pääspesifikaatioon.
- [#13:n vuorokausikertymä](https://github.com/ottotur/weather-station/issues/13) on erillinen jatkotyö.
