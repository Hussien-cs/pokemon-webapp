# Pokémon Web Application

A simple web application that displays Pokémon images
and statistics based on the ID entered by the user.

## Technologies Used

- Go
- HTML, CSS and JavaScript
- PokéAPI
- Docker
- Nginx
- Terraform

## Requirements

- Docker Desktop
- Terraform

## How to Run

1. Start Docker Desktop.
2. Open a terminal in the project folder.
3. Navigate to the infrastructure folder:

   ```bash
   cd infra
   ```

4. Initialize and deploy the infrastructure:

   ```bash
   terraform init
   terraform plan
   terraform apply
   ```

5. Type yes to confirm the deployment.
6. Open http://localhost:8080 in your browser.
7. Enter a Pokémon ID, for example 25 for Pikachu.

## Stop the Application

```bash
terraform destroy
```

## API

https://pokeapi.co/docs/v2