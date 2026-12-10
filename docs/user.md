# Sääaseman näkymän käyttö

## Haminan vedenkorkeus

Näkymä kertoo Haminan Pitäjänsaaren viimeisen mittauksen sekä enintään tulevan
48 tunnin ennusteen senttimetreinä N2000-järjestelmässä. Kaavion pistettä voi
valita koskettamalla tai näppäimistöllä; **Tuntitaulukko** avaa samat arvot.
Puuttuva arvo on merkitty puuttuvaksi, ei nollaksi.

**Tuore**, **vanhentunut** ja **puuttuu** kuvaavat aineistoa. Havainto
vanhenee 30 minuutissa mittaushetkestä ja ennuste 12 tunnissa mallin
viiteajasta. Rajalla aineisto on vielä tuore. Viimeisimmän haun virhe voi
näkyä myös tuoreen aiemman aineiston rinnalla. Odottava ensimmäinen haku
näytetään latauksena.

Nousu- ja laskuyhteenveto näytetään vain, kun molemmat aineistot ovat tuoreita
ja tulevia arvoja on. Ennusteen aukko rajoittaa yhteenvedon saatavilla oleviin
arvoihin. Paikallisen palvelimen yhteyskatkossa näytetään viimeksi saatu tieto
ilman tuoreuslupausta ja yhteenveto piilotetaan.

Tallennuksen epävarmuus tarkoittaa, että uusi tiedosto on voitu korvata, mutta
hakemiston synkronointi epäonnistui; vanha aineisto säilyy näytössä. Uusi
tiedosto voi silti tulla käyttöön palvelimen uudelleenkäynnistyksessä.

Yksikkötietoa koskeva virheilmoitus tarkoittaa, että lähteen ilmoittama
yksikkö on ristiriitainen tai tuntematon. Uutta aineistoa ei käytetä; aiempi
tarkistettu tieto säilyy oman tuoreustilansa mukaisesti. Uusi yksikkötieto
vaatii selvityksen ennen tulkinnan muuttamista.

Lähde on Ilmatieteen laitos, CC BY 4.0. Havainto muunnetaan millimetreistä
senttimetreiksi. Ennusteen cm-yksikkö on käyttäjän hyväksymä oletus, ei
suoraan varmennettu FMI:n metatieto.

## Testimökin sää- ja tuuliennuste

Tuntitaulukko näyttää testipisteen lämpötilan (°C), tunnin keskituulen ja
puuskan (m/s) sekä tuulen tulosuunnan asteina. Puuska on tunnin suurin
kolmen sekunnin keskituuli. Kyse on malliennusteesta, ei mittaushavainnosta
eikä lopulliseksi vahvistetun mökkipaikan ennusteesta.

Suunta on tunnin keskiarvo ja kertoo, **mistä** tuuli tulee: esimerkiksi 180° on etelästä. Nollaa ei
automaattisesti tulkita tyynikoodiksi. Puuttuva arvo merkitään puuttuvaksi,
eikä sitä korvata nollalla tai arviolla.

Kunkin suureen viimeinen näytettävä arvo ilmoitetaan erikseen. Ennuste voi
ulottua alle 48 tunnin päähän, ja taulukossa voi olla yksittäisten suureiden
tai kokonaisen tunnin aukkoja. Ajan kuluessa menneet arvot poistuvat
ennusteesta. Taulukkoa voi vierittää vaakasuunnassa myös näppäimistöllä.
Ajat ovat Suomen paikallisaikaa ja näyttävät UTC-siirtymän: esimerkiksi
kesäajan päättyessä kahden saman kellonajan siirtymät eroavat toisistaan.

Editedin loppupäivän sade-ennuste näyttää aikavälin ja ennustetun
sademäärän millimetreinä jäljellä oleville täysille tunneille Suomen
keskiyöhön asti. Tasan tasatunnilla alkava tunti lasketaan mukaan. Jos
kello on esimerkiksi 14.30, kertymä alkaa klo 15.00, vaikka tuntitaulukko
näyttää edelleen koko klo 14–15 tunnin ennusteen.

Jos yksikin tarvittava tuntiarvo puuttuu, määrää ei näytetä. `0 mm`
tarkoittaa, että kaikille mukaan lasketuille tunneille on ennustettu
nolla millimetriä. Jos täysiä tunteja ei enää ole jäljellä, näkymä kertoo
sen erikseen. Yhteenveto päivittyy kellon mukana myös ilman uutta vastausta.
Viiteaika, tuoreus ja hakuhäiriö ovat Editedin tietoja tuulivalinnasta
riippumatta.

Editedin ennustettu vuorokausisadekertymä näyttää Suomen kalenteripäivän ja
sen koko päivän ennustetun sademäärän millimetreinä, ei toteutunutta sadetta.
Vain kokonaan katetut tulevat päivät näytetään; keskiyöllä alkanut päivä
poistuu. Puuttuva kertymä ei ole sama asia kuin sateettoman päivän 0 mm.
Kertymän viiteaika ja häiriötila ovat Editedin tiedot tuulivalinnasta riippumatta.

Mallin viiteajan ikä yli 12 tuntia merkitsee ennusteen vanhentuneeksi.
Hakuhäiriö näkyy siitä riippumatta; aiempi kelvollinen ennuste säilyy.
Paikallisen yhteyden katkoksessa viimeksi saadun tiedon tuoreutta ei voi
varmistaa. Tallennuksen epävarmuudessa vanha ennuste jää muistiin, vaikka
uudelleenkäynnistyksen jälkeen levyltä saattaa löytyä uusi.

Lähde on Ilmatieteen laitoksen avoin data, HARMONIE (MEPS)
-pistesääennuste, CC BY 4.0.

## Ulapan aallokkoennuste

Kun ulappapiste on asetettu, näkymä näyttää Ilmatieteen laitoksen
WAM-mallin kuluvan tunnin merkitsevän aallonkorkeuden ja aallokon
tulosuunnan sekä avattavan tuntitaulukon. Merkitsevä aallonkorkeus kuvaa
aallokkoa kokonaisuutena, ei korkeinta yksittäistä aaltoa. Suunta kertoo,
mistä aallokko tulee; esimerkiksi 180° tarkoittaa etelästä.

Ajat ovat Suomen paikallisaikaa UTC-siirtymineen. Kummankin suureen
viimeinen kelvollinen aika ilmoitetaan erikseen ja puuttuvat tunnit tai
arvot merkitään puuttuviksi. Aineisto voi kattaa alle 48 tuntia.
Yli 12 tunnin ikäinen malliajo on vanhentunut. WAM-hakuhäiriö näytetään
erikseen ja viimeinen kelvollinen saman pisteen ennuste säilyy. Paikallisen
yhteyden katkos ilmoitetaan erikseen; avoin sivu tarkistaa uudet tiedot
minuutin välein ja välilehdelle palattaessa.

Jos ulappapistettä ei ole asetettu, WAM-hakuja ei tehdä. Sijaintitiedoston
esimerkki ja käynnistysasetus kuvataan [kehitysohjeessa](development.md).
Lähde: Ilmatieteen laitos, avoin data, WAM, CC BY 4.0.
