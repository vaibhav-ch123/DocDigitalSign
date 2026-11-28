# DocDigitalSign

A React and Go application for document signing. Verified senders can upload, search, preview, and download private PDF drafts from their dashboard. Original PDFs (up to 10 MiB) and their metadata are stored together in PostgreSQL. The API container uses qpdf to validate incoming files and checks the SHA-256 digest before serving an original.

## Run locally

From the repository root, set POSTGRES_PASSWORD in .env to a random hexadecimal value before the first start. Keep the same password when reusing the database volume.

    docker compose up -d --build

Open the [web app](http://localhost:3000) and use the [Mailpit inbox](http://localhost:8025) for development verification emails. Compose starts PostgreSQL, runs pending migrations, and launches the API and web server. Use docker compose down to stop the stack and retain the database volume.

## Code map

| Path | Responsibility |
| --- | --- |
| frontend/src/main.tsx | Mount React and configure TanStack Query |
| frontend/src/app | Select the screen and render the shared layout |
| frontend/src/features/auth | Account screens and typed account API calls |
| frontend/src/lib/http.ts | Configure Axios and format request errors |
| backend/cmd/api | Connect PostgreSQL, register routes, and start HTTP |
| backend/internal/auth | Handle registration, verification, sessions, tokens, and verification email delivery |
| backend/cmd/migrate | Run pending migrations |
| backend/migrations | Versioned PostgreSQL schema changes |

To trace registration, start in CredentialsForm.tsx. Its mutation calls submitCredentials in api.ts. The Go route in routes.go dispatches to registration.go, which creates the user and verification token in one transaction and sends the email using smtp.go.

## Check a change

- From backend, run `go test ./...` and `go vet ./...`.
- From frontend, run `npm ci` and `npm run build`.
- After rebuilding Compose, check `curl -fsS http://localhost:8080/health/ready`.
