# Spec Delta

## MODIFIED Requirements

### Requirement: Rajattu pisteennusteen haku
Palvelimen SHALL hakea FMI:n HARMONIE-piste-ennuste koordinaateille 60.434318, 26.687825, tuntiaskeleella ja enintään 48 tunnin hakuikkunalla. Pyynnön suureet SHALL rajoittaa kenttiin `Temperature`, `WindSpeedMS`, `WindGust`, `WindDirection` ja `WeatherSymbol3`.

#### Scenario: Piste ja suureet
- **WHEN** palvelin hakee ennusteen
- **THEN** pyyntö kohdistuu testimökkipisteeseen leveysaste,pituusaste-järjestyksessä ja sisältää vain viisi nimettyä kenttää samassa pyynnössä.

## ADDED Requirements

### Requirement: Tuntikohtainen säätila
Näkymän SHALL näyttää nykyisessä tuntitaulukossa FMI:n dokumentoitua `WeatherSymbol3`-koodia vastaava suomenkielinen säätilateksti ja paikallinen kuvake. Säätilan SHALL olla ymmärrettävä pelkän tekstin perusteella.

#### Scenario: Tunnettu koodi
- **WHEN** näytettävän tunnin koodi on `3`
- **THEN** rivillä näkyy ”Pilvistä” ja sitä vastaava kuvake ilman ulkoista selainhakua.

#### Scenario: Tuntematon tai puuttuva arvo
- **WHEN** tuntirivin koodi on tuntematon, ei-kokonaisluku tai puuttuu
- **THEN** säätila merkitään puuttuvaksi ilman korvaavaa säätilaa tai kuvaketta, ja saatavilla olevat lämpötila- ja tuuliarvot näytetään.

### Requirement: Säätilan kattavuus ja yhteensopivuus
Nykyisen säärajapinnan SHALL palauttaa säätilan tunnettu koodi tai `null` ja sen oma viimeinen näytettävä voimassaoloaika tai `null`. Näkymän SHALL näyttää kattavuus erikseen. Sääsymbolin saatavuus ei SHALL muuttaa nykyisten kenttien julkaisu- tai tuoreusehtoja eikä vedenkorkeuden tilaa.

#### Scenario: Säätila kattaa lyhyemmän jakson
- **WHEN** viimeinen tunnettu säätilakoodi on aikaisempi kuin viimeinen kelvollinen lämpötila
- **THEN** säätilalle näytetään oma viimeinen aika, ja myös myöhemmät lämpötila-arvot näkyvät.

#### Scenario: Lisäkenttä puuttuu
- **WHEN** muuten kelvollisessa lähdevastauksessa ei ole `WeatherSymbol3`-kenttää tai palvelin lukee ennen muutosta tallennetun kelvollisen säävälimuistin
- **THEN** lämpötila ja tuuli ovat käytettävissä alkuperäisine aikoineen ja säätila näkyy puuttuvana.

#### Scenario: Ainoastaan sääsymbolit ovat saatavilla
- **WHEN** lähdevastauksessa on tulevia sääsymboleita mutta ei yhtään kelvollista tulevaa lämpötila- tai tuuliarvoa
- **THEN** haku ilmoitetaan epäonnistuneeksi ja viimeinen kelvollinen sääennuste säilyy.

#### Scenario: Säähaun virhe
- **WHEN** uusi säävastaus on rakenteeltaan virheellinen tai sääsymbolin kenttäviite on ristiriitainen
- **THEN** nykyinen säätietojen hakuhäiriö näytetään, viimeinen kelvollinen ennuste säilyy omalla tuoreustilallaan ja vedenkorkeuden tarjoaminen jatkuu riippumatta virheestä.
