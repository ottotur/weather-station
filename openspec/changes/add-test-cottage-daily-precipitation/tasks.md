# Tasks

## 1. Kertymä ja rajapinta

- [ ] 1.1 Laske vuorokausikertymät hyväksytystä Edited-tuntisarjasta. Varmenna laskentatesteissä päivämäärät ja summat: 9.12.2026 → 27 mm (ensimmäinen tunti 2 mm, viimeinen 3 mm ja muut 22 tuntia kukin 1 mm); 28.3.2027 → 23 mm (1 mm/tunti); 31.10.2027 → 28 mm (klo 03 alkavat jaksot 2 ja 3 mm, muut 23 tuntia kukin 1 mm). Lisää tavallisen päivän molemmille puolille eri nollasta poikkeavat sadearvot ja varmista, etteivät ne muuta summaa.
- [ ] 1.2 Varmenna, ettei päivää julkaista, jos ensimmäinen, viimeinen tai keskimmäinen tunti puuttuu, tuntiarvo on epäkelpo tai duplikaatti korvaa puuttuvan tunnin niin, että rivimäärä pysyy oikeana. Varmenna myös, ettei kokonaan katettua kuluvaa päivää julkaista paikallisena alkukeskiyönä.
- [ ] 1.3 Julkaise kertymät `edited.dailyPrecipitation`-taulukossa ja dokumentoi kenttä `docs/api.md`:ssä. Varmista `go test ./internal/httpapi` -testeissä, että `date` ja `amount` välittyvät version 2 vastauksessa, sadeton täysi päivä välittyy numeerisena nollana ja vajaa tai puuttuva ennuste ilman täysiä päiviä palauttaa `[]`. HARMONIE-osioon ei lisätä kertymäkenttää.

## 2. Näkymä

- [ ] 2.1 Näytä ennustettu vuorokausisadekertymä päivämäärineen ja kuvaa näkymä `docs/user.md`:ssä. Tarkista selaintestissä päivämäärä ja `0 mm`; tarkista erikseen, että `[]` ja vanha vastaus ilman kenttää näyttävät saman ilmoituksen kertymien puuttumisesta, eivät nollaa. Aja `npm run check` hakemistossa `web`.
- [ ] 2.2 Varmenna selaintestissä, että kertymä näkyy juuri ennen päivän Suomen ajan alkukeskiyötä ja poistuu keskiyöllä, vaikka uutta rajapintavastausta ei ole saatu.
- [ ] 2.3 Varmenna selaintestissä Editedin lähdetiedot ja hakuhäiriö: anna lähteille eri viiteajat ja valitse tuulelle HARMONIE. Tarkista, että näytetty päivä ja tarkka kertymä säilyvät Edited-haun epäonnistuessa ja että näkyvät alkuperäinen Edited-viiteaika, viiteaikaa vastaava tuoreustila ja Editedin hakuhäiriömerkintä.

## 3. Yhteensopivuus

- [ ] 3.1 Varmenna koko ketjun häiriötestissä, että Edited-haun epäonnistuessa viimeinen kattava vuorokausikertymä säilyy samalla, kun HARMONIEn tuuli ja vedenkorkeus päivittyvät uusiin odotettuihin arvoihin. Varmenna myös, että nykyinen tuntisade ja tuulivalinta toimivat edelleen.
- [ ] 3.2 Aja projektin Go-testit, race-tarkistus, `go vet`, käyttöliittymän käännös, selaintestit ja OpenSpecin tiukka validointi.
