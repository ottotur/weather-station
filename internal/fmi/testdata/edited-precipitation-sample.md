# Edited-sadenäyte

- Haettu UTC 2026-12-08T15:00:36Z (vastauksen `timeStamp`).
- Tarkka GET-pyyntö:
  `https://opendata.fmi.fi/wfs?service=WFS&version=2.0.0&request=GetFeature&storedquery_id=fmi%3a%3aforecast%3a%3aedited%3a%3aweather%3a%3ascandinavia%3a%3apoint%3a%3amultipointcoverage&latlon=60.434318%2c26.687825&parameters=Temperature%2cWeatherSymbol3%2cWindSpeedMS%2cWindDirection%2cHourlyMaximumGust%2cPrecipitation1h&timestep=60&starttime=2026-12-08T15%3a00%3a00Z&endtime=2026-12-10T15%3a00%3a00Z`
- Koko rajattu vastaus: `edited-precipitation-sample.xml`.
- Sadekentän viite: `https://opendata.fmi.fi/meta?observableProperty=forecast&param=Precipitation1h&language=eng`.
- Sarjan ja pyyntöikkunan rajat ovat 2026-12-08T15:00:00Z ja
  2026-12-10T15:00:00Z. Kaikki 49 rivin ajat ovat tasatunteja tunnin
  välein, myös ikkunan molemmilla reunoilla ja koko välialueella.
- Kaikki 49 sadearvoa ovat äärellisiä: 47 nollaa ja kaksi positiivista
  arvoa, 0.065 ja 0.07.
- Vastauksessa ei ole rivikohtaista kertymän kestoa eikä merkintää
  lähituntien ja pidemmän ennusteen osien rajasta. Tasatunnit jatkuvat
  koko aineistossa, mutta aineisto ei osoita yksittäisen kertymän kestoa.
  Havainto ei ole ristiriidassa sovitun tunnin lopun tulkinnan kanssa.
