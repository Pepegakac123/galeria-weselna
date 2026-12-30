# Galeria weselna

[![CI](https://github.com/Pepegakac123/galeria-weselna/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/Pepegakac123/galeria-weselna/actions/workflows/ci.yml)

Wspólna galeria zdjęć z wesela. Gość skanuje kod QR, wrzuca zdjęcia z telefonu i ogląda zdjęcia innych, bez konta i instalowania aplikacji. Para na koniec pobiera całość.

> **Status: w budowie.** Działa serwer ze stroną startową, wysyłania zdjęć jeszcze nie ma. Postęp widać w [issues](https://github.com/Pepegakac123/galeria-weselna/issues).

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

### W kontenerze

Potrzebny tylko Docker:

```sh
docker build -t galeria-weselna . && docker run --rm -p 8080:8080 galeria-weselna
```

Strona działa na http://localhost:8080, a `Ctrl+C` ją zatrzymuje.

### Bez kontenera

Potrzebne: Go 1.27 lub nowsze i Node.js 24 lub nowszy.

```sh
npm --prefix web ci         # zależności strony
npm --prefix web run build  # buduje stronę do web/dist
go run .                    # serwer na http://localhost:8080
go test -v ./...            # testy
```

Przy pracy nad stroną zostaw włączone `go run .`, a w drugim terminalu uruchom `npm --prefix web run dev`. Strona pod http://localhost:5173 odświeża się wtedy po każdej zmianie.

### Adresy

| Adres | Co zwraca |
|---|---|
| `/` | stronę w Svelte z `web/dist` |
| `/api/photos` | listę zdjęć w JSON, na razie zawsze pustą |

## Infrastruktura

Zasoby Azure opisuje Terraform w `infra/`. Potrzebne: Terraform, Azure CLI i `az login`.

```sh
export ARM_SUBSCRIPTION_ID=$(az account show --query id -o tsv)
cd infra
terraform init
terraform plan    # pokazuje, co się zmieni
terraform apply   # wprowadza zmiany
```

Stan (`terraform.tfstate`) zostaje na komputerze i nie trafia do repo, bo zawiera klucze dostępu.

## Dokumentacja

- [Zakres, decyzje i backlog](docs/ideas/galeria-weselna.md)
- [Wymagania zaliczenia](docs/wymagania.md)

## Jak pracujemy

Jedno zadanie to jedno issue, jedna gałąź i jeden PR. Opis PR-a zawiera `Closes #n`, więc scalenie do `main` zamyka zadanie.
