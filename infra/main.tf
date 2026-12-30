terraform {
  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 5.16"
    }
  }
}

provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "main" {
  name     = "rg-galeria-weselna"
  location = "polandcentral"
}

resource "azurerm_service_plan" "main" {
  name                = "plan-galeria-weselna"
  resource_group_name = azurerm_resource_group.main.name
  location            = azurerm_resource_group.main.location
  os_type             = "Linux"
  sku_name            = "F1"
}

resource "azurerm_linux_web_app" "main" {
  name                = "galeria-weselna-pg1"
  resource_group_name = azurerm_resource_group.main.name
  location            = azurerm_resource_group.main.location
  service_plan_id     = azurerm_service_plan.main.id
  https_only          = true

  site_config {
    always_on = false

    application_stack {
      docker_registry_url = "https://mcr.microsoft.com"
      docker_image_name   = "appsvc/staticsite:latest"
    }
  }

  lifecycle {
    # obraz podmienia CD, więc apply nie może przywracać zastępczego
    ignore_changes = [site_config[0].application_stack]
  }
}

resource "azurerm_storage_account" "main" {
  name                            = "galeriaweselnapg1"
  resource_group_name             = azurerm_resource_group.main.name
  location                        = azurerm_resource_group.main.location
  account_tier                    = "Standard"
  account_replication_type        = "LRS"
  allow_nested_items_to_be_public = false
}

resource "azurerm_user_assigned_identity" "github" {
  name                = "id-galeria-weselna-github"
  resource_group_name = azurerm_resource_group.main.name
  location            = azurerm_resource_group.main.location
}

resource "azurerm_federated_identity_credential" "github_main" {
  name                      = "github-main"
  user_assigned_identity_id = azurerm_user_assigned_identity.github.id
  issuer                    = "https://token.actions.githubusercontent.com"
  audience                  = ["api://AzureADTokenExchange"]
  # liczby to stałe ID konta i repo, GitHub dodaje je w repozytoriach od lipca 2026
  subject = "repo:Pepegakac123@113251322/galeria-weselna@1515511353:ref:refs/heads/main"
}

resource "azurerm_role_assignment" "github_deploy" {
  scope                = azurerm_linux_web_app.main.id
  role_definition_name = "Website Contributor"
  principal_id         = azurerm_user_assigned_identity.github.principal_id
  principal_type       = "ServicePrincipal"
}

output "app_url" {
  value = "https://${azurerm_linux_web_app.main.default_hostname}"
}

output "github_client_id" {
  value = azurerm_user_assigned_identity.github.client_id
}
