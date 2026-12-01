terraform {
  required_version = ">= 1.6.0"

  required_providers {
    docker = {
      source  = "kreuzwerker/docker"
      version = "~> 4.2.0"
    }
  }
}

provider "docker" {}

variable "host_port" {
  description = "Port used by Nginx on the local machine."
  type        = number
  default     = 8080

  validation {
    condition     = var.host_port >= 1024 && var.host_port <= 65535 && floor(var.host_port) == var.host_port
    error_message = "host_port must be an integer between 1024 and 65535."
  }
}

resource "docker_network" "pokedex" {
  name = "pokemon-mvp-network"
}

resource "docker_image" "app" {
  name         = "pokemon-mvp-app:local"
  keep_locally = true

  build {
    context = abspath("${path.module}/..")
  }

  # Rebuild when either Go source or frontend/Dockerfile changes.
  triggers = {
    source_sha = sha256(join("", [
      for f in sort(concat(
        ["Dockerfile", "go.mod", "main.go"],
        tolist(fileset("${path.module}/..", "web/**"))
      )) : filesha256("${path.module}/../${f}")
    ]))
  }
}

resource "docker_image" "nginx" {
  name         = "nginx:stable-alpine"
  keep_locally = true
}

resource "docker_container" "app" {
  name    = "pokemon-mvp-app"
  image   = docker_image.app.image_id
  restart = "unless-stopped"

  networks_advanced {
    name    = docker_network.pokedex.name
    aliases = ["app"]
  }

  # Deliberately no published port: only Nginx may reach the app.
}

resource "docker_container" "nginx" {
  name    = "pokemon-mvp-nginx"
  image   = docker_image.nginx.image_id
  restart = "unless-stopped"

  networks_advanced {
    name = docker_network.pokedex.name
  }

  ports {
    internal = 80
    external = var.host_port
    ip       = "127.0.0.1"
  }

  volumes {
    host_path      = abspath("${path.module}/nginx.conf")
    container_path = "/etc/nginx/conf.d/default.conf"
    read_only      = true
  }

  depends_on = [docker_container.app]
}

output "url" {
  value       = "http://localhost:${var.host_port}"
  description = "Open this address to use the Pokédex."
}
