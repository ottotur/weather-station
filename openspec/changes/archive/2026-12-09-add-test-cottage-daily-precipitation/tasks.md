# Tasks

## 1. Kertymä ja rajapinta

- [x] 1.1 Laske vuorokausikertymät hyväksytystä Edited-tuntisarjasta. Varmenna laskentatesteissä päivämäärät ja summat: 9.12.2026 → 27 mm (ensimmäinen tunti 2 mm, viimeinen 3 mm ja muut 22 tuntia kukin 1 mm); 28.3.2027 → 23 mm (1 mm/tunti); 31.10.2027 → 28 mm (klo 03 alkavat jaksot 2 ja 3 mm, muut 23 tuntia kukin 1 mm). Lisää tavallisen päivän molemmille puolille eri nollasta poikkeavat sadearvot ja varmista, etteivät ne muuta summaa.
- [x] 1.2 Varmenna, ettei päivää julkaista, jos ensimmäinen, viimeinen tai keskimmäinen tunti puuttuu, tuntiarvo on epäkelpo tai duplikaatti korvaa puuttuvan tunnin niin, että rivimäärä pysyy oikeana. Varmenna myös, ettei kokonaan katettua kuluvaa päivää julkaista paikallisena alkukeskiyönä.
- [x] 1.3 Julkaise kertymät `edited.dailyPrecipitation`-taulukossa ja dokumentoi kenttä `docs/api.md`:ssä. Tarkista `go test ./internal/httpapi` -testeissä version 2 vastauksesta täsmälleen `{"date":"2027-03-28","amount":2.875}` ja `{"date":"2027-03-29","amount":6}` tässä järjestyksessä, kun ennusteikkuna alkaa 27.3. klo 23 Suomen aikaa ja päivien tuntiarvot ovat 0,125 ja 0,25 mm. Tarkista myös täyden sateettoman päivän numeerinen nolla, `[]` vajaalla tai puuttuvalla ennusteella ilman täysiä päiviä sekä kertymäkentän puuttuminen HARMONIEsta.

## 2. Näkymä

- [x] 2.1 Näytä ennustettu vuorokausisadekertymä päivämäärineen ja kuvaa näkymä `docs/user.md`:ssä. Tarkista selaintestissä päivämäärä ja `0 mm`. Tarkista erikseen, että `[]` ja vanha vastaus ilman kenttää näyttävät saman ilmoituksen kertymien puuttumisesta, eivät nollaa. Varmenna kummassakin tapauksessa, että tuntitaulukko näyttää edelleen testiaineiston lämpötilan, tuntisateen ja HARMONIEn tuulen niiden odotetuilla arvoilla. Aja `npm run check` hakemistossa `web`.
- [x] 2.2 Varmenna selaintestissä, että kertymä näkyy juuri ennen päivän Suomen ajan alkukeskiyötä ja poistuu keskiyöllä, vaikka uutta rajapintavastausta ei ole saatu.
- [x] 2.3 Varmenna selaintestissä Editedin lähdetiedot ja hakuhäiriö: anna lähteille eri viiteajat ja valitse tuulelle HARMONIE. Tarkista, että näytetty päivä ja tarkka kertymä säilyvät Edited-haun epäonnistuessa ja että näkyvät alkuperäinen Edited-viiteaika, viiteaikaa vastaava tuoreustila ja Editedin hakuhäiriömerkintä.

## 3. Yhteensopivuus

- [x] 3.1 Varmenna koko ketjun häiriötestissä, että Edited-haun epäonnistuessa viimeinen kattava vuorokausikertymä säilyy samalla, kun HARMONIEn tuuli ja vedenkorkeus päivittyvät uusiin odotettuihin arvoihin. Varmenna myös, että nykyinen tuntisade ja tuulivalinta toimivat edelleen.
- [x] 3.2 Aja projektin Go-testit, race-tarkistus, `go vet`, käyttöliittymän käännös, selaintestit ja OpenSpecin tiukka validointi.
