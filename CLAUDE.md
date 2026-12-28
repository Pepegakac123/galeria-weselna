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
- PR scala user, po przejrzeniu.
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

## Otwarte sprawy techniczne

- Metadane zdjęć: plan to Azure Table Storage, do sprawdzenia przy zadaniu 10. SQLite na `/home` w App Service (dysk sieciowy) jest ryzykowny.
- Logowanie GitHub → Azure bez hasła (OIDC): uczelnia blokuje rejestrację aplikacji, więc użyć user-assigned managed identity z federated credential (user ma rolę Owner). Jeszcze nieprzetestowane; wymaga rejestracji `Microsoft.ManagedIdentity` i `Microsoft.Web` w subskrypcji.
