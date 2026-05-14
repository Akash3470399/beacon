# Go Project Layout & Architecture Guide

This guide outlines a standard project layout and layered architecture for Go applications. Treat this as a comprehensive reference, not a rigid mandate. Adopt only the directories and structures required by your specific project needs.



## 1. Core Directories

### `/cmd`
**Entry Points**
This is where the entry points to your application live. Each subdirectory represents a main package for a specific executable.

```text
/cmd
├── /my-api
│   └── main.go
└── /my-worker
    └── main.go

```

* **Role:** The `main` function should be minimal.
* **Responsibilities:** Initialization and "gluing" the application together (wiring database, logger, and business logic).
* **Restriction:** No business logic should exist here.

### `/internal`

**Private Application Logic**
The heart of your application. The Go compiler enforces a special rule: code inside `/internal` can **only** be imported by code within the same parent project.

* **Usage:** Perfect for private, application-specific business logic.
* **Structure:** Typically adopts a layered or domain-driven architecture (see "Layered Architecture" below).

### `/pkg`

**Public Library Code**
Directory for code safe to be imported by *external* applications.

> **Critical Decision Rule:** Before placing a package here, ask: *"Will another project ever need to import this?"*
>* **If No:** It belongs in `/internal`.
>* **If Yes:** It belongs in `/pkg`.


**Note:** Your specific database client or third-party service wrappers (e.g., Cloudinary) usually belong in `/internal` as they are implementation details of your specific service.

---

## 2. Layered Architecture (Inside `/internal`)

Within `/internal`, code is organized into layers to separate concerns.

```text
/internal
├── /domain     # Core data structures (Pure Go)
├── /repository # Data access / Persistence
├── /service    # Business logic
└── /api        # HTTP/gRPC handlers

```

### A. `/domain` (or `/model`)

* **Content:** Plain Go structs representing business entities (e.g., `User`, `Product`).
* **Dependencies:** **None.** It should not depend on other layers.

### B. `/repository` (or `/store  or /storage`)

* **Content:** Data persistence logic. Abstracts the database (PostgreSQL, MongoDB, etc.).
* **Responsibilities:** Defines interfaces (e.g., `UserRepository`) and concrete implementations.
* **Rule:** Business logic should depend on the *interface*, not the concrete implementation.

### C. `/service`

* **Content:** Core business logic.
* **Responsibilities:** Orchestrates operations. It validates data, calls `repository` methods to fetch/store data, and executes domain rules (e.g., sending emails after creation).

### D. `/api` (or `/handler`)

* **Content:** Input/Output handling (HTTP/gRPC).
* **Responsibilities:** Decodes requests, calls `service` layer methods, and encodes responses.
* **Rule:** No business logic allowed.

---

## 3. Auxiliary Directories

### `/api`

* **Content:** API contract files.
* **Examples:** OpenAPI specifications (`.yaml`), Protobuf definitions (`.proto`).
* **Distinction:** distinct from `/internal/api` (which contains the actual Go handler implementation).

### `/configs`

* **Content:** Configuration files with default values.
* **Example:** `config.yaml`.

### `/scripts`

* **Content:** Helper scripts for building, testing, or deploying.

---

## 4. Configuration & Secrets

Use a hybrid approach: **Files** for defaults, **Environment Variables** for secrets.

**1. Default Config (`/configs/config.yaml`)**
*Contains non-sensitive defaults.*

```yaml
server:
  port: "8080"
database:
  host: "localhost"
  port: "5432"
  user: "myuser"
  dbname: "mydatabase"

```

**2. Secrets**

* **Storage:** Environment variables (e.g., DB passwords, JWT keys).
* **Development:** Use a `.env` file (ensure this is added to `.gitignore`).

---

## 5. Practical Example: User Service

### Logic Flow (`/cmd/user-api/main.go`)

1. **Load Configuration:** Read `config.yaml` and override with environment variables. Exit if secrets are missing.
2. **Initialize Dependencies:** Connect to Database, setup external clients.
3. **Dependency Injection:**
* Init **Repository** (pass DB connection).
* Init **Service** (pass Repository + Secrets).
* Init **Handler** (pass Service).


4. **Start Server:** Pass Handler to Router; start listening on config port.

### Final File Structure

```text
/user-service
├── go.mod
├── .env                <-- Local secrets (Gitignored)
├── /cmd/user-api/
│   └── main.go         <-- Entry point
├── /internal/
│   ├── /api/
│   │   ├── handlers.go <-- HTTP Handlers
│   │   └── router.go
│   ├── /config/
│   │   └── config.go
│   ├── /cloudinary/    <-- Internal integration
│   │   └── client.go
│   ├── /service/
│   │   └── user_service.go
│   ├── /repository/
│   │   └── user_repository.go
│   └── /domain/
│       └── user.go     <-- Pure structs
├── /api/
│   └── openapi.yaml    <-- API Contract
└── /configs/
    └── config.yaml     <-- Default config

```

---

## 6. Key Principles

1. **Dependency Injection:** Wire components together in `main`. This keeps code decoupled.
2. **Depend on Interfaces:** Services should interact with Repository *interfaces*, not concrete types. This enables easy mocking for unit tests.
3. **Clear Boundaries:** Do not let logic leak. HTTP logic stays in `/api`; SQL logic stays in `/repository`; Business rules stay in `/service`.

```

```