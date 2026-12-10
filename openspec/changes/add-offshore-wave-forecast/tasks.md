# Tasks

## 1. Sijaintiasetukset

- [ ] 1.1 Lisää `WEATHER_LOCATIONS_FILE` ja dokumentoi esimerkkitiedosto nykyisillä testipisteillä. Käynnistystesteissä kahden asetetun pisteen nimet ja koordinaatit säilyvät erillään; ilman tiedostoa tai mökkikohtaa mökin oletus on `60.434318, 26.687825`. Ilman ulappakohtaa WAM-hakuja syntyy nolla.
- [ ] 1.2 Testaa asetusten hylkäys käynnistyksessä: annettu polku puuttuu tai ei avaudu, tiedosto tai kenttä on virheellinen, nimi puuttuu, koordinaatti on puuttuva, `null` tai sallitun alueen ulkopuolella. Varmista, että kelvollinen koordinaatin nolla hyväksytään ja virheellinen tiedosto ei käynnistä hakuja oletuspisteille.
- [ ] 1.3 Kytke mökin sijainti Edited- ja HARMONIE-hakuihin, välimuistiin ja rajapintaan. Testaa, että mökkipisteen vaihto muuttaa molempien hakujen koordinaatit ja myös tyhjän rajapintavastauksen pisteen. Vanhan mökkipisteen välimuisti ei kelpaa ja asetettu ulappapiste pysyy ennallaan.

## 2. WAM-lähde

- [ ] 2.1 Hae yksi rajattu WAM-näyte Lilla Krokön testipisteelle, tallenna vastaus muuttamattomana ja kirjaa manifestiin pyynnön URL, UTC-hakuaika, FMI-attribuutio ja näytteen rajoitukset. Tarkista offline-testissä että näytteestä saadaan dokumentoidut kentät, pyydetyn pisteen vastaavuus, lähteen viiteaika sekä näytekohtaiset arvo- ja aikaleimaodotukset.
- [ ] 2.2 Toteuta WAM-pistehaku ja tarkista paikallisella lähdepalvelimella kyselytunniste, kentät `SigWaveHeight,WaveDirection`, koordinaattijärjestys, 60 minuutin askel sekä UTC-ikkuna. Esimerkiksi klo 19.05 UTC aloitettu haku alkaa klo 19.00 UTC ja päättyy 48 tuntia sen jälkeen.
- [ ] 2.3 Tarkista lähdevastauksen rakenne ja piste. Jäsennystesteissä alle metrin poikkeama hyväksytään, vähintään metrin poikkeama tai puuttuva sijainti hylätään. Käsittele WFS-virhe myös HTTP 200 -vastauksessa ja hylkää tuntematon koordinaatti- tai kenttäviite ja moniselitteinen aika.
- [ ] 2.4 Tarkista kentät ja aikasarja. Varmista testeillä, että korkeus `1.53` ja suunta `159` kohdistuvat samalle ajalle, puuttuvat tai epäkelvot suureet jäävät kenttäkohtaisesti tyhjiksi, `0 m` ja `0°` säilyvät ja kokonaan puuttuva tunti jää aukoksi. Varmista myös, että käyttökelvoton tai haun aikana kokonaan päättynyt aineisto käsitellään hakuhäiriönä.

## 3. Ajastus, välimuisti ja rajapinta

- [ ] 3.1 Ajasta WAM-haku käynnistyksessä ja tunnin välein. Testaa estetyllä haulla, että seuraava ajastusvuoro tai useat selainpyynnöt eivät aloita päällekkäistä WAM-hakua ja että mökkisään sekä vedenkorkeuden haut etenevät.
- [ ] 3.2 Tallenna WAM-ennuste omalla lähde- ja pisteidentiteetillä. Testaa epäonnistunut haku, väärän pisteen vastaus, ennen korvausta epäonnistunut tallennus ja uudelleenkäynnistys: samalle pisteelle aiempi ehjä ennuste säilyy, mutta koordinaattien vaihdon jälkeen ei julkaista edellisen pisteen välimuistia. Pelkkä nimen vaihto ei mitätöi välimuistia.
- [ ] 3.3 Erota viiteaika, tulosaika, hakuaika ja hakutila. Kiinteän kellon testeissä täsmälleen 12 tunnin ikäinen ajo on tuore ja sitä vanhempi vanhentunut, onnistunut uudelleenhaku ei nuorenna samaa ajoa, ja viimeisimmän yrityksen häiriö näkyy onnistuneeseen päivitykseen asti.
- [ ] 3.4 Lisää ja dokumentoi `GET /api/weather/offshore`. Rajapintatesteissä erottuvat määrittämätön ulappapiste, asetettu piste ilman ennustetta, tuore tai vanhentunut aineisto sekä erillinen hakuhäiriö. Tarkista palvelinaika, asetetun pisteen identiteetti, UTC-rivit ja yksiköt. Kun suunnan arvot päättyvät klo 22 ja korkeuden klo 23 UTC, loppuajat eroavat ja klo 23:n suunnaksi palautuu `null`.

## 4. Aallokkonäkymä

- [ ] 4.1 Näytä asetetun ulappapisteen nimi, lähde, merkitsevän aallonkorkeuden selite ja kuluvan tunnin yhteenveto. Selaintestissä klo 21.05 näytetään klo 21.00 ennuste, kelvollinen 180° näkyy tulosuuntana etelästä ja 0° pohjoisesta. Puuttuva suunta ei peitä saatavilla olevaa korkeutta. Jos kuluva tunti puuttuu, seuraavaa tuntia ei näytetä sen tilalla.
- [ ] 4.2 Lisää avattava tuntitaulukko ja kattavuus. Selaintestissä 28 tunnin aineisto ei näytä 48 tuntia kattavana ja sisäinen aukkotunti näkyy; yli 48 tunnin sekä päättyneet rivit jäävät ulos. Tarkista Suomen paikallisaika ja syksyn kummankin samannimisen tunnin eri UTC-siirtymä.
- [ ] 4.3 Testaa selaimessa määrittämätön tai ennusteeton piste sekä eri häiriötilat. Vanhentunut ajo näkyy viiteaikoineen, WAM-hakuhäiriö erotetaan paikallisesta yhteyskatkosta, ja palvelinaikaan perustuva kello vaihtaa tunnin myös ilman uutta vastausta. Muut sää- ja vedenkorkeustiedot näkyvät aallokkovirheestä huolimatta.

## 5. Koko ketjun tarkistukset

- [ ] 5.1 Varmenna paikallisella WFS-testipalvelimella ketju asetustiedostosta näkymään: WAM saa ulapan koordinaatit, Edited ja HARMONIE mökin koordinaatit, ja näkymässä näkyvät odotetut arvot ja lähde. Testaa myös käynnistys ilman tiedostoa sekä väärän WAM-pisteen vastaus tilanteessa, jossa mökkisää ja vedenkorkeus toimivat.
- [ ] 5.2 Aja projektin Go-testit, kilpailutilatarkistus ja `go vet` sekä käyttöliittymän tyypitys-, selain- ja rakennustarkistukset. Aja kohdearkkitehtuurin arm64-ristiinkäännös ja OpenSpecin tiukka validointi; kirjaa tulokset.
