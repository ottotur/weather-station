# Design

## Context

FMI-haku alkaa kuluvan UTC-tunnin alusta ja päättyy 48 tuntia myöhemmin. `GET /api/weather/cottage` tarjoaa jo Editedin julkaistavat tuntisateet ja niiden lähdetilan. [Tuntisateen suunnitelma](../archive/2026-12-09-add-test-cottage-hourly-precipitation/design.md) dokumentoi tulkinnan, jossa UTC-aikaleima päättää edeltävän tunnin.

## Goals / Non-Goals

**Goals:** Laske kertymä kerran palvelimella samoista hyväksytyistä tuntiarvoista, jotka ovat Editedin rajapintavastauksessa.

**Non-Goals:** Älä muuta lähdehakua, välimuistia, tuntisateen tulkintaa tai näyttöikkunaa. Kuluvan päivän jäljellä oleva sade suunnitellaan erikseen [#21:ssä](https://github.com/ottotur/weather-station/issues/21).

## Decisions

1. Käyttäjä hyväksyi [#11:n](https://github.com/ottotur/weather-station/issues/11) tuntitulkinnan myös [#13:lle](https://github.com/ottotur/weather-station/issues/13): Editedin `Precipitation1h` kuvaa aikaleimaan päättyvää edeltävää tuntia. Erillistä FMI:n vahvistusta ei edellytetä.
2. Muodosta paikallispäivän rajat `Europe/Helsinki`-aikavyöhykkeessä kalenteripäivinä, koska 24 tunnin lisääminen voi viedä väärään kellonaikaan. Tarkista jokainen odotettu UTC-päättymisaika tunnin askelin päivän alun jälkeisestä ensimmäisestä tunnista päättymiskeskiyöhön saakka. Pelkkä rivimäärä ei riitä, koska toistuva aikaleima ei täytä puuttuvaa tuntia.
3. Käytä laskennan syötteenä `internal/httpapi/weather.go`:ssa nykyisen suodatuksen läpäisseitä Edited-tuntisateita yhdestä vastauksesta. Älä päättele kattavuutta 48 tunnin pyynnöstä tai viimeisimmästä saatavilla olevasta aikaleimasta. Jätä vajaat päivät pois; hakuikkunaa ei tarvitse pidentää, koska ominaisuus ei lupaa tiettyä määrää päiviä.
4. Lisää version 2 `edited`-osioon `dailyPrecipitation`-taulukko, jossa on aikajärjestyksessä täydet päivät (`date` Suomen kalenteripäivänä `YYYY-MM-DD`, `amount` millimetreinä ilman esityspyöristystä). Palauta `[]`, jos tuloksia ei ole. Selain näyttää päiväkohtaisen yhteenvedon Editedin tilatietojen kanssa ja suodattaa alkaneet päivät nykyisellä palvelinajasta etenevällä kellolla. Puuttuva kenttä vanhassa vastauksessa vastaa tyhjää taulukkoa. Palvelinlaskenta pitää selain- ja API-käyttäjien summat samoina.

## Risks / Trade-offs

- [Tallennettu Edited-näyte](../../../internal/fmi/testdata/edited-precipitation-sample.md) sopii hyväksyttyyn tulkintaan ja kattaa yhden kokonaisen tulevan paikallispäivän. Se ei varmista kertymäjakson kestoa, aikaleiman merkitystä tai kattavuutta tulevissa vastauksissa. Ristiriitainen lähdenäyttö edellyttää tulkinnan uudelleenarviointia.
- Todellinen kattavuus voi olla nimellisikkunaa lyhyempi. Esimerkiksi syksyn kellonsiirtoa edeltävän lauantain keskiyöstä maanantain keskiyöhön on 49 tuntia, joten 48 tunnin haku ei silloin kata koko sunnuntaita. Jos yhtään tulevaa päivää ei voi summata, näkymä kertoo sen.

## Migration Plan

Rajapintamuutos on lisäävä. Vanha selain sivuuttaa uuden kentän ja uusi selain käsittelee sen puuttumisen. Välimuistimuunnosta ei tarvita.
