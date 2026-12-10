# Design

## Context

Katso [proposal.md](proposal.md). `cmd/weather-station/config.go` lukee
käynnistysasetukset ympäristöstä. `main.go` välittää nykyisen mökkipisteen
käynnistyksessä molemmille ennustelähteille, välimuistille ja rajapinnalle.
Aallokolle tarvitaan oma lähde, tilatieto ja välimuisti. Esiselvityksen
pistevastaus oli XML-muotoinen WAM-aikasarja; FMI:n kenttämetatieto ilmoittaa
aallonkorkeudelle metrit ja suunnalle asteet.

## Goals / Non-Goals

- Säilyttää nykyinen käynnistystapa, antaa kummallekin ennusteelle oma
  konfiguroitava piste ja pitää kolmella tietokokonaisuudella (mökkisää,
  vedenkorkeus ja aallokko) riippumattomat päivitykset.
- Hyödyntää nykyisiä WFS- ja välimuistikäytäntöjä ilman yleistä
  ennustemoottoria tai uutta asetusten muokkausnäkymää.

## Decisions

### Asetukset luetaan kerran palvelimen käynnistyksessä

Valinnainen `WEATHER_LOCATIONS_FILE` osoittaa yhteen JSON-tiedostoon. Valitaan
JSON, jotta erillistä jäsennysriippuvuutta ei tarvita; erilliset
koordinaattiympäristömuuttujat hajauttaisivat pisteiden asetukset. Tiedostossa
on valinnaiset `cottage`- ja `offshore`-kohteet, joissa on `name`, `latitude`
ja `longitude`. Määritetyn kohteen nimi ei saa olla tyhjä, ja koordinaattien
on oltava äärellisiä lukuja alueilla −90…90 ja −180…180. Puuttuva tai `null`
koordinaatti ei ole kelvollinen nolla. Hylätään virheellinen rakenne ja
tuntemattomat kentät, jotta kirjoitusvirhe ei vaihda sijaintia huomaamatta.

Ilman polkua tai `cottage`-kohdetta käytetään nykyistä mökin oletuspistettä.
Ilman `offshore`-kohdetta WAM-hakuja ei aloiteta. Erikseen annetun tiedoston
lukuvirhe tai kelpaamaton sisältö pysäyttää käynnistyksen selkeällä virheellä.
Muut `WEATHER_*`-asetukset säilyvät ennallaan. Kehityskäyttöön dokumentoidaan
esimerkkitiedosto nykyisillä testipisteillä. Pisteiden vaihtaminen vaatii
palvelimen uudelleenkäynnistyksen.

### WAM on itsenäinen lähde

Käytetään FMI:n `fmi::forecast::wam::point::multipointcoverage`-pistekyselyä
ja pyydetään vain `SigWaveHeight,WaveDirection`, tuntiaskeleella kuluvan
UTC-tunnin alusta enintään 48 tuntia eteenpäin. Selainsivun avaaminen ei
käynnistä hakua. Käynnistyshaku ja tunnin ajastus hyödyntävät nykyistä
ennustelähteiden mallia; kesken olevan haun päälle osuva vuoro ohitetaan.

Hyödynnetään `internal/fmi`-paketin XML-jäsennyksen tarkistuksia, mutta
pidetään WAMin kentät ja koordinaattiviitteet erillään mökkisään
lähdesopimuksesta. Esiselvityksessä WAM käytti EPSG:4258-koordinaattiviitteitä.
Tarkistetaan palautettu piste ja aikasarjan sijainti pyydettyä pistettä vasten:
alle metrin pyöristysero hyväksytään nykyisen mökkisään käytännön mukaisesti.
Tuntematon koordinaattiviite, väärä sijainti, ristiriitainen kenttäviite tai
moniselitteinen aika hylkää vastauksen. Kenttien merkitys ja yksikkö
varmistetaan dokumentaatiosta ja tallennetusta näytteestä ilman ajonaikaisia
metatietohakuja.

Lähteen käyttämä aikaleima on ennusteen voimassaoloaika. Puuttuva, ei-äärellinen
tai kelpoisuusalueen ulkopuolinen yksittäinen arvo jää puuttuvaksi
(aallonkorkeus ≥ 0 m, tulosuunta 0…360°; 360° on pohjoinen kuten 0°).
Vastaus ilman yhtään kelvollista arvoa näytettävällä aikavälillä ilmoitetaan
epäonnistuneeksi päivitykseksi. Tarkistetaan aikaväli uudelleen haun päätyttyä,
jotta viivästynyt vastaus ei korvaa käyttökelpoista ennustetta menneillä riveillä.

### Ennusteen ikä, hakutila ja välimuisti

Arvioidaan malliajon ikää `analysisTime`-viiteajasta. Yli 12 tunnin ikäinen
ajo on vanhentunut. Raja vastaa kahden kuuden tunnin jakson ikää FMI:n
kuvaamalla neljän päivittäisen ajon rytmillä. Hakuaika ja `resultTime`
säilytetään erillään viiteajasta, eikä uudelleenhaku nuorenna malliajoa.
Viimeisimmän valmistuneen hakuyrityksen virhe ilmoitetaan heti, myös kun
viimeinen kelvollinen ennuste on yhä tuore.

Tallennetaan WAMille oma pysyvä välimuisti ja julkaistaan päivitys vasta
tarkistuksen ja onnistuneen tallennuksen jälkeen. Uudelleenkäynnistyksessä
hyväksytään vain samalle pyydetylle pisteelle tallennettu WAM-ennuste; pisteen
nimen muutos yksin ei mitätöi välimuistia. Nykyiset mökkisään välimuistit
pysyvät yhteensopivina, jos koordinaatit eivät muutu. Tallennuksessa
hyödynnetään nykyisiä atomisen korvauksen käytäntöjä.

### Paikallinen rajapinta ja näkymä

Oma `GET /api/weather/offshore` pitää WAM-tilan erillään mökkisään
rajapintaversiosta. Vastaus kertoo palvelinajan, asetetun pisteen tai sen
puuttumisen, lähteen, alkuperäiset lähdeajat, hakutilan ja ennusteen tuoreuden.
Tuntiriveillä käytetään UTC-aikaleimaa, metrejä ja tulosuuntaa asteina;
puuttuvat suureet ovat `null`. Kummallekin suureelle ilmoitetaan viimeinen
kelvollinen aika tai sen puuttuminen.

Näkymä näyttää kuluvan tunnin tasatunnin arvot ja avattavan tuntitaulukon
Suomen ajassa. Ikkuna alkaa kuluvan tunnin alusta ja päättyy nykyhetkeen
lisättyyn 48 tuntiin. UTC erottaa myös syksyn toistuvan paikallistunnin;
näkymä näyttää silloin UTC-siirtymän. Palvelinaikaan perustuva selainkello
poistaa päättyneet tunnit myös yhteyskatkossa. Jos paikallinen rajapinta ei
vastaa, näkyvä ennuste voi säilyä ikkunansa rajoissa, mutta yhteyshäiriö
merkitään erikseen. Tulosuunta säilyy lukuna nuolen myöhempää piirtämistä varten.

## Risks / Trade-offs

- Koordinaattitarkistus vahvistaa palautetun sijainnin, ei mallin
  edustavuutta saaristossa. Näkymä nimeää pisteen ja esittää arvot ennusteena.
- Yhden hakuikkunan esiselvitys ei osoita jatkuvaa saatavuutta tai
  puuttuvien arvojen kaikkia esitystapoja. Toteutuksen ensimmäinen askel on
  tallentaa uusi rajattu FMI-vastaus alkuperäisin tavuin ja dokumentoida sen
  hakuhetki. Häiriötilat varmennetaan erikseen järjestetyillä testivastauksilla.

## Migration Plan

Nykyinen käynnistys toimii ilman uutta tiedostoa. Kun aallokko halutaan
käyttöön, asetetaan molemmat pisteet tarvittaessa samaan tiedostoon, annetaan
sen polku ja käynnistetään palvelin uudelleen. Palattaessa vanhaan versioon
mökkiennuste palaa sen aikaisempaan oletuspisteeseen, ja vanha versio ohittaa
WAM-välimuistin.
