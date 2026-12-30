# Interakcje i zabawa: do analizy

Status: pomysły, a nie zakres. Issues powstaną dopiero po rozstrzygnięciu pytań z tego pliku. Wszystko wymaga działającego wysyłania (#10) i galerii (#11).

## Cel

Galeria ma być zabawą: goście reagują na zdjęcia i filmy innych, wracają i chcą wrzucać swoje. Klimat mediów społecznościowych, ale w świecie koperty z fotolabu (`DESIGN.md`).

## Co już wiemy

- Reakcje emotkami, liczniki i ranking zdjęć z największą liczbą lajków są w porządku. To zabawa, nikt się nie obrazi.
- Ma być naturalnie i bez żenady. To najważniejsze kryterium wyboru.
- Zmienia to wcześniejsze założenie „bez polubień i zadań foto”.
- Dobry punkt odniesienia dla humoru: parodia dokumentu urzędowego (akty, paragrafy, ordery obracane palcem).

## Pomysły

| Pomysł | Co robi gość |
|---|---|
| **Reakcje** | Stuka emotkę albo stempel („Ale ujęcie!”, „Parkiet płonie”) i widzi licznik |
| **Ranking zdjęć** | Ogląda zdjęcia z największą liczbą reakcji |
| **Klisza z misjami** | Zapełnia z całą salą puste klatki, np. „Buty, które przetańczyły najwięcej” |
| **Odpowiedz zdjęciem** | Dokłada swoje zdjęcie do cudzego i powstaje stosik |
| **Świeżo wywołane** | Widzi „4 nowe odbitki”, a rano „Przybyło 143 zdjęcia, odkąd tu byłeś” |
| **Ordery** | Dostaje żartobliwe odznaczenie, np. „Kronikarz Parkietu I klasy” |
| **Dopiski na odwrocie** | Zostawia krótki tekst przy zdjęciu |
| **Protokół odbioru** | Para po weselu podpisuje palcem „akt” z liczbami i orderami |

## Do rozstrzygnięcia

### Reakcje
- Emotki, stemple z napisem czy jedno i drugie? Emotki każdy zna, stemple są bardziej nasze.
- Ile do wyboru? Propozycja: 4–5, bez otwierania pełnej klawiatury emotek.
- Jedna reakcja od osoby na zdjęcie czy kilka? Czy można reagować na swoje?
- Co widać przy zerze? Propozycja: nic, zamiast „0”.

### Ranking
- Ranking zdjęć, osób czy obu? Ranking osób według liczby wrzuconych zdjęć nagradza serie takich samych ujęć.
- Wcześnie wrzucone zdjęcia mają więcej czasu na lajki. Możliwe rozwiązania: ranking z ostatniej godziny, osobne kategorie, ogłoszenie wyników następnego dnia.
- Zdjęcia na górze dostają jeszcze więcej lajków, bo widzi je więcej osób. Ranking może być osobnym widokiem, a galeria zostaje w kolejności dodania.
- Remis i usunięcie zwycięskiego zdjęcia.
- Czy jest nagroda i kto ją daje?

### Ordery
- Za co przyznawać? Sygnały, które mamy bez zgadywania: pierwsze zdjęcie, pora wrzucenia, liczba reakcji, wykonana misja, podpis pod zdjęciem.
- Automatycznie, ręcznie przez parę czy losowo? Losowe bywają zabawniejsze, bo nikt nie gra pod regułę.
- Czy każdy coś dostaje? Co, gdy dziesięć osób dostanie to samo?
- Czy inni widzą order przy imieniu, czy tylko właściciel?

### Misje
- Kto wymyśla hasła? Najlepiej para i świadkowie, bo znają gości.
- Skąd wiadomo, że zdjęcie pasuje do misji? Propozycja: nie sprawdzamy, gość sam decyduje.
- Co, gdy klisza się nie zapełni albo zapełni po godzinie?

### Żeby nie było żenująco
- Teksty krótkie, takie, jakie ktoś naprawdę powiedziałby przy stole. Bez wykrzykników, „super!” i namawiania.
- Jeden żart na ekran. „Urzędowy” ton tylko w orderach i protokole, a nie w całej stronie.
- Zabawa pojawia się przy okazji oglądania i wrzucania. Bez okienek, które trzeba zamknąć, i bez powiadomień w trakcie tańców.
- Wszystko można pominąć i dalej normalnie korzystać z galerii.
- Test: pokazać teksty 3–5 znajomym w różnym wieku. Tekst, który trzeba tłumaczyć, wypada.

### Nadużycia i treści
- Wolny tekst (dopiski) może być przykry, a para nie będzie go pilnować podczas wesela. Gotowe reakcje tego problemu nie mają.
- Misje bez alkoholu, całowania i oceniania wyglądu.

## Ustalenia techniczne

- Gościa rozpoznajemy po losowym ID w telefonie. To samo ID pozwala usuwać swoje zdjęcia, więc API nie może pokazywać go innym.
- Wyczyszczona przeglądarka lub skrót na iPhonie może dać drugie ID, czyli drugi głos. Przy zabawie to akceptowalne.
- Licznik gości w `App.svelte` liczy imiona, więc wszyscy „Gość” są jedną osobą. Do poprawy w #11.
- „Na żywo” to odświeżanie co kilkanaście sekund, wstrzymane przy ukrytej karcie. Trzeba policzyć transfer dla 200 osób.
- Reakcje: jeden wpis na parę zdjęcie i gość, żeby ponowienie przy słabym zasięgu nie liczyło się podwójnie.

## Następny krok

Po #10 i #11 wybrać jeden pomysł na próbę. Propozycja: reakcje z licznikiem, bo są najprostsze do zrozumienia, a ranking i część orderów korzystają z tych samych danych.
