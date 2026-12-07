# Tasks

## 1. Sovita muutokset pääspesifikaatioon

- [x] 1.1 Synkronoi ja arkistoi toteutettu `add-test-cottage-weather-condition`. Sovita tämä delta päivitettyihin haku- ja säätilavaatimuksiin sekä vanhan HARMONIE-välimuistin tulkintaan. Tarkista `openspec validate use-edited-cottage-forecast --strict`.

## 2. Hae ja säilytä ennusteet erikseen

- [ ] 2.1 Rajaa Edited- ja HARMONIE-pyynnöt speksin kenttiin ja validoi vastaukset lähdekohtaisesti. Testaa kummankin kyselyparametrit, prosessiviite, aika- ja kenttäviitteet sekä puuskakenttä oikeilla XML-näytteillä. Kattaa myös puuttuva puuska, muuten kelvollinen Edited-vastaus ilman sääsymbolia ja pelkkiä sääsymboleita sisältävä kelvoton vastaus.
- [ ] 2.2 Päivitä molemmat lähteet itsenäisesti ja säilytä viimeiset kelvolliset tilat lähteittäin. Testaa päällekkäisen haun esto, hitaan tai virheellisen lähteen eristys, lähdekohtaiset häiriö- ja tuoreusrajat sekä uudelleenkäynnistys aiemmalla HARMONIE-välimuistilla ja uuden lähteen välimuistilla.

## 3. Tarjoa molemmat lähteet käyttöliittymälle

- [ ] 3.1 Versioi paikallinen säärajapinta ja päivitä selaimen käyttämä sopimus. Testaa lähteet, puuttuvat arvot, kenttäkohtainen kattavuus ja aikarajaus, kun vain yksi lähde toimii tai molemmat puuttuvat. Dokumentoi version 2 kentät ja lähdekohtaiset tilat tiedostoon `docs/api.md` ja lisää esimerkki, jossa vain toinen lähde on saatavilla.
- [ ] 3.2 Lisää Edited-, HARMONIE- ja Molemmat-valinnat sekä valinnan säilytys. Testaa selaimessa oletus ja säilyminen, lähteiden eri viiteajat ja puuttuva viiteaika, lähteiden kohdistus puuttuvalla tunnilla ja kesäajan vaihtuessa, puuskan puuttuminen, mobiiliesitys sekä Editedin lämpötilan ja sääsymbolin pysyminen valinnasta riippumatta.

## 4. Tarkista toiminta yhdessä

- [ ] 4.1 Aja sovelluksen selain- ja palvelintarkistukset. Varmenna koko ketjussa, että yhden lähteen häiriö jättää toisen lähteen ja vedenkorkeuden näkyviin ja että lähdemerkinnät ja tuntikohtainen vertailu mahtuvat myös mobiilinäkymään.
