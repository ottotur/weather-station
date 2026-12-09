# Design

## Context

Edited ja HARMONIE julkaistaan jo erillisinä lähteinä, ja selaimen valinta koskee vain tuulta. [Edited-muutoksen delta](../use-edited-cottage-forecast/specs/cottage-weather-forecast/spec.md) on kahden lähteen toteutuksen lähtökohta, vaikka pääspesifikaatio kuvaa vielä yhtä lähdettä. Tuntisateen [hakuvaatimus](specs/cottage-weather-forecast/spec.md) rakentuu sen päälle. Synkronoi tai arkistoi Edited-delta ennen tuntisadedeltan synkronointia, jotta kuuden kentän pyyntö jää voimaan.

## Goals / Non-Goals

**Goals:** Kuljeta sadearvo saman Edited-vastauksen ja välimuistin kautta nykyiseen JSON-rajapintaan ja tuntitaulukkoon. Pidä sateen näyttöikkuna ajantasaisena myös vastausten välillä.

**Non-Goals:** Erillinen sadehaku, sateen täydentäminen HARMONIEsta, uusi tilamalli tai vuorokausisumman laskenta.

## Decisions

1. **Valinnainen kenttä nykyiseen Edited-hakuun.** Lisää `Precipitation1h` `internal/fmi`-paketin Edited-parametreihin ja sallittuihin kenttiin. Hyödynnä nykyistä nimettyjen kenttäviitteiden ja XML-rakenteen validointia. Hyväksy sadearvoksi vain äärellinen, vähintään nollan suuruinen luku; puuttuva sarake tai yksittäinen epäkelpo arvo tarkoittaa puuttuvaa sadetta. Ristiriitainen kenttäviite tai rikkinäinen vastaus käsitellään nykyisen lähdevirhesäännön mukaan. Säilytä aika- ja rivivalidointi myös ohitettaville riveille. Ohita Editedissä kokonaan `NaN`-arvoista koostuva lähderivi vasta validoinnin jälkeen. Sade ei yksin tee vastauksesta julkaistavaa. Sama haku sitoo sateen muihin Edited-arvoihin ja niiden lähdetilaan.
2. **Tunnin rajat UTC:ssa.** Nykyinen Edited-XML sisältää sarjan `phenomenonTime`-välin sekä rivikohtaiset ajanhetket ja arvot, mutta tuettu rakenne ei ilmaise yksittäisen sadekertymän kestoa. Tulkitaan kelvollinen tasatunnille päättyvä `Precipitation1h` sovituksi täydeksi tunniksi `t − 1 h … t`. Tasatunnista poikkeava sadearvo ei kelpaa tähän tuntisarjaan. Sarjan rajaa tai edellisen rivin puuttumista ei käytetä jakson pituutena: muuten ensimmäinen rivi tai aukon jälkeinen täysi tunti voisi kadota. Tasatunnille päättyvää vajaata jaksoa ei voi tässä rakenteessa erottaa täydestä tunnista. Jos näytteessä ilmenee erillinen kestotieto tai ristiriita sovitun tulkinnan kanssa, dokumentoi havainto ja päivitä määritys ennen sen käyttämistä.
3. **Lisäävä välimuisti- ja API-muutos.** Välitä valinnainen sadearvo `internal/weather`-paketin mallin ja kopioinnin kautta Edited-välimuistiin alkuperäisellä aikaleimalla. Rajaa sade joka API-vastauksessa ehdolla `t − 1 h ≥ serverTime.Truncate(1 h)` ja `t ≤ serverTime + 48 h`. Kuluva tunti pysyy näkyvissä päättymiseensä asti; sen sadearvo kuvaa koko tuntia. Päättynyt tunti poistuu ilman uutta FMI-hakua eikä näytön liikkuva raja muuta välimuistia. Ehdon ulkopuolella sade on `null`, vaikka lämpötila tai tuuli näkyisi. Lisää vain Editediin `points[].precipitation` (luku tai `null`), `units.precipitation: "mm"` ja `coverage.precipitation` (viimeinen hyväksytty päättymisaika tai `null`). Versiota 2 ei tarvitse vaihtaa, koska nykyisten kenttien merkitys ja HARMONIEn vastaus säilyvät. Käytä yhteisiä aukkorivejä puutteiden näyttämiseen.
4. **Tuntiväli ja liikkuva ikkuna selaimessa.** Käytä `web/src/CottageWeather.svelte`-näkymässä nykyistä UTC-rivikohdistusta ja palvelinajasta etenevää selaimen kelloa. Säilytä kuluvan tunnin sadearvo tunnin loppuun ja poista se ja sen vaikutus kattavuuteen tunnin päättyessä, myös paikallisen rajapintayhteyden katkettua. Johda kattavuus jäljellä olevista näytettävistä Editedin sadearvoista, jotta viimeisen tunnin umpeutuminen näkyy ilman uutta vastausta. Pidä lämpötila- ja tuulisolut nykyisellä aikarajauksella. Muunna kertymävälin molemmat UTC-rajat Suomen aikaan; näytä päivämäärän tai UTC-siirtymän vaihtuminen. Näytä sade ja sen kattavuus tuulivalinnasta riippumatta.

## Risks / Trade-offs

- **Piilevää vajaata jaksoa ei voida poissulkea.** Tallenna rajattu Edited-sadenäyte ja tarkista sen aikaleimat hakuikkunan reunoilla sekä lähituntien ja pidemmän ennusteen rajalla. Kestomerkinnän puuttuminen kirjataan aineiston rajoitteeksi, ei varmistukseksi jokaisen jakson kestosta.
- **Kellonsiirto voi toistaa tai ohittaa paikallisen kellonajan.** Laske aina ensin 60 minuuttia UTC:ssa ja muunna sen jälkeen kumpikin pää samaan paikalliseen aikavyöhykkeeseen.

## Migration Plan

Nykyinen Edited-välimuisti pysyy luettavana; puuttuva sadekenttä tulkitaan puuttuvaksi arvoksi. Takaisin siirryttäessä aiempi versio voi sivuuttaa uuden kentän. Palvelin ja selain voidaan julkaista yhdessä; päivitetty selain käsittelee myös vanhemman vastauksen ilman sadekenttää.
