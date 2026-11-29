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
| frontend/src/shared/http.ts | Configure Axios and format request errors |
| backend/cmd/api | Connect PostgreSQL, register routes, and start HTTP |
| backend/internal/auth | Handle registration, verification, sessions, tokens, and verification email delivery |
| backend/cmd/renderpdf | Render completed PDFs in Go using Poppler, Cairo, and Pango through cgo |
| backend/cmd/migrate | Run pending migrations |
| backend/migrations | Versioned PostgreSQL schema changes |

To trace registration, start in CredentialsForm.tsx. Its mutation calls submitCredentials in api.ts. The Go route in routes.go dispatches to registration.go, which creates the user and verification token in one transaction and sends the email using smtp.go.

## Check a change

- From backend, run `go test ./...` and `go vet ./...`.
- From frontend, run `npm ci` and `npm run build`.
- After rebuilding Compose, check `curl -fsS http://localhost:8080/health/ready`.

## Invitations and signing

In the draft editor, save the recipients and fields, then choose **Review and send**. Each recipient must have at least one field. The sender can customize the subject and message. Open **Track signing** in the dashboard to see delivery, individual progress, and event history, resend an invitation, or void an active request.

Open a recipient’s invitation in Mailpit and choose **Email me a code**. After verification, the recipient can review the original PDF and submit their assigned fields or decline. Recipients can sign in any order. The document becomes signed once all recipients submit. A decline, void, or document expiration closes the request.

Invitation links last up to seven days, signing sessions up to thirty minutes, and email codes ten minutes. The document expiration takes precedence. Resending replaces the previous link and its sessions. The API retries failed invitation emails up to five delivery attempts. Signature images are stored privately in PostgreSQL, with a 1 MiB input limit per image.


## Completed PDFs

After the last recipient signs, the API worker paints the original pages and submitted answers into a separate PDF. On **Track signing**, **Download signed PDF** appears once the file is ready. The dashboard also offers the signed download and access to the original.

The worker verifies the original SHA-256, checks the generated PDF with qpdf, and saves the file, its digest, the completion timestamp, and the history event in one transaction. Interrupted jobs resume after restart. Failed jobs retry after one minute, including for documents signed before the worker was installed. The owner’s preview and download endpoints verify the stored digest before serving the completed file.

## Frontend layout

- `frontend/src/app/` contains routing, the page layout, and application styles.
- `frontend/src/features/` groups screens and API calls by workflow: authentication, document library, draft editing, and signing.
- `frontend/src/shared/pdf/` contains the PDF preview and field types used by both the editor and recipient signing screen.
- `frontend/src/shared/ui/` contains reusable interface components. `frontend/src/shared/http.ts` configures the API client.
