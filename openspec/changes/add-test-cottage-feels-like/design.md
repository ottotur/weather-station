# Design

## Context

`internal/fmi/client.go` hakee HARMONIOsta nyt kolme tuulikenttää. Edited tuottaa ilman lämpötilan, säätilan ja tuntisateen myös silloin, kun sen tuuli on piilotettu. [FMI-selvityksessä](../../../docs/feasibility/fmi-feels-like.md) HARMONIE palautti `FeelsLike`-arvoja Helsingille, mutta ennusteen metatiedosta ei saatu yksikköä eikä laskentamenetelmää. Rankin havaintonäyte ja FMI:n verkkopalvelun tuotekuvaus eivät määrittele ennustekenttää.

## Goals / Non-Goals

**Goals:** Kuljeta lähteen oma arvo samassa HARMONIE-vastauksessa kuin tuuli ja säilytä sen yhteys malliaikaan, välimuistiin ja lähdetilaan.

**Non-Goals:** Erillinen haku, ennusteiden yhdistäminen laskennassa tai muutos sääpalvelun hakuikkunaan ja päivitystiheyteen.

## Decisions

1. **Varmista lähdesopimus ennen koodimuutosta.** FMI:n vastauksen on katettava tuki juuri HARMONIEn `multipointcoverage`-kyselyssä, suureen määritelmä ja yksikkö, menetelmä tai viite, syötteet, ajallinen tulkinta, mahdollinen säteilyn osuus sekä puuttuvat syötteet ja arvot. Tarkista rajatusta testipisteen näytteestä kentän metatietoviite, aikaleima ja yhteensopivuus nykyisten tuulikenttien kanssa. Kirjaa lähteet ja käyttäjän hyväksymä tulkinta. Jos sopimus jää epäselväksi tai näyte on ristiriidassa sen kanssa, pysäytä työ lähdevalintaan; älä ota käyttöön omaa kaavaa, toista lähdettä tai automaattista varahakua.
2. **Valinnainen kenttä nykyiseen HARMONIE-hakuun.** Laajenna `CottageSourceForecast`-pyyntöä sekä `internal/fmi/weather.go`:n nimi- ja viitetarkistusta vahvistetun sopimuksen mukaan. Säilytä kaikki kolme tuulisaraketta pakollisina ja HARMONIEn tuuleen perustuva julkaisukynnys. Tulkkaa puuttuva tai epäkelpo yksittäinen arvo puuttuvaksi; nolla ja kelvolliset negatiiviset arvot säilyvät. Varmista yksikkö metatietosopimuksesta ilman ajonaikaista metatietohakua.
3. **Lisää tieto HARMONIEn nykyiseen tietopolkuun.** Kuljeta valinnainen arvo `weather.Point`-mallissa, kopioi se palvelun tilannekuvassa ja tarkista se välimuistia luettaessa muiden sääarvojen tapaan. Julkaise lisäkentät vain HARMONIE-osiossa `internal/httpapi/weather.go`:ssa nykyisen lähdetilan ja tulevan aikaikkunan sisällä. Pidä uuden suureen yksikkö erillään vanhojen säävälimuistien yhteisestä yksikkösopimuksesta; kentän puuttuminen vanhasta talletuksesta tarkoittaa puuttuvaa arvoa.
4. **Erota tuulivalinta tuntirivien lähteistä.** `CottageWeather.svelte` muodostaa nyt rivit Editedistä ja valitun tuulen lähteistä. Ota kelvollisen `FeelsLike`-arvon HARMONIE-piste mukaan UTC-aikaleimalla myös silloin, kun HARMONIEn tuuli on piilotettu. Älä lisää rivejä piilotetun tuulen vuoksi. Esitä arvo omassa sarakkeessa lämpötilan rinnalla ja käytä selaimen palvelinaikaan perustuvaa kelloa kattavuuden ajantasaisuuteen, myös paikallisen yhteyskatkon aikana.

## Risks / Trade-offs

- Kenttä voi toimia yksittäisessä pyynnössä ilman dokumentoitua tukea → pelkkä numeerinen näytearvo ei avaa toteutusta.
- Lisäparametri voi aiheuttaa koko HARMONIE-pyynnön hylkäämisen → varmista yhteishaku rajatusti ennen käyttöönottoa; tuotannossa säilytä viimeinen kelvollinen ennuste ja raportoi hakuhäiriö normaalisti.

## Migration Plan

Julkaise palvelin ja selain yhdessä. Vanha HARMONIE-välimuisti säilyttää tuulen alkuperäisine lähdeaikoineen; ”Tuntuu kuin” jää puuttuvaksi, kunnes lähde palauttaa arvon. Päivitetty selain hyväksyy myös vanhan version 2 vastauksen. Paluu aiempaan versioon poistaa valinnaisen suureen näytöstä ja palauttaa aiemman HARMONIE-pyynnön.
