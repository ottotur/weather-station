# Tasks

## 1. Loppupäivän kertymä testimökin näkymässä

- [ ] 1.1 Laske ja näytä `web/src/CottageWeather.svelte`-näkymässä Editedin kertymä kuluvan Suomen päivän jäljellä oleville täysille tunneille. Lisää `web/tests/cottage-weather.spec.ts`-testit, joissa tavallisena päivänä 1 mm tunnissa tuottaa tasan klo 14.00 `10 mm` ja heti klo 14.00 jälkeen `9 mm`, ja tasan klo 23.00 `1 mm` vaihtuu tunnin alettua ilmoitukseksi, ettei täysiä tunteja ole. Tarkista, että tuntitaulukko näyttää silti alkaneen tunnin nykyisten sääntöjensä mukaan ja että aikaväli päättyy seuraavan paikallispäivän klo 00.00:aan selaimen aikavyöhykkeestä riippumatta.
- [ ] 1.2 Erota puuttuva kertymä kelvollisesta summasta. Tarkista selaintesteillä, että nollaiset tuntiarvot tuottavat `0 mm`, mutta puuttuva tuntirivi, puuttuva tai epäkelpo arvo, toistuva päättymisaika ja ennen keskiyötä loppuva sarja tuottavat puuttuvan tilan ilman määrää. Tarkista, että tavoiteltu aikaväli ja saatavilla olevat muut ennusteet näkyvät myös puuttuvassa tilassa.
- [ ] 1.3 Varmista selaintesteillä kellonsiirrot ja päivän vaihtuminen vastausten välillä. Kellonsiirtopäivinä paikallisen alkukeskiyön ja seuraavan keskiyön välillä 1 mm tunnissa tuottaa keväällä `23 mm` ja syksyllä `25 mm`; kun alkuraja on toisen syksyn klo 03.00:n kohdalla, tämä tunti otetaan mukaan ja ensimmäinen jätetään pois. Tavallisena yönä testaa, että sama vastaus riittää poistamaan alkaneen päivän tulevien vuorokausien listalta ja laskemaan sen aamun täysistä tunneista uuden yhteenvedon.
- [ ] 1.4 Kytke yhteenveto Editedin nykyiseen lähdetilaan ja palvelinyhteyden katkosmerkintään. Tarkista selaintestissä, että HARMONIE-tuulivalinnalla Editedin viimeinen kattava kertymä näkyy alkuperäisine viiteaikoineen ja tuoreustiloineen myös Editedin hakuhäiriössä. Tarkista erikseen, että paikallisen palvelimen yhteyskatkossa tuoreuden epävarmuus näkyy ja kertymä päivittyy kellon mukana.

## 2. Kokonaisuuden tarkistus

- [ ] 2.1 Aja `npm run check`, `npm test` ja `npm run build` hakemistossa `web` sekä `openspec validate add-test-cottage-remaining-day-precipitation --strict`. Varmista, että nykyiset tuntisateen, tulevien vuorokausien kertymien ja säärajapinnan käyttöliittymätestit menevät läpi uuden yhteenvedon rinnalla.
