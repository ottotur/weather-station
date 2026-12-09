# FMI:n tuntuu kuin -lämpötila avoimessa datassa

## Edited: tarkistus ja hyväksyntää odottava lähdetulkinta 9.12.2026

Käyttäjä päätti jatkaa oman selvityksensä perusteella pyytämättä FMI:ltä
virallista vastausta. Alla erotetaan havaittu näyte oletuksista. **Tulkinta
hyväksyttiin käyttäjän toimesta 9.12.2026 toteutuksen pohjaksi.** Yksittäinen
näyte ei ole saatavuustakuu eikä vahvista
yksikköä, menetelmää tai aikaleiman merkitystä.

### Rajattu yhteishaku testimökkipisteestä

- Haku tehtiin 2026-12-09 klo 16.49.37 UTC; HTTP-vastaus oli 200 ja
  `FeatureCollection`-vastauksen `timeStamp` oli `2026-12-09T16:49:37Z`.
- [Alkuperäinen rajattu XML-vastaus](evidence/edited-feelslike-2026-12-09.xml)
  on Ilmatieteen laitoksen avointa dataa, [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
  SHA-256: `a68aca3aed8ef735de13e8f2610067e48d2cdfcec6099667e851371d27648dca`.
- [Tarkka kysely](https://opendata.fmi.fi/wfs?service=WFS&version=2.0.0&request=GetFeature&storedquery_id=fmi%3A%3Aforecast%3A%3Aedited%3A%3Aweather%3A%3Ascandinavia%3A%3Apoint%3A%3Amultipointcoverage&latlon=60.434318%2C26.687825&parameters=Temperature%2CWeatherSymbol3%2CWindSpeedMS%2CWindDirection%2CHourlyMaximumGust%2CPrecipitation1h%2CFeelsLike&timestep=60&starttime=2026-12-09T16%3A00%3A00Z&endtime=2026-12-09T17%3A00%3A00Z)
  pyysi yhden pisteen ja tunnin ikkunan. Vastaus palautti pyöristetyn pisteen
  `60.43432, 26.68783`, säännön `Linear` ja seitsemän pyydettyä kenttää
  pyydetyssä järjestyksessä.
- `FeelsLike` oli seitsemäs `swe:field`; sen vastauksessa ilmoitettu viite oli
  `https://opendata.fmi.fi/meta?observableProperty=forecast&param=FeelsLike&language=eng`.
  Viitteen esiintyminen ei todista sen määritelmän saatavuutta tai yksikköä.
- `analysisTime` oli `2026-12-09T16:40:00Z`, `resultTime`
  `2026-12-09T16:44:41Z`. Näytteessä `Temperature` / `FeelsLike` oli
  `-4.27` / `-8.195909` ajalle `2026-12-09T16:00:00Z` ja `-4.51` /
  `-7.768657` ajalle `2026-12-09T17:00:00Z`. Muut pyydetyt kentät olivat
  molemmilla riveillä mukana. Yhteishaku ja aikaleimakohdistus toimivat tässä
  näytteessä; tämä ei vahvista laskennan aikajaksotulkintaa.

### Oletukset ja rajat

- Käyttäjän selvityksen perusteella `FeelsLike` tulkitaan laskennalliseksi
  koetuksi lämpötilaksi, yksiköksi oletetaan °C ja arvo kohdistetaan suoraan
  saman aikaleiman lämpötilaan. Näitä ei ole vahvistettu juuri Edited-WFS:lle
  virallisella vastauksella tai näytteen metatiedoista.
- [SmartMet Newbase -lähdekoodi](https://github.com/fmidev/smartmet-library-newbase/blob/master/newbase/NFmiMetMath.cpp)
  on käyttäjän selvityksen menetelmäviite tuulen, kosteuden ja mahdollisen
  säteilyn vaikutuksille sekä puuttuville syötteille. Ei ole vahvistettu,
  käyttääkö Edited-WFS tätä funktiota tai välittääkö se säteilytiedon.
  [TimeSeries-dokumentaatio](https://github.com/fmidev/smartmet-plugin-timeseries/blob/master/docs/Using-the-Timeseries-API.md)
  ei yksin osoita WFS:n toteutuspolkua.
- Puuttuva tai epäkelpo yksittäinen arvo käsitellään puuttuvana, ei nollana;
  kokonaan puuttuva `FeelsLike`-kenttä ei yksin hylkää muuten kelvollista
  ennustetta. Nämä ovat sovelluksen päätettyjä käsittelysääntöjä, eivät
  vahvistus kaikista FMI:n poikkeustilanteista.
- Näytteessä havaittu kenttäviite on ehdotettu hyväksyttäväksi ilman
  ajonaikaista metatietohakua. Jos mukana olevan kentän viite myöhemmin
  poikkeaa hyväksytystä tai yksikkö on ristiriitainen, uusi Edited-vastaus
  hylätään, edellinen ennuste säilytetään ja käyttäjälle näytetään
  Edited-hakuhäiriö. Viiteristiriidasta kirjataan lokiin syy sekä odotettu ja
  saatu viite. Poikkeama ei itsessään todista suureen merkityksen muutosta.

Selvitys 7.12.2026 (UTC). **Johtopäätös:** `FeelsLike` palautui suoraan
numeerisena sekä HARMONIE-piste-ennusteen että säähavaintojen WFS-kyselyssä.
Kentän metatietomääritelmä, yksikkö ja laskentamenetelmä eivät kuitenkaan
selvinneet FMI:n tarkistetuista avoimen datan lähteistä. Yksittäiset onnistuneet
vastaukset eivät ole saatavuus- tai yhteensopivuustakuu.

## Rajatut live-tarkistukset

- [HARMONIE-piste-ennuste](https://opendata.fmi.fi/wfs?service=WFS&version=2.0.0&request=getFeature&storedquery_id=fmi::forecast::harmonie::surface::point::multipointcoverage&place=Helsinki&starttime=2026-12-07T18:00:00Z&endtime=2026-12-07T19:00:00Z&timestep=60&parameters=Temperature,FeelsLike):
  vastaus klo 18.13 UTC sisälsi kentät tässä järjestyksessä ja arvoparit
  `4.1 -0.977777` ja `3.7 -1.659412`, vastaavasti klo 18 ja 19 UTC.
  `analysisTime` oli klo 15 UTC. Tämä todistaa kyseisen kenttänimen
  toimineen tässä kyselyssä, ei sen laskutapaa.
- [Havaintoasema Kotka Rankki, FMISID 101030](https://opendata.fmi.fi/wfs?service=WFS&version=2.0.0&request=getFeature&storedquery_id=fmi::observations::weather::multipointcoverage&fmisid=101030&starttime=2026-12-07T17:00:00Z&endtime=2026-12-07T18:00:00Z&timestep=10&parameters=t2m,FeelsLike):
  vastaus klo 18.13 UTC sisälsi molemmat kentät ja seitsemän aikapistettä;
  klo 18 arvopari oli `4.8 0.2`. Tämä osoittaa arvon palautuneen
  havaintokyselystä, **ei** sitä, että tuntuma olisi suoraan mitattu suure
  tai millä syötteillä se on laskettu.
- Kumpaakin aineistoa haettiin kerran: yksi paikka, tunnin aikaväli ja kaksi
  kenttää, ei toistuvaa pollausta. Linkkien tulos voi muuttua tai vanhentua.
  `timestep` on minuuttien aikaväli, ei itsessään keskiarvoistusjakso.
  Ks. [ennustekyselyn kuvaus](https://opendata.fmi.fi/wfs?service=WFS&version=2.0.0&request=DescribeStoredQueries&storedquery_id=fmi::forecast::harmonie::surface::point::multipointcoverage)
  ja [havaintokyselyn kuvaus](https://opendata.fmi.fi/wfs?service=WFS&version=2.0.0&request=DescribeStoredQueries&storedquery_id=fmi::observations::weather::multipointcoverage).

## Metatieto ja tulkinnan rajat

[Ennustemetatietopyyntö](https://opendata.fmi.fi/meta?observableProperty=forecast&param=Temperature,WindSpeedMS,Humidity,RadiationGlobal,FeelsLike)
palautti neljä määritelmää viidestä: `FeelsLike` puuttui, kuten myös aiemmassa
`weather-wind.md`-selvityksessä marraskuussa 2026. Nyt testattu todellinen
ennustevastaus kuitenkin sisältää arvot. Ennustemetatiedossa `Temperature` on
°C, `WindSpeedMS` m/s ja keskiarvon jakso `PT1H`, `Humidity` % ja
`RadiationGlobal` W/m²; kahdelle viimeksi mainitulle eikä `Temperature`-kentälle
kyseinen metatieto ilmoita keskiarvoistusjaksoa. Sanasto ei yksin todista
kaikkien kenttien saatavuutta tietyssä tuottajassa.

[Havaintometatietopyyntö](https://opendata.fmi.fi/meta?observableProperty=observation&param=t2m,ws_10min,rh,FeelsLike)
palautti kolme määritelmää neljästä: `FeelsLike` puuttui myös siitä.
`t2m` on °C ja `rh` %, kummankin keskiarvon jakso `PT1M`;
`ws_10min` on m/s ja jakso `PT10M`. Nämä eivät määrittele `FeelsLike`-kentän
yksikköä tai sen laskennan ajallista jaksoa. Älä oleta näiden syötteiden
riittävän FMI:n arvon toisintamiseen. Puuttuva määritelmä ei todista
kentän puuttumista; numeerinen arvo ei puolestaan todista sen yksikköä,
menetelmää tai yleistä tukea. Asia kannattaa varmistaa FMI:n avoimen datan
tuesta ennen kuin kenttään perustetaan pysyvä sopimus.

FMI:n [SmartMet TimeSeries -laajennuksen dokumentaatio](https://github.com/fmidev/smartmet-plugin-timeseries/blob/master/docs/Using-the-Timeseries-API.md#computed-parameters)
kuvaa `FeelsLike`-nimen `ApparentTemperature`-suureen aliasnimeksi ja
jälkimmäisen lämpötilasta, suhteellisesta kosteudesta ja tuulen nopeudesta
lasketuksi. Tämä on laajennuksen dokumentaatio, ei vahvistus julkisen
WFS-asennuksen toteutuksesta tai yksiköstä. Yllä olevat erilliset WFS-kokeet
osoittavat, että nimenomaan `FeelsLike` palautui molemmissa kyselyissä;
`ApparentTemperature`-aliasnimeä ei testattu WFS:ssä. Saatavilla olevista
tiedoista ei voi päätellä, käyttääkö WFS samaa laskentapolkua.

## Paikallissää ja menetelmä

FMI:n [verkkopalvelun tuotekuvauksen](https://www.ilmatieteenlaitos.fi/saapalvelut-verkossa)
mukaan paikallissään ennusteen ”Sää tuntuu kuin” huomioi tuulen, kosteuden
ja auringonpaisteen. Samalla sivulla kerrotaan ennusteen perustuvan useampaan
malliin ja jatkojalostukseen: verkkosivun tuote ei siis yksin osoita
HARMONIE-WFS-kentän samaa alkuperää tai kaavaa. Verkkosivua ei käytetä
datalähteenä eikä sitä kaavita.

FMI:n [pakkasen purevuuden ohje](https://www.ilmatieteenlaitos.fi/tietoa-pakkasen-purevuudesta)
erottaa lämpötilasta ja tuulen nopeudesta lasketun taulukon, josta kosteus ja
säteily on jätetty pois, paikallissään tuntuu kuin -lukemasta. Taulukkoa ei
voi sellaisenaan todeta avoimen datan `FeelsLike`-kentän kaavaksi.
Tarkkaa yhtälöä, soveltamisrajoja tai havaintokentän menetelmää ei näistä
lähteistä varmistettu; ei pidä väittää omaa arviota FMI:n identtiseksi arvoksi.
