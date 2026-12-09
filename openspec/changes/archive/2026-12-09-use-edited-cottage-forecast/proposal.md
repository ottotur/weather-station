# Proposal

## Why

Testimökin yleinen sääennuste halutaan samasta FMI:n virallisesta ennusteesta kuin Paikallissää. Mökin tuulelle ei ole vielä valittu paremmin sopivaa lähdettä, joten käyttäjä tarvitsee mahdollisuuden verrata Editedin ja HARMONIEn tuntiennusteita omiin havaintoihinsa.

## What Changes

- Haetaan lämpötila ja sääsymboli Editedistä. Haetaan tuulen nopeus, tulosuunta ja puuska molemmista lähteistä samalle mökkipisteelle ja enintään 48 tunniksi.
- Lisätään tuulinäkymän valinnat **Edited**, **HARMONIE** ja **Molemmat**. Oletus on **Molemmat**, ja selain muistaa käyttäjän valinnan.
- Näytetään lähteiden ajat, kattavuus ja hakuhäiriöt erikseen. Puuttuvaa arvoa ei korvata toisesta ennusteesta.
- [#11:n tuntisade](https://github.com/ottotur/weather-station/issues/11) lisätään erikseen tämän muutoksen jälkeen. Sen lähteeksi tulee Edited, kun juuri sen `Precipitation1h`-kentän tulkinta on vahvistettu.
- Vertailu on käyttäjän tekemä: tähän muutokseen ei kuulu automaattista arviointia, havaintolähdettä eikä ennustehistorian keruuta.

## Capabilities

### New Capabilities

Ei uusia kyvykkyyksiä.

### Modified Capabilities

- `cottage-weather-forecast`: vaihtaa yleisen ennusteen lähteeksi Editedin ja lisää valinnaisen tuntikohtaisen tuulivertailun HARMONIEn kanssa.

## Impact

- Koskee FMI-hakua ja XML:n validointia, sääennusteiden ajastusta ja välimuistia, `GET /api/weather/cottage` -rajapintaa sekä mökin tuntitaulukkoa.
- **BREAKING:** Paikallinen säärajapinta versioidaan kahdelle lähteelle; palvelin ja selain päivitetään yhdessä. Vedenkorkeusrajapinta säilyy ennallaan.
