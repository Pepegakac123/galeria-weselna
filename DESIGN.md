---
name: Galeria weselna
description: Koperta z fotolabu w subtelnym beżu z bordo
colors:
  koperta: "#eee3d6"
  tusz: "#642331"
  odcinek: "#742b3b"
  odcinek-hover: "#83364a"
  odcinek-active: "#5a1f2c"
  odbitka: "#fffdfa"
typography:
  display:
    fontFamily: "Barlow Condensed, sans-serif"
    fontSize: "clamp(3rem, 14vw, 5rem)"
    fontWeight: 500
    lineHeight: 0.95
    letterSpacing: "-0.015em"
  body:
    fontFamily: "Barlow Condensed, sans-serif"
    fontSize: "1.1875rem"
    fontWeight: 500
    lineHeight: 1.3
---

# Design System: Galeria weselna

## Overview

Strona jest jak koperta z fotolabu: beżowy papier, odbitki od gości i odcinek do oderwania na dole. Zdjęcia są treścią, a reszta milczy. Bez serduszek, złota, szarych kart i wyglądu aplikacji firmowej.

## Colors

Wszystkie kolory są zmiennymi CSS w `web/src/app.css`. Zmiana stylu wesela to podmiana wartości w tym jednym miejscu (oraz `theme-color` w `web/index.html`).

- **koperta**: tło strony.
- **tusz**: cały tekst i cienkie linie. Kontrast na kopercie 9:1.
- **odcinek**: tylko główna akcja na ekranie, z wariantami hover i active.
- **odbitka**: ramki zdjęć, komunikaty i tekst na odcinku.

Nowe kolory muszą mieć kontrast tekstu co najmniej 4,5:1.

## Typography

Jeden krój, Barlow Condensed, serwowany z naszej strony. 500 to tekst i tytuły, 600 to imiona i przyciski, 400 to podpisy zdjęć. Tekst nie jest mniejszy niż 19 px, bo część gości jest starsza, a na sali bywa ciemno.

## Layout

- **Telefon:** jedna kolumna odbitek na zmianę z lewej i prawej, lekko zachodzących na siebie.
- **Od 40rem:** rzędy o równej wysokości, w kolejności dodania, bez przycinania zdjęć.
- **Gęsty widok:** siatka kwadratów bez podpisów, na telefonie trzy kolumny.
- Odcinek z główną akcją jest zawsze przyklejony do dołu, na całą szerokość.

## Elevation

Jeden miękki cień pod odbitką (`0 10px 22px -12px`). Leżą tak tylko rzeczy papierowe: zdjęcia, pusta odbitka i komunikat.

## Components

- **Odbitka** (`Print.svelte`): biała ramka, pod zdjęciem pogrubione imię i zwykły podpis. Obrót najwyżej 1,2 stopnia, bez zaokrąglonych rogów.
- **Odcinek:** ząbkowana górna krawędź, wysokość co najmniej 95 px. Focus to jasna ramka wewnątrz.
- **Przycisk tekstowy:** podkreślony, grubsza linia przy hover, pole dotyku 44 px.
- **Pusta galeria:** pusta odbitka z zachętą.
- **Komunikat:** kartka nad odcinkiem.

## Do's and Don'ts

- Na ekranie jest jeden bordowy odcinek, czyli jedna główna akcja.
- Przejścia trwają 180 ms i znikają przy ograniczonym ruchu.
- Teksty są krótkie i zwyczajne: „Dodaj swoje zdjęcia”, a nie „Prześlij pliki”.
- Bez szarości, gradientów, ozdobnych szeryfów i zaokrąglonych kart.
