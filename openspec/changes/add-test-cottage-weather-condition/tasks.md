# Tasks

## 1. FMI-haku, säävälimuisti ja rajapinta

- [x] 1.1 Lisää `WeatherSymbol3` nykyiseen HARMONIE-pyyntöön ja normalisoi dokumentoidut koodit. Testaa täsmällinen pyyntö, kentän luenta nimellä, lähdenäytteen koodit `3`, `31` ja `32`, puuttuva sarake, tuntematon koodi ja ei-kokonaisluku sekä virheellinen kenttäviite ja pelkkiä symboleja sisältävän ennusteen hylkäys.
- [x] 1.2 Säilytä sääsymboli sääpalvelun ja v1-välimuistin kautta. Testaa symbolin palautuminen uudelleenkäynnistyksessä, vanhan symbolittoman tallenteen luku alkuperäisine aikoineen ja kelvollisen tallenteen säilyminen hakuvirheessä.
- [x] 1.3 Lisää koodi, `index`-yksikkö ja säätilan oma kattavuus säärajapintaan. Testaa tunnettu koodi, `null`, symbolin muita kenttiä lyhyempi kattavuus ja voimassaoloikkunasta poistuva arvo. Päivitä `docs/api.md` ja vertaa esimerkkiä testivastaukseen.

## 2. Nykyinen tuntinäkymä

- [x] 2.1 Lisää säätilasarake, suomenkieliset tekstit, paikalliset kuvakkeet ja kattavuus. Kirjaa kuvaston lähdeversio ja toimita lisenssi. Tarkista jokaiselle pikaohjeen koodille teksti ja kuvake. Selaintestaa tunnettu ja puuttuva säätila, paikalliset kuvat, mobiilitaulukon vieritys ja nykyisten säätilojen näkyvyys.

## 3. Koko ketjun tarkistus

- [x] 3.1 Laajenna kehityskoneen FMI-valepalvelimeen perustuvaa koko ketjun testiä: varmista, että tunnettu koodi näkyy tekstinä ja kuvakkeena, ja tarkista symbolin puutteen ja rikkinäisen säävastauksen vaikutukset sääennusteeseen ja vedenkorkeuteen. Aja OpenSpec-validointi, Go- ja web-tarkistukset sekä selaintestit.

## Workflow follow-up

- Säätilan tekstin ja kuvakkeen jälkeen: [#11 tuntisade](https://github.com/ottotur/weather-station/issues/11) ja [#12 näennäinen lämpötila](https://github.com/ottotur/weather-station/issues/12), kun tehtävien FMI-vahvistukset on saatu.
- Tuntisateen jälkeen: [#13 vuorokausikertymä](https://github.com/ottotur/weather-station/issues/13), kun myös täyden ja vajaan paikallispäivän esitys on sovittu.
