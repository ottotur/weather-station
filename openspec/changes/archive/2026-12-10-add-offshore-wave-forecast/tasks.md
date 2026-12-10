# Tasks

## 1. Sijaintiasetukset

- [x] 1.1 Lisää `WEATHER_LOCATIONS_FILE` ja dokumentoi esimerkkitiedosto nykyisillä testipisteillä. Käynnistystesteissä kahden asetetun pisteen nimet ja koordinaatit säilyvät erillään; ilman tiedostoa tai mökkikohtaa mökin oletus on `60.434318, 26.687825`. Ilman ulappakohtaa WAM-hakuja syntyy nolla.
- [x] 1.2 Testaa asetusten hylkäys käynnistyksessä: annettu polku puuttuu tai ei avaudu, tiedosto tai kenttä on virheellinen, ulappapisteen nimi puuttuu, annettu nimi on tyhjä tai koordinaatti on puuttuva, `null` tai sallitun alueen ulkopuolella. Varmista, että nimettömän mökkikohteen asetukset ja kelvollinen koordinaatin nolla hyväksytään eikä virheellinen tiedosto käynnistä hakuja oletuspisteille.
- [x] 1.3 Kytke mökin sijainti Edited- ja HARMONIE-hakuihin, välimuistiin ja rajapintaan. Vaihda mökkipiste ja estä molemmat uudet haut: varmista uusien pyyntöjen koordinaatit, uudelle pisteelle tyhjä API-vastaus ja muuttumattoman ulappapisteen välimuistiarvot. Käynnistä lisäksi uudelleen samalla mökkipisteellä ja varmista Editedin sekä vanhan version HARMONIE-välimuistin arvot ja lähdeajat.
- [x] 1.4 Varmenna yhteinen koordinaattitarkkuus molemmille pisteille. Leveysasteet `60.4343181` ja `60.4343182` tuottavat haussa ja rajapinnassa saman `60.434318`-arvon ja säilyttävät saman pisteen välimuistin. Arvo `60.4343189` tuottaa `60.434319`-arvon eikä käytä aiemman pisteen välimuistia.
- [x] 1.5 Välitä valinnainen `requested.name` nykyisessä mökkisäärajapinnassa ja käytä sitä otsikossa. Rajapinta- ja selaintestit osoittavat, että ”Kesämökki” näkyy otsikossa. Otsikko on ”Mökkisää”, kun nimeä ei ole asetettu tai selain saa aiemman version vastauksen ilman nimeä.

## 2. WAM-lähde

- [x] 2.1 Hae yksi rajattu WAM-näyte Lilla Krokön testipisteelle, tallenna vastaus muuttamattomana ja kirjaa manifestiin pyynnön URL, UTC-hakuaika, FMI-attribuutio ja näytteen rajoitukset. Tarkista offline-testissä että näytteestä saadaan dokumentoidut kentät, pyydetyn pisteen vastaavuus, lähteen viiteaika sekä näytekohtaiset arvo- ja aikaleimaodotukset.
- [x] 2.2 Toteuta WAM-pistehaku ja tarkista paikallisella lähdepalvelimella kyselytunniste, kentät `SigWaveHeight,WaveDirection`, koordinaattijärjestys, 60 minuutin askel sekä UTC-ikkuna. Esimerkiksi klo 19.05 UTC aloitettu haku alkaa klo 19.00 UTC ja päättyy 48 tuntia sen jälkeen.
- [x] 2.3 Tarkista lähdevastauksen rakenne ja piste. Jäsennystestissä alle metrin poikkeama hyväksytään. Testaa erikseen vähintään metrin poikkeama synteettisessä palautetussa pisteessä ja aikasarjan sijainnissa siten, että toinen täsmää; kummankin vastauksen sekä puuttuvan sijainnin pitää johtaa hylkäykseen. Käsittele WFS-virhe myös HTTP 200 -vastauksessa ja hylkää tuntematon koordinaatti- tai kenttäviite ja moniselitteinen aika.
- [x] 2.4 Tarkista kentät ja aikasarja tunnetulla testivastauksella. Korkeus `1.53` ja suunta `159` kohdistuvat samalle ajalle, puuttuvat tai epäkelvot suureet jäävät kenttäkohtaisesti tyhjiksi, `0 m` ja `0°` säilyvät ja kokonaan puuttuva tunti jää aukoksi.
- [x] 2.5 Testaa WAM-päivityksen hyväksyntäraja. Pelkkiä suuntia sisältävä, kokonaan käyttökelvoton tai haun aikana kokonaan päättynyt aineisto merkitään hakuhäiriöksi eikä korvaa aiempaa korkeuden `1.53` ja suunnan `159` sisältävää ennustetta. Tyhjässä käynnistyksessä pelkistä suunnista ei synny ennustetta. Aineisto hyväksytään, jos vähintään yhdellä näytettävällä tunnilla on kelvollinen korkeus, vaikka toisella tunnilla olisi vain tulosuunta.

## 3. Ajastus, välimuisti ja rajapinta

- [x] 3.1 Ajasta WAM-haku käynnistyksessä ja tunnin välein. Varmista yksi käynnistyshaku, nolla lisähakua usean selaimen pyynnöistä silloin, kun WAM-hakua ei ole käynnissä, ja yksi haku seuraavalla vapaalla 60 minuutin ajastusvuorolla. Pidätä erillisessä testissä WAM-hakua: uusia päällekkäisiä hakuja ei synny, ja mökkisään sekä vedenkorkeuden haut etenevät.
- [x] 3.2 Tallenna WAM-ennuste omalla lähde- ja pisteidentiteetillä. Testaa epäonnistunut haku ja väärän pisteen vastaus aiemman ehjän ennusteen ollessa julkaistu. Kun uuden korkeuden `2.10` tallennus epäonnistuu ennen korvausta, varmista aiempi arvo `1.53` alkuperäisine aikoineen sekä ennen uudelleenkäynnistystä että sen jälkeen, päättyneiden rivien jäädessä pois. Ulappapisteen koordinaattien vaihtuessa vanhaa WAM-välimuistia ei julkaista mutta mökkisään välimuisti säilyy; ulappapisteen pelkkä nimen vaihto säilyttää WAM-välimuistin.
- [x] 3.3 Erota viiteaika, tulosaika, hakuaika ja hakutila. Kiinteän kellon testeissä täsmälleen 12 tunnin ikäinen ajo on tuore ja sitä vanhempi vanhentunut, onnistunut uudelleenhaku ei nuorenna samaa ajoa, ja viimeisimmän yrityksen häiriö näkyy onnistuneeseen päivitykseen asti.
- [x] 3.4 Lisää ja dokumentoi `GET /api/weather/offshore`. Rajapintatesteissä erottuvat määrittämätön ulappapiste, asetettu piste ilman ennustetta, tuore tai vanhentunut aineisto sekä erillinen hakuhäiriö. Tarkista palvelinaika, piste, FMI/WAM-lähde sekä testivastauksen toisistaan poikkeavat malliajon viiteaika, tulosaika ja hakuaika. Varmista, että odotetulla UTC-tasatunnilla palautuvat korkeus `1.53 m` ja tulosuunta `159°`.
- [x] 3.5 Testaa rajapinnan osittaiset arvot ja kattavuus. Kun suunnan arvot päättyvät klo 22 ja korkeuden klo 23 UTC, loppuajat ovat erikseen klo 22 ja 23 ja klo 23:n kelvollisen korkeuden rinnalla suunta on `null`. Tuntirivi, jolla vain suunta on kelvollinen, säilyttää sen ja palauttaa korkeudeksi `null`, kun toisella tunnilla on korkeus. Aineistossa ilman kelvollisia suuntia suunta ja sen kattavuus ovat `null`; pelkkiä suuntia palauttavan kylmäkäynnistyksen korkeus- ja suuntakattavuudet ovat molemmat `null`.

## 4. Aallokkonäkymä

- [x] 4.1 Näytä asetetun ulappapisteen nimi, lähde, merkitsevän aallonkorkeuden selite ja kuluvan tunnin yhteenveto. Selaintestissä klo 21.05 näytetään klo 21.00 ennusteen tarkat arvot, 180° näkyy etelästä ja 0° pohjoisesta. Puuttuvan suunnan kohdalla näkyy puutemerkintä kelvollisen korkeuden rinnalla. Kun kuluva tunti puuttuu, yhteenvedossa näkyy puutemerkintä ja seuraavan tunnin arvot näkyvät sen omalla taulukkorivillä.
- [x] 4.2 Lisää avattava tuntitaulukko ja kattavuus. Selaintestissä 28 tunnin aineistolle näytetään tarkka viimeinen kelvollinen aika ja sisäiselle aukkotunnille puutemerkintä ilman keksittyjä arvoja. Yli 48 tunnin sekä päättyneet rivit jäävät ulos. Tarkista Suomen paikallisaika ja syksyn kummankin samannimisen tunnin eri UTC-siirtymä.
- [x] 4.3 Testaa selaimessa määrittämätön tai ennusteeton piste sekä eri häiriötilat. Varmista näkyvä muutos tuoreesta vanhentuneeksi 12 tunnin rajan ylittyessä, viiteajan säilyminen ja palvelinaikaan perustuva tunnin vaihto ilman uutta vastausta. WAM-hakuhäiriö erotetaan paikallisesta yhteyskatkosta. Muut sää- ja vedenkorkeustiedot näkyvät aallokkovirheestä huolimatta.
- [x] 4.4 Hae uusi ennuste paikalliselta palvelimelta avattaessa, 60 sekunnin välein ja välilehdelle palattaessa. Selaintesteissä malliajon uusi viiteaika ja eri arvot ilmestyvät avoimelle sivulle seuraavan määräaikaishaun jälkeen ilman uudelleenlatausta; välilehdelle paluu päivittää ne ennen seuraavaa ajastusvuoroa. Selain ei pyydä WAM-ennustetta suoraan FMI:ltä.
- [x] 4.5 Testaa selaimessa onnistunut haku, WAM-hakuhäiriö ja palautuminen yhtenä ketjuna. Virheen aikana näkyvät aiemman malliajon tarkat arvot ja alkuperäiset ajat sekä erillinen hakuhäiriö. Seuraava onnistunut päivitys näyttää uuden ajon eri arvot ja ajat ja poistaa häiriömerkinnän.

## 5. Koko ketjun tarkistukset

- [x] 5.1 Varmenna paikallisella WFS-testipalvelimella ketju asetustiedostosta näkymään: WAM saa ulapan koordinaatit, Edited ja HARMONIE mökin koordinaatit, ja näkymässä näkyvät odotetut arvot ja lähde. Testaa myös käynnistys ilman tiedostoa sekä väärän WAM-pisteen vastaus tilanteessa, jossa mökkisää ja vedenkorkeus toimivat.
- [x] 5.2 Aja projektin Go-testit, kilpailutilatarkistus ja `go vet` sekä käyttöliittymän tyypitys-, selain- ja rakennustarkistukset. Aja kohdearkkitehtuurin arm64-ristiinkäännös ja OpenSpecin tiukka validointi; kirjaa tulokset.

  Tarkistettu 2026-12-10: `go test ./...`, `go test -race ./...`,
  `go vet ./...`, `GOOS=linux GOARCH=arm64 go build -o
  /tmp/opencode/weather-station-arm64 ./cmd/weather-station`,
  `npm run check`, `npm run build`, `npm test -- --workers=2` (77
  selaintestiä) sekä `openspec validate add-offshore-wave-forecast --strict`
  onnistuivat.
