# Sää- ja tuuliennusteen MultiPointCoverage-XML

Selvitys 18.11.2026 tehtävään 1.1. Rajaus on testimökkipisteen neljä
ennustesuuretta, ei yleinen GML-parseri. [Muuttamaton mökkivastaus](evidence/weather-wind/cottage.xml)
on haettu kuudella suureella; [manifestissa](evidence/weather-wind/manifest.md)
ovat pyyntö, hakuaika ja SHA-256. [Sääselvitys](weather-wind.md) kuvaa
aineiston merkityksen; [vedenkorkeuden vastaava selvitys](water-level-xml-schema.md)
on vertailukohta, ei tämän eri XML-muodon parserisopimus.

**Lukumerkinnät:** **Näyte** tarkoittaa vain tallennetusta XML:stä havaittua;
**skeema** tarkoittaa mainitun ensisijaisen XSD:n määritelmää tai sen
dokumentaatiota; **sovellus** tarkoittaa suunnitellun, vielä toteuttamattoman
parserin rajausta, ei väitettä jo toimivasta koodista. Käyttäjän hyväksymät
tarkennukset on kirjattu myös muutoksen designiin ja spesifikaatioon.
XSD:n sallima ei takaa FMI:n tuottavan muotoa eikä yksin todista
profiilin tai Schematronin hyväksyntää. Täyttä XSD-validointia ei tehty.

## Rakenne ja yhdistäminen

**Näyte:** nimiavaruuksien URI:t, eivät etuliitteiden kirjoitusasut, ovat
merkitseviä. Rakenne on:

```text
wfs:FeatureCollection / wfs:member / omso:GridSeriesObservation
  om:phenomenonTime / gml:TimePeriod
  om:resultTime / gml:TimeInstant
  om:parameter / om:NamedValue / om:value / gml:TimeInstant
  om:featureOfInterest / sams:SF_SpatialSamplingFeature / sams:shape / gml:MultiPoint
  om:result / gmlcov:MultiPointCoverage
    gml:domainSet / gmlcov:SimpleMultiPoint / gmlcov:positions
    gml:rangeSet / gml:DataBlock / gml:doubleOrNilReasonTupleList
    gml:coverageFunction / gml:CoverageMappingRule / gml:ruleDefinition = Linear
    gmlcov:rangeType / swe:DataRecord / swe:field[@name]
```

Yksi jäsen sisältää 49 paikka–aika-kolmikkoa ja 49 kuuden arvon monikkoa.
Teksti on välilyöntieroteltu: XML-rivinvaihto tai sisennys ei ole monikon
raja. `positions`-listan jokaista kolmea arvoa vastaa järjestyksessä
arvolistan kuuden arvon monikko. Ensimmäinen yhdistelmä on
`60.43432 26.68783 1794938400` → `5.0 6.91 12.7 169.0 32.0 0.9`.
Näytteen 49 tunninhetkeä kattavat 48 tunnin jakson molemmat päätepisteet;
49 ei ole vaatimus kaikille vastauksille.

**Skeema:** [GMLCOV coverage.xsd](https://schemas.opengis.net/gmlcov/1.0/coverage.xsd)
määrittää `rangeType`:n SWE DataRecord -ominaisuudeksi ja dokumentoi
MultiPointCoverage/DataBlock-yhdistämisen dokumenttijärjestyksessä.
[GML coverage.xsd](https://schemas.opengis.net/gml/3.2.1/coverage.xsd)
määrittää DataBlockin pakollisen `rangeParameters`-ominaisuuden sekä
vaihtoehtoiset `tupleList`- ja `doubleOrNilReasonTupleList`-esitykset;
jälkimmäisessä monikon leveys on range-parametrien määrä. `rangeSet`
sallii myös muita esityksiä, esimerkiksi tiedostoviitteen. O&M:n
[observation.xsd](https://schemas.opengis.net/om/2.0/observation.xsd)
ei yleisesti rajoita `om:result`-sisältöä tähän muotoon.
[INSPIRE OMSO](https://inspire.ec.europa.eu/schemas/omso/3.0/SpecialisedObservations.xsd)
johtaa `GridSeriesObservation`-tyypin O&M-havainnosta ja kuvaa sen
paikka–aika-kattavuutena. Nämä yleiset määritelmät eivät todista näytteen
kaikkia profiilirajoitteita.

**Sovellus:** tunnista yksi yksiselitteinen ennustejäsen ja yllä kuvattu
inline-MultiPointCoverage, `SimpleMultiPoint`, DataBlock ja nimetty DataRecord.
Yhdistä i:s kolmikko i:nteen arvojen monikkoon, ja monikon j:s arvo j:nteen
`swe:field`-nimeen. Kenttien järjestys saa vaihtua **vain yhdessä arvosarakkeiden
kanssa**. Tarkista kolmikkojen ja kokonaisten arvojen monikkojen määrä,
kenttien yksikäsitteisyys ja kattavuussääntö; älä arvaa tai hae `File`-,
domain-, range- tai sääntöviitteitä verkosta. Tuntematon mapping tai koodaus,
vajaa monikko, ylimääräinen arvo ja epäselvä jäsen hylätään. Näytteessä on
`Linear`; puuttuva coverageFunction ja muut säännöt hylätään toistaiseksi,
vaikka skeema sallii ominaisuuden puuttumisen.

## Kentät, yksiköt ja arvot

| Kentän nimi | FMI:n metatiedon yksikkö | Tulkinta | Näytteen 1. arvo |
| --- | --- | --- | --- |
| `Temperature` | `degC` | Ilman lämpötila, °C | 5.0 |
| `WindSpeedMS` | `m/s` | Tunnin keskituuli | 6.91 |
| `WindGust` | `m/s` | Tunnin suurin 3 s keskituuli | 12.7 |
| `WindDirection` | `deg` | Tunnin keskisuunta, mistä tuulee | 169.0 |
| `WeatherSymbol3` | `index` | Sääsymboli; ei toteutuksen ydinsuure | 32.0 |
| `Precipitation1h` | `mm/h` | Tunnin summa; ei toteutuksen ydinsuure | 0.9 |

**Näyte:** `swe:field`-elementeillä on nimet ja erilliset FMI:n
`xlink:href`-metatietoviitteet, mutta niissä ei ole inline-yksikköä.
Neljän kentän yksiköt ja tilastot ovat peräisin
[FMI:n ennustesuuremetatiedosta](https://opendata.fmi.fi/meta?observableProperty=forecast&param=Temperature,WindSpeedMS,WindGust,WindDirection&language=eng),
eivät arvojen suuruusluokasta. Sade ja symboli ovat mukana vain siksi, että
kuuden sarakkeen näytteen arvojen paikat voi tulkita oikein; tuleva pyyntö
rajataan neljään. FMI:n [tuulitermiohje](https://www.ilmatieteenlaitos.fi/tuulet)
tukee tulosuunnan tulkintaa, ei mallin 0°-tyynikoodia.

**Skeema:** GML:n arvolista on `doubleOrNilReasonList`, ei yksiköitä
kuljettava mitta-arvolista. GMLCOV delegoi kenttärakenteen SWE:lle; kenttäviite
ei sellaisenaan sisällä viitteen kohteen yksikköä. FMI:n metatiedon 2.9
INSPIRE-skeeman saatavuusrajoitus kuvataan vedenkorkeusselvityksessä;
sitä ei korvata 3.0-skeemalla.

**Sovellus:** vaadi neljä ydinnimeä täsmälleen kerran. Kuuden kentän
tallenne pitää voida testata: tunnista myös sen kaksi nimettyä lisäkenttää
ja kuluta niiden sarakkeet, mutta älä julkaise niitä. Muut tuntemattomat tai
toistuvat kentät hylätään; neljän kentän tuotantovastausta ei hylätä siksi,
ettei siinä ole näitä kahta lisäkenttää. Näytemuodon yksikkötulkinta tarvitsee
kiinteän, dokumentoituun FMI-metatietoon perustuvan nimi–viite–yksikkö-sopimuksen,
ei ajonaikaista ulkoisen viitteen hakua eikä pelkkää numeerista päättelyä.
Ilmoitettu ristiriitainen, tyhjä tai tuntematon yksikkö/viite hylätään;
inline-yksikkömuotoa ei tule hiljaa ohittaa. Tunnetun viitteen URL:n
kyselyparametrien järjestys saa vaihdella; viitteitä ei haeta verkosta.
Tarkka inline-yksikköesitysten joukko jää toteutuksessa selvitettäväksi.

**Puuttuvat arvot.** Näytteessä kaikki kuusi saraketta ovat 49/49 äärellisiä:
se ei todista FMI:n puuttuvan arvon koodausta. [GML basicTypes.xsd](https://schemas.opengis.net/gml/3.2.1/basicTypes.xsd)
määrittää `doubleOrNilReason`-unionin: double, nil-syiden luetellut arvot
`inapplicable`, `missing`, `template`, `unknown`, `withheld`, `other:…` tai
URI. XML Schema double sallii myös `NaN` ja äärettömyydet. Listan jäsen on
tekstiä; yksittäiseen listan alkioon ei voi suoraan lisätä `xsi:nil`-attribuuttia.
Muu mahdollinen nil-rakenne ei ole tästä näytteestä varmennettu.

**Sovellus:** tunnettu nil-syy, `NaN`, ääretön ja tunnistettu epäkelpo
arvo käsitellään kenttäkohtaisena puuttuvana arvona, ei nollana eikä
interpoloituna. Tuntematon **arvon sisältö** on speksin mukaan puuttuva;
sen sijaan tuntematon **rakenteellinen koodaus** hylätään, jotta sarakkeiden
kohdistus ei arvaannu. URI-nil-syytä ei haeta verkosta. Yksittäinen puuttuva
kenttä tai kokonaisen tunnin aukko ei itsessään hylkää muutoin kelvollista
aineistoa; kokonaan ilman tulevia kelvollisia arvoja oleva vastaus hylätään.
Negatiivinen keskituuli tai puuska ja suunta alle 0° tai yli 360° ovat
puuttuvia. Tuntemattoman URI-tokenin käsittely vaatii eksplisiittisen testin
eikä se saa heikentää tuntemattomien arvojen puuttuvaksi tulkintaa.

## Sijainti, koordinaatisto ja ajat

**Näyte:** pyydetty `latlon=60.434318,26.687825`; `gml:Point` on
`60.43432 26.68783`, `srsName=http://www.opengis.net/def/crs/EPSG/0/4326`,
`srsDimension=2`. `target:representativePoint` viittaa paikallisesti
`#point-844637`-pisteeseen. Jokaisessa kattavuuden kolmikossa on samat
koordinaatit ja `SimpleMultiPoint`-elementin dimensio on 3. Sen yhdistelmä-CRS
on `http://xml.fmi.fi/gml/crs/compoundCRS.php?crs=4326&time=unixtime`.
[FMI:n CRS-määritelmä](https://xml.fmi.fi/gml/crs/compoundCRS.php?crs=4326&time=unixtime)
yhdistää EPSG:4326:n ja sekunnit 1970-01-01T00:00:00Z:sta ilman
karkaussekunteja. Näytteessä järjestys on leveysaste, pituusaste, Unix-sekunti.
Palautettu piste on alle metrin päässä pyydetystä; nimi/geoid ei osoita
mallihilaruudun keskipistettä.

**Sovellus:** tunnista tämä CRS ja dimensio eksplisiittisesti, tarkista
sekä edustuspiste että jokainen paikka–aika-rivi pyydettyä pistettä vasten
alle metrin pyöristystoleranssilla ja keskinäinen ristiriidattomuus.
Tuntematon CRS, väärä akselijärjestys, ei-äärellinen koordinaatti, kauempana
oleva tai vaihtuva piste hylätään. Tasan yhden metrin ero hylätään.
Jos `gml:pos` tai `gmlcov:positions` ilmoittaa erikseen `srsName`- tai
`srsDimension`-attribuutin, sen on vastattava kyseisen ylemmän piste- tai
paikka–aika-rakenteen hyväksyttyä arvoa; tyhjä tai ristiriitainen ilmoitus
hylätään. Näytteessä näitä attribuutteja ei ole koordinaattielementeissä.
Säävastauksessa saman elementin toistetut XML-attribuutit hylätään myös, jos
niiden arvot ovat samat tai sama nimiavaruus on ilmaistu eri etuliitteillä.
Metrisen etäisyyslaskennan tarkka algoritmi dokumentoidaan toteutuksessa;
ei oleteta koordinaattieroja metreiksi suoraan. Ei vaihdeta pistettä.

**Näyte:** `phenomenonTime` on inline `TimePeriod`, 2026-11-17T18:00:00Z–
2026-11-19T18:00:00Z; `resultTime` on inline `TimeInstant`
2026-11-17T15:04:04Z. `om:parameter/NamedValue` sisältää
`gml:id="analysis-time-1-1"`-aikaobjektin 2026-11-17T12:00:00Z.
Parametrin `om:name` viittaa samaan prosessiin kuin `om:procedure`,
ei itsessään sisällä merkkijonoa `analysisTime`: oikea parametri on
tunnistettava yksiselitteisesti, ei poimimalla mitä tahansa aikaobjektia.
Vastauksen `timeStamp` on 18:06:10Z ja manifestin paikallinen hakuaika
18:06:12.261681Z. Rivien Unix-ajat ovat varsinaiset voimassaoloajat.
Malliviiteaika, tulosaika, vastausleima ja hakuaika eivät ole sama asia;
mitään niistä ei väitetä varmennetuksi julkaisuaikatauluksi.

**Skeema:** O&M sallii ilmiöajan ja tulosajan ominaisuuksissa inline-objektin
tai assosiaatioviitteen; `NamedValue` on yleinen, ei itsessään
`analysisTime`-kenttää määräävä. [GML temporal.xsd](https://schemas.opengis.net/gml/3.2.1/temporal.xsd)
sallii TimePeriodin rajat suorina positioina tai aikaobjektiominaisuuksina,
joissa voi olla viite. Aikapositio voi olla epätarkka tai muussa kuin
täsmällisessä UTC-muodossa. Ks. myös vedenkorkeusselvitys; sen toteutetun
parserin viitetuki ei todista sään parserin tukea.

**Sovellus:** edellytä yksiselitteiset, täsmälliset ajat ja UTC-tulkinta;
hylkää puuttuva, epätarkka, ristiriitainen tai tuntemattoman aikajärjestelmän
aika sekä tulevaisuuden malliviiteaika suhteessa tarkistushetkeen.
Säilytä ajat erikseen ja varmista ennusterivien kuuluvan ilmoitettuun
ilmiöjaksoon. Duplikaatit ja epäyksiselitteinen järjestys hylätään,
mutta puuttuva tunti säilyy aukkona. Täsmällistä paikallista `#id`-viitettä
tuetaan, jos kohde ja tyyppi ovat yksiselitteiset; ulkoinen, puuttuva tai
moniselitteinen aikaviite hylätään ilman verkkohakua. Malliajan tunnistuksessa
hyväksytään näytteen kaltainen yksiselitteinen parametri, mutta `gml:id`-nimeä
ei yksin pidetä FMI:n pysyvänä sopimuksena.
Rajapinnan tuleva ikkuna on erikseen `nyt ≤ aika ≤ nyt + 48 h`; se
ei muuta alkuperäisen lähdeajan merkitystä.

## Hyväksymis- ja hylkäystestimatriisi

Nämä ovat **suunniteltuja**, eivät vielä ajettuja parseritestejä. Synteettiset
tapaukset eivät todista FMI:n todellista koodausta. Hylkäys tarkoittaa myös
epäonnistunutta hakua ja viimeisen kelvollisen ennusteen säilymistä; sen
testaus kuuluu parserin lisäksi palvelun julkaisupolulle.

| Syöte / muunnos | Odotettu tulos |
| --- | --- |
| Alkuperäinen kuuden kentän `cottage.xml`, tarkistushetki näytteen hakuajassa | Hyväksy; 49 kohdistettua riviä, neljän kentän ensimmäiset arvot, yksiköt, piste ja kaikki erilliset ajat oikein; kahta lisäkenttää ei julkaista |
| Neljän kentän synteettinen vastaus; kentät ja arvosarakkeet permutoitu yhdessä; eri nimiavaruusetuliitteet ja rivinvaihdot | Hyväksy; nimet määräävät sarakkeet, tyhjemerkit tai etuliitteet eivät |
| Lyhyempi sarja, yksittäinen kenttä `NaN`, `INF`, `-INF` tai tunnettu nil-syy | Hyväksy muutoin kelvollisena; vain kyseinen arvo puuttuu, ei nollatäyttöä; säilytä kenttäkohtainen kattavuus |
| Kaksi tuntia peräkkäisten aikojen välissä | Hyväksy aukko; älä keksi arvoja tai väitä tyhjää tuntia lähteen riviksi |
| Tuntematon arvo-token muuttamatta monikon rakennetta | Käsittele kyseinen arvo puuttuvana speksin mukaisesti; älä sekoita rakenteelliseen tuntemattomaan |
| Kaikki tulevat arvot puuttuvat tai ajat ovat menneitä | Hylkää julkaistavana ennusteena; aiempi kelvollinen säilyy |
| Rikkinäinen XML, HTTP 200 ja WFS/OWS-virhe, tyhjä tai moniselitteinen jäsen | Hylkää, älä tulkitse virhettä tyhjäksi ennusteeksi |
| Puuttuva tai kahdesti esiintyvä ydinkenttä, tuntematon kenttä, väärä sarakeleveys tai eri määrä paikka- ja arvomonikkoja | Hylkää; ei sarakkeiden arvailua |
| Tuntematon DataBlock-esitys, ulkoinen tiedosto tai domain, puuttuva tai muu mapping, moniselitteinen/ratkaisematon viite | Hylkää turvallisesti; ei verkkohakua |
| Tunnettu kenttäviite ja dokumentoitu yksikkö, myös URL-parametrien järjestyksen vaihduttua; väärä, tyhjä, ristiriitainen tai tuntematon yksikkö/viite | Tunnettu sopimus hyväksytään; muut hylätään, ei yksikkömuunnosta arvauksella |
| Näytteen EPSG:4326 ja yhdistelmä-CRS, alle metrin ero | Hyväksy ja säilytä pyydetty sekä palautettu sijainti |
| Väärä CRS/dimensio, vaihdetut akselit, vähintään yhden metrin ero tai eri rivin eri piste | Hylkää; aiempi ennuste säilyy |
| Inline UTC-ajat ja tunnettu Unix-aika; tunnin aukko jakson sisällä | Hyväksy; lähdeajat erillisinä |
| Puuttuva, epätarkka, ristiriitainen tai tuntemattoman frame-arvon aika; duplikaatti, jakson ulkopuolinen rivi tai tuleva malliajo | Hylkää, aiempi säilyy; tulevan malliajon testissä kiinteä kello |
| Paikallinen aikaviite, ulkoinen aikaviite, puuttuva tai moninkertainen `gml:id` | Yksiselitteinen oikeantyyppinen paikallinen hyväksytään; muut hylätään ilman verkkohakua |
| Negatiivinen keskituuli tai puuska; suunta alle 0° tai yli 360° | Vain kyseinen arvo puuttuu, muita kenttiä ei poisteta |
| 0° ja 180° sekä puuttuva suunta | 0 säilyy lukuna ilman tyyniväitettä, 180 tarkoittaa etelästä, puuttuva ei muutu pohjoiseksi |

## Toteutuksessa täsmennettävää

Hyväksyttyjen rajojen sisällä on vielä määriteltävä tunnettujen
kenttäviitteiden täsmällinen tunnistus ja mahdolliset inline-yksikköesitykset,
malliaikaparametrin yksiselitteinen tunnistustapa sekä metrisen
etäisyyslaskennan algoritmi. Näytteen `gml:id`-nimeämistä ei ole todistettu
FMI:n pysyväksi sopimukseksi. Näitä ei saa ratkaista heikentämällä
hyväksyttyä tarkistusta tai arvaamalla lähteen semantiikkaa.

Tässä ei toteutettu parseria, XSD-validointia tai uusia parseritestejä.
Offline-näytevarmennin tarkistaa tallenteiden sisältöä, ei kaikkia edellä
suunniteltuja hyväksymissääntöjä.
