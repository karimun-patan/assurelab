# Project Brief: Online Instrument Verification & Certificate Portal

## 1. Purpose & Problem Solved
Precision instruments (such as pressure gauges, multimeters, flow meters, and
medical or industrial testing gear) require periodic calibration and
verification to stay compliant and safe. Paper certificates and standalone PDFs
are easy to forge, alter, or present past expiry.

This project builds a **tamper-evident instrument verification and digital
certificate portal**. An authorized certificate is only issued when an
inspector approves a submitted instrument record. Each certificate is backed by
an authoritative PostgreSQL record, an HMAC-SHA256 integrity signature, a
downloadable PDF containing a QR code, and a public `/verify/{cert_id}`
endpoint that checks live status, expiration, revocation, and cryptographic
integrity while logging verification scans.

## 2. Tech Stack & Architectural Constraints
- **Language & Backend:** Go (`net/http` / `go-chi/chi/v5`), using
  `pgx`, `pgx/v5/pgxpool` with PostgreSQL.
- **UI Layer:** Server-rendered HTML via `a-h/templ` and components/styling
  conventions from `github.com/axadrn/shadcn-templ`. Keep frontend complexity
  lightweight—avoid heavy SPA frameworks or unnecessary client-side build
  pipelines.
- **Certificates & QR:** Generate QR codes pointing to the public verification
  URL (`https://<host>/verify/{cert_id}`) and render downloadable PDF
  certificates containing certificate metadata, calibration readings, and the
  QR code.
- **Security & Integrity:**
  - Server-side session authentication and explicit role-based access control
    (RBAC) middleware (`TECHNICIAN`, `INSPECTOR`, `ADMIN`). Never rely on
    hiding UI elements as authorization.
  - Compute an HMAC-SHA256 signature (`payload_hash`) over canonicalized
    certificate fields using a server-side secret (`CERT_HMAC_SECRET`), and
    verify it using constant-time comparison (`crypto/hmac.Equal`) during
    verification to detect unauthorized database mutations.
- **Optional Future AI Enhancement (Only after core workflow works):**
  Structured extraction of messy calibration notes/nameplates into Go structs
  or pre-approval drift/anomaly notes—always keeping final approval, state
  transitions, and cryptographic signing strictly deterministic in Go.

## 3. Core Entities & Data Model (PostgreSQL)
- `users`: `id`, `email`, `password_hash`, `role` (`TECHNICIAN`, `INSPECTOR`,
  `ADMIN`), `created_at`.
- `instruments`: `id`, `tracking_number`, `instrument_name`, `model_number`,
  `serial_number`, `owner_name`, `status` (`PENDING`, `APPROVED`, `REJECTED`,
  `REVOKED`), `submitted_by`, `created_at`.
- `certificates`: `id` (UUID used in verification URL), `instrument_id`,
  `certificate_number`, `calibrated_by`, `calibration_date`, `expiry_date`,
  `readings_json` (`JSONB`), `payload_hash`, `pdf_path`, `created_at`.
- `verification_logs`: `id`, `certificate_id`, `ip_address`, `user_agent`,
  `verified_at`.

## 4. End-to-End User & System Flow
1. **Instrument Intake (`TECHNICIAN`):** Logs in, submits instrument details
   (`instrument_name`, `model_number`, `serial_number`, `owner_name`), and
   creates an `instruments` row in `PENDING` state.
2. **Inspection & Decision (`INSPECTOR`):** Reviews `PENDING` items in the
   inspector queue.
   - **Reject:** Transitions instrument to `REJECTED` with a reason/note; no
     certificate is issued.
   - **Approve:** Inside a single database transaction, transitions instrument
     to `APPROVED`, records calibration readings and dates, computes the
     HMAC-SHA256 `payload_hash`, inserts the `certificates` row, and generates
     the PDF + QR code.
3. **Certificate Retrieval (`TECHNICIAN` / Authorized User):** Views approved
   status on the dashboard and downloads the generated PDF certificate.
4. **Public Verification (`GET /verify/{cert_id }` — No Auth Required):**
   Triggered by scanning the QR code or visiting the verification link.
   Re-computes and verifies the HMAC signature, checks revocation and
   expiration dates, determines the status (`VALID`, `EXPIRED`, `REVOKED`,
   `TAMPERED`), records an entry in `verification_logs`, and renders the
   verification result along with scan count.
5. **Revocation (`INSPECTOR` / `ADMIN`):** Marks an issued
   certificate/instrument as `REVOKED` so subsequent verifications immediately
   reflect the revocation.

## 5. Suggested Project Layout
- `cmd/server/main.go`: Config loading, graceful shutdown, `sql.DB` pool setup,
  and HTTP server startup.
- `internal/database/db.go`: PostgreSQL connection pool initialization and
  health checks.
- `internal/server/router.go` & middleware: `chi` routes, auth middleware, and
  `requireRole` middleware.
- `internal/handlers/`: Auth, instrument intake/approval/rejection/revocation,
  PDF/QR generation, and public verification handlers.
- `internal/views/`: `.templ` templates and generated `*_templ.go` files.
- `db/migrations/`: SQL schema migrations.

## 6. How to Collaborate With Me
- Work incrementally—one focused task or module at a time—with clear boundaries
  and verifiable "done" criteria.
- Favor idiomatic, explicit, readable Go over over-engineered abstractions or
  magic.
- When explaining new concepts or architecture trade-offs, give clear reasoning
  and architectural steps rather than dumping unrelated boilerplate unless
  asked.
