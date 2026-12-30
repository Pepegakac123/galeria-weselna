# Galeria weselna

Wspólna galeria zdjęć z wesela. Gość skanuje kod QR, wrzuca zdjęcia z telefonu i ogląda zdjęcia innych, bez konta i instalowania aplikacji. Para na koniec pobiera całość.

> **Status: w budowie.** Działa prosty serwer, wysyłania zdjęć jeszcze nie ma. Postęp widać w [issues](https://github.com/Pepegakac123/galeria-weselna/issues).

## Jak to ma działać

1. Gość otwiera stronę z kodu QR i podaje imię albo wybiera „Pomiń”.
2. Wybiera zdjęcia, a telefon wysyła je prosto do Azure Blob Storage. Serwer wydaje tylko krótko ważny link do wysłania.
3. Nowe zdjęcia od razu widać we wspólnej galerii.
4. Para może usuwać zdjęcia, pobrać komplet i wyłączyć wysyłanie.

## Planowany stack

| Część | Narzędzie |
|---|---|
| Serwer | Go |
| Strona | Svelte |
| Uruchamianie | jeden obraz Dockera |
| Hosting i pliki | Azure App Service, Azure Blob Storage |
| Infrastruktura | Terraform |
| CI/CD | GitHub Actions |

## Uruchomienie

Potrzebne: Go 1.27 lub nowsze.

```sh
go run .          # serwer na http://localhost:8080
go test -v ./...  # testy
```

| Adres | Co zwraca |
|---|---|
| `/` | nazwę aplikacji, docelowo stronę w Svelte |
| `/api/photos` | listę zdjęć w JSON, na razie zawsze pustą |

Uruchamianie w kontenerze dojdzie w [#4](https://github.com/Pepegakac123/galeria-weselna/issues/4).

## Dokumentacja

- [Zakres, decyzje i backlog](docs/ideas/galeria-weselna.md)
- [Wymagania zaliczenia](docs/wymagania.md)

## Jak pracujemy

Jedno zadanie to jedno issue, jedna gałąź i jeden PR. Opis PR-a zawiera `Closes #n`, więc scalenie do `main` zamyka zadanie.
