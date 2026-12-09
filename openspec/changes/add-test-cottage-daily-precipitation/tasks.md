# Tasks

## 1. Kertymä ja rajapinta

- [ ] 1.1 Laske päiväkohtainen kertymä hyväksytystä Edited-tuntisarjasta ja julkaise se version 2 rajapinnassa. Lisää rajapintatestit tavalliselle, 23 ja 25 tunnin päivälle, keskiyön kohdistukselle, aidolle nollalle, puuttuvalle tai epäkelvolle tunnille, duplikaatille ja vajaalle kattavuudelle kummallakin reunalla. Kuvaa kenttä `docs/api.md`:ssä ja varmista testit komennolla `go test ./internal/httpapi`.

## 2. Näkymä

- [ ] 2.1 Näytä tulevien päivien kertymät ja puuttuva kertymä Editedin tilatietojen kanssa tuulivalinnasta riippumatta. Poista alkanut päivä palvelinaikaan perustuvalla kellolla ja kuvaa näyttö `docs/user.md`:ssä. Varmenna selaintestissä nolla, puuttuva kenttä, keskiyö ilman uutta vastausta ja Editedin hakuhäiriö; aja myös `npm run check` hakemistossa `web`.

## 3. Yhteensopivuus

- [ ] 3.1 Aja projektin Go-testit, race-tarkistus, `go vet`, käyttöliittymän käännös ja selaintestit. Varmenna, että tuntisade, tuulivalinta ja vedenkorkeus toimivat edelleen, ja validoi OpenSpec-muutos.
