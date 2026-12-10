# Proposal

## Why

Venematkan olosuhteiden tarkastelussa tärkeintä on nähdä testiulappapisteen
aallonkorkeus ja tulosuunta sekä se, miten aallokko muuttuu seuraavien tuntien
aikana. Sama piste-ennuste antaa arvion myös kuluvan tunnin olosuhteista.

## What Changes

- Lisätään Lilla Krokön testiulappapisteelle (60.414616, 26.697395) Ilmatieteen
  laitoksen WAM-ennuste merkitsevästä aallonkorkeudesta ja aallokon tulosuunnasta.
- Näytetään kuluvan tunnin ennuste sekä avattava tuntitaulukko enintään
  48 tunniksi aineiston kattavuuden mukaan. Puuttuva tai vanhentunut tieto
  merkitään näkyvästi.
- Välitetään tulosuunta asteina, jotta myöhemmässä ulkoasu-uudistuksessa
  voidaan piirtää aallokon etenemissuuntaa osoittava nuoli.
- Ensimmäisen version ulkopuolelle jäävät poijuhavainnot ja muut
  havaintoasematiedot, aaltojakso, ulapan tuuliennuste ja nuolen toteutus.

## Capabilities

### New Capabilities

- `offshore-wave-forecast`: testiulappapisteen aallokkoyhteenveto ja
  tuntiennuste.

### Modified Capabilities

Ei muutoksia olemassa oleviin vaatimuksiin.

## Impact

Muutos lisää aallokkoaineiston palvelimen ennustehakuun ja paikalliseen
rajapintaan sekä oman aallokko-osion nykyiseen näkymään.

[FMI:n WAM-aineistokuvaus](https://www.ilmatieteenlaitos.fi/avoin-data-aaltoennustedata-wam)
ja [kenttämetatieto](https://opendata.fmi.fi/meta?observableProperty=forecast&param=SigWaveHeight,WaveDirection&language=eng)
kuvaavat ennustesuureet ja niiden yksiköt. Esiselvityksen
[pistekysely](https://opendata.fmi.fi/wfs?service=WFS&version=2.0.0&request=GetFeature&storedquery_id=fmi::forecast::wam::point::multipointcoverage&latlon=60.414616%2C26.697395&starttime=2026-12-10T19%3A00%3A00Z&endtime=2026-12-12T19%3A00%3A00Z&timestep=60)
palautti 10.12.2026 klo 19.05.56 UTC 49 tuntiarvoa kummallekin suureelle.
Ensimmäinen ennustetunti oli 10.12. klo 19.00 UTC: 1,53 m ja 159°.
Alkuperäistä vastausta ei tallennettu esiselvityksessä erilliseksi näytteeksi;
kyselylinkki ja aikaleima yksilöivät havainnon, eivät toista vanhaa malliajoa.
Havainto osoittaa aineiston saatavuuden kyseisessä haussa, mutta siitä ei voi
päätellä ennusteen tarkkuutta saaristossa tai jatkuvaa saatavuutta.
