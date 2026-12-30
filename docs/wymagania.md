# Wymagania zaliczenia

Maksimum 10 pkt: punkty 1–5 po 1, prezentacja 2, trzy dodatkowe po 1.

## Obowiązkowe

### 1. Taski i backlog
- [ ] Backlog w GitHub Projects
- [x] Issues odpowiadające kolejnym etapom
- [ ] Commity i PR-y powiązane z issues (`Closes #n`)

Pytanie: skąd wiadomo, który commit realizuje które zadanie?

### 2. Repozytorium i Git
- [x] Repo na GitHubie
- [ ] README z opisem i instrukcją uruchomienia
- [ ] Co najmniej jedna gałąź i PR scalony do `main`

Pytanie: po co PR, skoro pracujesz sam?

### 3. Aplikacja i testy
- [ ] Co najmniej 2 endpointy: `/` i np. `/api/photos` (slajd podaje `/products`; potwierdzić, że to tylko przykład)
- [ ] Co najmniej 2 testy jednostkowe

Pytanie: co dokładnie sprawdza ten test i kiedy zrobi się czerwony?

### 4. Pipeline CI
- [ ] Workflow GitHub Actions
- [ ] Build i testy na każdym PR
- [ ] Raport z wynikami testów

Pytanie: co uruchamia workflow i co się dzieje, gdy test padnie? (por. lab 5)

### 5. Pipeline CD
- [ ] Automatyczne wdrożenie do Azure App Service
- [ ] Aplikacja dostępna publicznie

Pytanie: jak GitHub loguje się do Azure i jak wrócić do poprzedniej wersji?

### 6. Prezentacja (2 pkt)
- [ ] Demo aplikacji i omówienie pipeline'u
- [ ] Odpowiedzi na pytania o konfigurację i rozwiązania

## Dodatkowe (wybrane 3)

### 7. Konteneryzacja
- [ ] Wieloetapowy Dockerfile, ten sam obraz lokalnie i w Azure (por. lab 3 i 4)

Pytanie: po co kilka etapów w Dockerfile?

### 10. Infrastructure as Code
- [ ] Terraform tworzy App Service i Storage (por. lab 6)

Pytanie: czym różni się `plan` od `apply` i gdzie leży stan?

### 11. Sekrety
- [ ] Sekrety w GitHub Secrets / Key Vault, nic w repo (por. lab 2, część 7)

Pytanie: dlaczego usunięcie pliku z hasłem nie wystarcza?

Zapas: 13. Quality Gate (ochrona `main`, wymagany zielony CI).
