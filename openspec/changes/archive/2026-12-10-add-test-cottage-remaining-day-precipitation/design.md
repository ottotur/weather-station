# Design

## Context

`GET /api/weather/cottage` palauttaa `edited.points`-pisteissä julkaisukelpoiset tuntisateet: `time` on edeltävän tunnin UTC-päättymisaika. `web/src/CottageWeather.svelte` pitää jo näkymän ajan synkronoituna `serverTime`-arvoon ja päivittää sitä vastausten välillä. Täysien tulevien vuorokausien kertymät tulevat erikseen kentästä `edited.dailyPrecipitation`.

## Goals / Non-Goals

**Goals:** Johda selaimen yhteenvedon arvo, aikaväli ja saatavuus samasta Edited-vastauksesta näkymän kellon mukaan.

**Non-Goals:** Ei uutta palvelinlaskentaa, rajapintakenttää, lähdehakua tai muutosta tuntinäkymän aikarajaukseen.

## Decisions

1. Laske yhteenveto `edited.points`-arvoista suoraan, ennen tuntitaulukon yhdistämistä ja aukkojen täyttöä. Käytä näkymän nykyistä `currentTime`-arvoa ja nykyisen sadearvon kelpoisuussääntöjä. Palvelimen palauttama yksittäinen summa vanhenisi heti, kun mukaan laskettu tunti alkaa; selain voi laskea jäljellä olevan jakson uudelleen myös yhteyskatkossa.
2. Pyöristä alkuraja seuraavaan UTC-tasatuntiin, mutta säilytä tasan tasatunnilla nykyinen aika. Säilytä yhteenvedon tuntirajavertailussa aikaleiman millisekuntia pienempi osa erillään Unix-ajasta. Huomioi sama kulunut aika kuin näkymän nykyisessä kellossa, mutta vertaile kulunutta aikaa ja sekunnin murto-osaa tuntirajaan suhteutettuina, jotta suuren Unix-aikaluvun pyöristys ei hukkaa eroa. Muun näkymän aikarajaus säilyy. Etene tunnin askelin ja testaa jakson **alkuajan** paikallispäivä nykyisellä `Europe/Helsinki`-päivämuotoilulla. Ensimmäinen seuraavan paikallispäivän alku on loppuraja. Tarkista arvo aina tunnin **päättymisajalta**, myös keskiyöhön päättyvältä tunnilta. Näin syksyn samannimiset tunnit eivät yhdisty eikä keväällä synny keinotekoista aukkoa. Päivän rajaa ei määritetä lisäämällä 24 tuntia.
3. Erota kolme näyttötilannetta: kelvollinen summa, vajaa kattavuus ja ei jäljellä olevia täysiä tunteja. Tarkista jokainen odotettu päättymisaika sekä sen yksikäsitteisyys ennen summan näyttämistä. Käytä nykyistä Suomen ajan muotoilua kummallekin rajalle ja esitä yhteenveto omalla otsikollaan tulevien vuorokausien kertymien yhteydessä. Nykyiset Editedin tilarivi ja palvelinyhteyden katkosmerkintä koskevat myös yhteenvetoa.

## Risks / Trade-offs

- Lyhyestä ennusteesta saisi osasumman, mutta lukija voisi tulkita sen kattavan koko loppupäivän. Näytä tällöin aikaväli ja ilmoita kertymän puuttuvan.
- Tasatunnin tarkka rajatapaus voi jäädä väliin selaimen kellon päivitysaskelten vuoksi. Käytä todellista näkymän laskentahetkeä ja testaa täsmällinen raja pysäytetyllä kellolla; älä pyöristä nykyhetkeä alas.

## Migration Plan

Käyttöliittymä toimii nykyisellä version 2 rajapinnalla. Jos vanhassa vastauksessa tai välimuistista muodostetuissa pisteissä ei ole sadearvoa, yhteenveto näyttää puuttuvan tiedon. Tietojen muunnosta ei tarvita.
