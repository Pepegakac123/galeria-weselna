# Galeria weselna

Strona, na którą goście weselni wchodzą z kodu QR (zaproszenie, stoliki), wrzucają zdjęcia z telefonu i oglądają wspólną galerię.

Dwa cele naraz:
1. Zaliczenie przedmiotu „Cykl życia oprogramowania i narzędzia DevOps”. Wymagania i dowody: `docs/wymagania.md`.
2. Prawdziwe użycie na weselu siostry usera, do 200 gości. Ma działać, nie tylko wyglądać na demo.

## Tryb pracy (ważne)

Prowadzący będzie pytał usera, co gdzie jest i jak działa. Kod może pisać agent, ale user ma go rozumieć:

- Pracuj małymi kawałkami: jeden issue, jedna gałąź, jeden PR.
- Po każdym kawałku pokaż, które pliki i linie za co odpowiadają, i wyjaśnij dlaczego tak.
- Potem zadaj 2–4 pytania sprawdzające, takie jak zadałby prowadzący, i poczekaj na odpowiedź. Popraw luki, zanim przejdziesz dalej.
- Wyniki odpytywania i słabe punkty zapisuj w `docs/nauka.local.md` (poza gitem). W `docs/wymagania.md` tylko neutralne pytania.
- PR tworzy i scala agent przez `gh`: zwykły merge, po zielonym CI, z usunięciem gałęzi (decyzja usera z 2026-12-30).
- Commity: Conventional Commits, krótko, po polsku, jedna zmiana na commit, np. `feat: dodaj endpoint /api/photos`. Typy: `feat`, `fix`, `docs`, `test`, `ci`, `build`, `refactor`, `chore`. Numer zadania w opisie PR (`Closes #n`).
- Rzeczy do wyklikania (np. tablica w GitHub Projects) robi user, a agent podaje kroki i przygotowuje resztę.

## Stack i ograniczenia

- Go (backend) i Svelte (frontend), jeden obraz kontenera.
- Azure for Students, region `polandcentral`. Polityka subskrypcji dopuszcza tylko: switzerlandnorth, norwayeast, denmarkeast, belgiumcentral, polandcentral.
- Oceniany cel wdrożenia to Azure App Service (tak mówi punkt 5). Mikrus (mały VPS) to opcja na później z tym samym obrazem.
- Telefon wysyła i pobiera zdjęcia bezpośrednio z Blob Storage przez krótko ważny link SAS, a aplikacja tylko wydaje linki.
- Repo będzie na GitHubie: żadnych nazwisk, daty ani miejsca wesela, zdjęć gości i sekretów.
- App Service F1 (darmowy): 60 min CPU i 165 MB transferu wychodzącego na dobę, po przekroczeniu 403. Wystarczy na budowę i demo; na wesele B1 Linux (ok. 13 USD/mies.).

## Decyzje

- Zakres, lista „czego nie robimy” i kolejność zadań: `docs/ideas/galeria-weselna.md`. Nowe pomysły najpierw porównaj z tym plikiem.
- Najpierw szkielet pod zaliczenie (zadania 1–7), potem funkcje i styl.
- Zdjęcia widoczne od razu, para może je usuwać.
- Punkty dodatkowe: 7 (kontenery), 10 (Terraform), 11 (sekrety).

## Stan prac (2026-12-30)

- Gotowe: zadania 1–5 i 8 oraz ochrona `main` (punkt 13). Styl strony: `DESIGN.md`.
- Zadanie 6 czeka na gałęzi `feat/6-terraform`. `apply` utworzył 4 z 7 zasobów (grupa, Storage, tożsamość, federated credential) i zatrzymał się na App Service: limit maszyn wynosi 0 we wszystkich 5 dozwolonych regionach, automatyczna prośba o zwiększenie odrzucona.
- Stan Terraform (`infra/terraform.tfstate`) jest tylko na komputerze usera. Nie usuwać i nie commitować: zawiera klucze.
- Do decyzji po odpowiedzi prowadzącego: VPS (Mikrus) za zgodą albo Azure Functions Flex Consumption, które wymagania dopuszczają („App Service/Function”) i które ma osobny limit. Do tego czasu nie zmieniać `infra/`.
- Następne: zadanie 10 (wysyłanie zdjęć), nie zależy od wyboru hostingu.
- Pomysły na reakcje, ranking i ordery są w analizie: `docs/ideas/interakcje.md`. Bez issues.

## Otwarte sprawy techniczne

- Metadane zdjęć: plan to Azure Table Storage, do sprawdzenia przy zadaniu 10. SQLite na `/home` w App Service (dysk sieciowy) jest ryzykowny.
- Logowanie GitHub → Azure bez hasła (OIDC): uczelnia blokuje rejestrację aplikacji, więc użyć user-assigned managed identity z federated credential (user ma rolę Owner). Tożsamość i federated credential powstały, samo logowanie jeszcze nieprzetestowane. `subject` ma format z ID konta i repo (`repo:owner@ID/repo@ID:ref:…`), bo repo powstało po lipcu 2026.
