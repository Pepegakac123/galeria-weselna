# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Goście jednego wesela, do 200 osób w różnym wieku, z własnym telefonem. Wchodzą z kodu QR na zaproszeniu lub stoliku, często w trakcie przyjęcia: jedną ręką, przy słabym świetle i zasięgu. Chcą szybko oddać swoje zdjęcia i obejrzeć zdjęcia innych.

Druga grupa to para: ogląda, usuwa niechciane zdjęcia i na koniec pobiera całość.

## Product Purpose

Gość w niecałą minutę od zeskanowania kodu oddaje parze swoje zdjęcia, a para ma ich komplet i pamiątkę na lata.

## Positioning

Jedna strona dla jednego wesela: bez konta, instalowania aplikacji i wpisywania kodu. Zdjęcia wszystkich gości od razu trafiają do jednej wspólnej galerii.

## Operating Context

Kod QR → imię albo „Pomiń” → galeria. Pierwszy ekran to galeria z dużym, stale dostępnym przyciskiem dodawania. Po pierwszym wrzuceniu strona podpowiada skrót na ekranie telefonu.

## Capabilities and Constraints

- Zdjęcia i filmy do 60 s, z opcjonalnym krótkim podpisem; przerwane wysyłanie można ponowić.
- Gość usuwa swoje, para każde. Para może wyłączyć wysyłanie.
- Bez kont, rozpoznawania twarzy i akceptowania zdjęć przed publikacją.
- Reakcje, ranking zdjęć, misje i ordery są w analizie: `docs/ideas/interakcje.md`.
- Frontend: Svelte, wynik jako pliki statyczne podawane przez serwer Go.
- Zakres i kolejność: `docs/ideas/galeria-weselna.md`.

## Brand Commitments

- Minimalistyczny wygląd.
- Nie może przypominać aplikacji firmowej (szare karty, ramki, panel do pracy).
- Wybrany kierunek: „Koperta z fotolabu” w subtelnym beżu z bordo (2026-12-30).
- Styl wesela nie jest jeszcze ustalony, więc kolory i kroje pisma muszą dać się podmienić w jednym miejscu.
- Teksty po polsku, krótkie i zwyczajne.

## Evidence on Hand

Brak zdjęć, imion pary, daty i miejsca. Repo jest publiczne, więc tych danych nie dodajemy; makiety używają materiału zastępczego oznaczonego jako przykładowy.

## Product Principles

1. Zdjęcia gości są treścią, interfejs schodzi na drugi plan.
2. Dodanie zdjęcia jest zawsze jednym ruchem kciuka od ekranu.
3. Osoba, która rzadko używa telefonu, poradzi sobie bez tłumaczenia.
4. Słaby zasięg to normalny stan, a nie wyjątek: zawsze widać, co się wysłało.

## Accessibility & Inclusion

Czytelne w ciemnej sali i w słońcu, duże pola dotyku, czytelny tekst dla starszych gości, WCAG AA.
