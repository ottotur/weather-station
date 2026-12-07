# Design

## Context

Katso motivaatio `proposal.md`:stä ja lähdenäyttö `docs/feasibility/weather-wind.md`:stä. Nykyinen Go-palvelin hakee ja välimuistittaa vedenkorkeustiedot keskitetysti; `internal/httpapi/api.go` tarjoaa erillisen Haminan JSON-rajapinnan ja `web/src/App.svelte` näyttää sen. Säänäyte on multipointcoverage-XML, ei vedenkorkeuden timevaluepair. Pääspesifikaatioita ei vielä ole; aktiivisen vedenkorkeusmuutoksen sopimusta ei muuteta.

## Goals / Non-Goals

**Goals:** Erottaa sääennusteen elinkaari vedenkorkeudesta, mallintaa kenttäkohtaiset aukot ja ylläpitää näytettävää kattavuutta ajan kuluessa. Mahdollistaa lähteestä riippumattomat deterministiset testit.

**Non-Goals:** Yleiskäyttöinen sääaineistokehys, uusien sijaintien valinta, havaintoihin perustuva vertailu, VM- tai Raspberry Pi -hyväksyntä ja käyttöönotto.

## Decisions

1. **Rajattu FMI-haku.** Käytetään `fmi::forecast::harmonie::surface::point::multipointcoverage`-kyselyä, `latlon=60.434318,26.687825`, neljää speksissä nimettyä parametria ja `timestep=60`. Aloitus on hakua edeltävä tai sama UTC-tasatunti, loppu enintään 48 h myöhemmin; palvelurajapinta suodattaa pisteet kulloisenkin nykyhetken mukaan. Ei oleteta 50 h oletusikkunaa eikä dokumentoimattomia parametreja. Vaihtoehtoinen lisälähde tai pisteen vaihto hylätään, koska niitä ei ole hyväksytty.
2. **Tarkistus ja puutteet.** Luetaan XML:n nimetyt kentät ja aikakoordinaatit, ei oleteta järjestystä. Tarkistetaan palautettu sijainti ja koordinaatisto; sallitaan selvityksen mukainen alle metrin pyöristysero, mutta poikkeavaa pistettä ei hyväksytä hiljaa. Tarkistetaan kenttien dokumentoidut yksiköt ja aikaviitteet. Tunnetut nil/NaN ja epäkelvot arvot käsitellään puuttuvina; tuntematon rakenteellinen koodaus, kenttä tai yksikkö aiheuttaa turvallisen hylkäyksen. Puuttuvan XML-esitystä ja mallin tyynikoodia ei ole varmennettu, joten ei väitetä synteettisen testin todistavan lähteen koodausta. Vaihtoehto nollatäyttö tai interpolointi peittäisi puutteet.
3. **Yksi riippumaton tilakuva.** Ehdotetaan omaa `GET /api/weather/cottage` -rajapintaa, johon kuuluu palvelinaika, pyydetty/palautettu sijainti, neljän kentän yksiköt, lähdeajat, tulosaika, hakuaika, tilat ja tuntirivit nullable-arvoineen. Kenttäkohtainen viimeinen näytetty äärellinen aika on `null`, ellei tulevaa arvoa ole. Aikaväleihin jäävät tunnit voidaan esittää null-riveinä, mutta niitä ei väitetä lähteen palauttamaksi dataksi. Ei muuteta Haminan sopimusta. JSON ei sisällä ei-äärellisiä numeroita.
4. **Tuoreus ja häiriö eri akselit.** Aikaleimoja arvioidaan jokaisella rajapintapyynnöllä, myös välimuistista. `analysisTime` yli 12 h → vanhentunut; tasan 12 h → tuore. Onnistunut haku samaan ajoon ei nuorenna sitä. Häiriö näytetään viimeisen epäonnistuneen yrityksen yhteydessä heti ja viimeistään, kun onnistumisesta on kulunut ≥ 2 h; ilman onnistumista aika lasketaan prosessin käynnistymisestä. Rajan ylitys ilmaistaan myös, jos ajastus pysähtyy. Aikaleima tulevaisuudessa on virheellinen, ei tuoreuskeino. Rajat ovat selvityksen ehdotuksia ja tämän suunnitelman katselmointiin tuotuja valintoja.
5. **Välimuisti ja eristys.** Oma pysyvä tiedosto ja riippumaton haku, lukitus ja tila; hyödynnetään nykyisen välimuistin atomisen tallennuksen ja hakemistosynkronoinnin mallia. Julkaistaan vasta tarkistuksen ja onnistuneen tallennuksen jälkeen. Jos korvauksen jälkeinen hakemistosynkronointi epäonnistuu, ilmoitetaan pysyvyyden epävarmuus, pidetään vanha muistikuva ja tunnustetaan, että levyltä voi uudelleenkäynnistyksessä löytyä uusi tiedosto. Vedenkorkeuden toiminta ei ole säähaun onnistumisen varassa.
6. **Esitys.** Lisätään erillinen mobiilissa luettava tuntitaulukko nykyisen näkymän rinnalle, kullekin suureelle viimeinen näytettävä aika sekä ilmeiset puuttumis-, vanhentumis- ja katkotilat. Tunnit muunnetaan UTC:stä Europe/Helsinki-aikaan UTC-siirtymineen. Numeraalinen 0° näytetään lähdearvona ilman varmennettua tyynitulkintaa; 180° voidaan merkitä etelästä. FMI ja aineiston nimi sekä CC BY 4.0 -linkki näkyvät. Kaavio ei ole hyväksymisen edellytys.

### Hyväksytyt XML-tulkinnan tarkennukset

Käyttäjä hyväksyi seuraavat sovelluksen rajaukset; ne eivät ole FMI:n
tuotantotakuita. Lähdenäyttö ja testimatriisi ovat
`docs/feasibility/weather-wind-xml-schema.md`:ssä.

- **Yksiköt:** kenttäkohtaiset tunnetut FMI-metatietoviitteet yhdistetään
  dokumentoituihin yksiköihin ilman ajonaikaista verkkohakua. URL:n
  kyselyparametrien järjestys saa vaihdella; ristiriitainen tai tuntematon
  viite tai yksikkö hylätään. Inline-yksikköä ei ohiteta huomaamatta.
- **Malliaika ja aikaviitteet:** hyväksytään näytteen kaltainen yksiselitteinen
  malliaikaparametri; moniselitteinen hylätään. `gml:id`-nimeämistä ei yksin
  pidetä FMI:n pysyvänä sopimuksena. Tuetaan saman dokumentin yksiselitteisiä
  oikeantyyppisiä `#id`-aikaviitteitä; ulkoiset, puuttuvat ja moniselitteiset
  viitteet hylätään ilman verkkohakua.
- **Arvot ja sijainti:** negatiivinen keskituuli tai puuska ja
  `WindDirection`-arvot alueen 0–360° ulkopuolella ovat kenttäkohtaisesti
  puuttuvia. Palautetun pisteen etäisyys pyydetystä lasketaan metreissä ja
  sen on oltava ehdottomasti alle yhden metrin; tarkka algoritmi ja
  rajatestit dokumentoidaan toteutuksessa.
- **Kattavuussääntö:** näytteen `Linear` hyväksytään; puuttuva
  `coverageFunction` hylätään toistaiseksi, vaikka skeema sallii sen.
  Myös tuntemattomat säännöt hylätään.

## Risks / Trade-offs

- [Julkaisurytmi on lähteissä ristiriitainen] → 60 min haku ja 12 h ikäraja ovat sovelluksen valintoja, eivät lähteen SLA.
- [Yksi näyte ei takaa kattavuutta tai puuttuvan arvon koodausta] → näytetään kenttäkohtainen todellinen kattavuus, turvallinen hylkäys ja offline-synteettiset reunatestit.
- [Vanhentunut ennuste voi johtaa harhaan] → se merkitään näkyvästi vanhaksi ja menneitä rivejä ei näytetä tulevina; ei luvata jatkuvaa saatavuutta.
- [Testipiste ei todista lopullisen mökin edustavuutta] → piste ja testiluonne näkyvät; ei automaattista lähimmän pisteen vaihtoa.

## Migration Plan

Myöhemmin lisätään erillinen säävälimuisti ja rajapinta ilman muutoksia vedenkorkeusrajapintaan; puuttuva säävälimuisti on normaali alkutila. Palautuksessa poistetaan säätoimintoa sisältävä julkaisu käytöstä ja palataan aiempaan sovellusversioon; vedenkorkeuden välimuistia ei muuteta. Käyttöönottopaikka ja ajankohta ratkaistaan erikseen.
