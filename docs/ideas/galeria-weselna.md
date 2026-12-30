# Galeria weselna

## Problem
Jak sprawić, żeby gość w niecałą minutę od zeskanowania kodu QR oddał parze swoje zdjęcia, a para miała ich komplet i pamiątkę na lata?

## Kierunek
Jedna strona dla jednego wesela, bez kont i instalowania aplikacji. Gość skanuje kod, podaje imię (albo „Pomiń”) i wrzuca zdjęcia lub filmy. Wszyscy oglądają wspólną galerię, a para na koniec pobiera całość. Wygląd: minimalistyczny.

## Zakres (wszystko na zaliczenie)
- **Wejście:** link z kodu QR, potem imię lub „Pomiń” (podpis „Gość”), opcjonalne selfie jako awatar. Telefon pamięta gościa.
- **Skrót na ekranie telefonu:** po pierwszym wrzuceniu zdjęcia strona podpowiada, jak dodać ją do ekranu głównego. Skrót otwiera galerię od razu z kodem, bez ponownego skanowania.
- **Dodawanie:** zdjęcia i filmy do 60 s, z opcjonalnym krótkim podpisem. Przerwane wysyłanie można ponowić.
- **Galeria:** nowe rzeczy widać od razu. Gość usuwa swoje, para każde.
- **Para:** osobne hasło, usuwanie, pobranie całości, wyłączenie wysyłania.

## Zabezpieczenie kodu QR
- W linku jest długi losowy kod, którego nie da się zgadnąć. Gość niczego nie wpisuje.
- Bez kodu nie działa ani galeria, ani wysyłanie. Kod sprawdza serwer.
- Strona prosi wyszukiwarki, żeby jej nie indeksowały.
- Kod jest sekretem poza repo. Gdy wycieknie, można go wymienić (trzeba wtedy wydrukować nowe QR).
- Świadomy kompromis: kto dostanie link od gościa, też wejdzie.

## Decyzje techniczne (do sprawdzenia w zadaniach)
- Pliki idą z telefonu prosto do Blob Storage przez krótko ważny link SAS. Serwer wydaje linki, a po wysłaniu sprawdza rozmiar i typ, bo limit w przeglądarce można obejść.
- Telefon przed wysłaniem robi mniejszą wersję zdjęcia do galerii. Jest szybsza i nie zawiera lokalizacji GPS. Oryginał pobiera tylko para.
- Dane o zdjęciach w Azure Table Storage: to samo konto co pliki, więc bez osobnej bazy.
- Pobranie całości: ZIP składa przeglądarka, w częściach. Przez serwer się nie da, bo F1 ma limit 165 MB na dobę.
- Serwer na App Service (F1), bo tego wymaga punkt 5. Po zaliczeniu ten sam kontener może przejść na VPS, a pliki zostają w Azure Storage.

## Założenia do sprawdzenia
- [ ] Skrót na iPhonie pamięta gościa: może mieć osobną pamięć niż Safari i zapytać o imię drugi raz.
- [ ] Goście naprawdę coś wrzucą: test na kilku znajomych, bez tłumaczenia im strony.
- [ ] Zdjęcia i filmy z iPhone'a otwierają się na Androidzie: test na prawdziwych telefonach.
- [ ] Minutowy film wysyła się na słabym zasięgu: test na ograniczonym łączu.
- [ ] 200 gości naraz: test obciążenia.

## Czego nie robimy
- Konta i logowanie gości: zniechęca.
- Wiele wesel: druga kopia wystarczy.
- Rozpoznawanie twarzy: prywatność.
- Ekran na sali, życzenia bez zdjęcia: nie są celem.
- Akceptowanie zdjęć przed publikacją: para usuwa po fakcie.
- Kody QR dla stolików i oś czasu: najwcześniej po zaliczeniu.

## W analizie
Reakcje, ranking zdjęć, misje i ordery: `docs/ideas/interakcje.md`. Nie są jeszcze w zakresie.

## Backlog
Zadania 1–7 dają działający, oceniany szkielet. Reszta to funkcje.

| # | Zadanie | Gotowe, gdy | Punkt |
|---|---|---|---|
| 1 | README i opis projektu | obca osoba wie, co to jest | 2 |
| 2 | Serwer Go z testami | działają `/` i `/api/photos`, przechodzą min. 2 testy | 3 |
| 3 | Strona w Svelte | serwer Go pokazuje stronę startową | 3 |
| 4 | Dockerfile | jedno polecenie uruchamia całość | 7 |
| 5 | CI | każdy PR ma build, testy i raport | 4 |
| 6 | Terraform | `apply` tworzy App Service i Storage | 10 |
| 7 | CD | scalenie do `main` aktualizuje publiczną stronę | 5 |
| 8 | Kierunek wizualny | zaakceptowany minimalistyczny styl w DESIGN.md | – |
| 9 | Wejście z kodu QR, skrót na ekran i sekrety | bez kodu nie ma dostępu, skrót otwiera galerię na iPhonie i Androidzie, w repo nie ma sekretów | 11 |
| 10 | Wysyłanie zdjęć z podpisem | zdjęcie z telefonu trafia do Storage | – |
| 11 | Galeria i usuwanie swoich zdjęć | drugi telefon widzi nowe zdjęcie | – |
| 12 | Panel pary | para usuwa, pobiera całość, wyłącza wysyłanie | – |
| 13 | Filmy do 60 s | film z iPhone'a działa na Androidzie | – |
| 14 | Selfie jako awatar | awatar widać przy zdjęciach gościa | – |
| 15 | Test na telefonach i na 200 gości | wyniki zapisane w repo | – |
| 16 | Prezentacja | próbne demo i odpowiedzi na pytania | 6 |

Gdy zabraknie czasu, odkładamy najpierw 14, potem 13.
