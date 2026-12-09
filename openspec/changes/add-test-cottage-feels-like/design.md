# Design

## Context

`internal/fmi/client.go` hakee Editedistä ilman lämpötilan, säätilan, tuntisateen ja tuulen sekä HARMONIEsta kolme tuulikenttää vertailuun. [Aiempi FMI-selvitys](../../../docs/feasibility/fmi-feels-like.md) osoitti `FeelsLike`-arvon palautuvan HARMONIEn Helsingin-näytteessä ja Rankin havaintonäytteessä. Kumpikaan ei vahvista kentän saatavuutta, yksikköä tai laskentamenetelmää Editedissä.

## Goals / Non-Goals

**Goals:** Kuljeta lähteen oma arvo samassa Edited-vastauksessa kuin ilman lämpötila ja säilytä sen yhteys malliaikaan, välimuistiin ja lähdetilaan.

**Non-Goals:** Erillinen haku, ennusteiden yhdistäminen laskennassa tai muutos sääpalvelun hakuikkunaan ja päivitystiheyteen.

## Decisions

1. **Varmista lähdesopimus ennen koodimuutosta.** FMI:n vastauksen on katettava tuki juuri kyselyssä `fmi::forecast::edited::weather::scandinavia::point::multipointcoverage`, suureen määritelmä ja yksikkö, menetelmä tai viite, syötteet, ajallinen tulkinta, mahdollinen säteilyn osuus sekä puuttuvat syötteet ja arvot. Tarkista rajatusta testipisteen Edited-näytteestä kentän metatietoviite, aikaleima ja yhteensopivuus nykyisten Edited-kenttien kanssa. Kirjaa lähteet ja käyttäjän hyväksymä tulkinta. Jos sopimus jää epäselväksi tai näyte on ristiriidassa sen kanssa, pysäytä työ ja pyydä käyttäjältä uusi päätös. HARMONIEa tai omaa laskentaa ei käytetä automaattisena varalähteenä.
2. **Valinnainen kenttä nykyiseen Edited-hakuun.** Laajenna `CottageSourceForecast`-pyyntöä sekä `internal/fmi/weather.go`:n nimi- ja viitetarkistusta vahvistetun sopimuksen mukaan. Säilytä Editedin nykyinen julkaisukynnys: vähintään yksi kelvollinen tuleva lämpötila- tai tuuliarvo. Tulkkaa puuttuva tai epäkelpo yksittäinen arvo puuttuvaksi; nolla ja kelvolliset negatiiviset arvot säilyvät. Varmista yksikkö metatietosopimuksesta ilman ajonaikaista metatietohakua.
3. **Lisää tieto Editedin nykyiseen tietopolkuun.** Kuljeta valinnainen arvo `weather.Point`-mallissa, kopioi se palvelun tilannekuvassa ja tarkista se välimuistia luettaessa muiden sääarvojen tapaan. Jos kenttä lisätään yhteiseen malliin, huomioi myös HARMONIE-välimuistin `clearNonWind`-suodatus. Julkaise lisäkentät vain Edited-osiossa `internal/httpapi/weather.go`:ssa nykyisen lähdetilan ja tulevan aikaikkunan sisällä. Pidä uuden suureen yksikkö erillään vanhojen säävälimuistien yhteisestä yksikkösopimuksesta.
4. **Käytä nykyisiä tuntirivejä.** `CottageWeather.svelte` ottaa Edited-pisteet mukaan UTC-aikaleiman perusteella kaikilla tuulivalinnoilla. Lue `FeelsLike` samasta Edited-pisteestä kuin lämpötila ja esitä se omassa sarakkeessaan. Käytä selaimen palvelinaikaan perustuvaa kelloa kattavuuden ajantasaisuuteen, myös paikallisen yhteyskatkon aikana.

## Risks / Trade-offs

- Kenttä voi toimia yksittäisessä pyynnössä ilman dokumentoitua tukea → pelkkä numeerinen näytearvo ei avaa toteutusta.
- Lisäparametri voi aiheuttaa koko Edited-pyynnön hylkäämisen → varmista yhteishaku rajatusti ennen käyttöönottoa; tuotannossa säilytä viimeinen kelvollinen Edited-ennuste ja raportoi hakuhäiriö normaalisti.

## Migration Plan

Julkaise palvelin ja selain yhdessä. Vanha Edited-välimuisti säilyttää aiemmat arvot alkuperäisine lähdeaikoineen; ”Tuntuu kuin” jää puuttuvaksi, kunnes Edited palauttaa arvon. Päivitetty selain hyväksyy myös vanhan version 2 vastauksen. Paluu aiempaan versioon poistaa valinnaisen suureen näytöstä ja palauttaa aiemman Edited-pyynnön.
