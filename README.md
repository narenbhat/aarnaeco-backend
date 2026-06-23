# B2B Enterprise Backend Application

A production-ready, enterprise-grade Golang backend implementing Clean Architecture, Domain-Driven Design (DDD), and role-based access control (RBAC).

---

## Architecture Overview
This application follows the **Clean Architecture** and **SOLID** patterns:
- **Domain Layer (`internal/domain`)**: Contains core enterprise business entities and repository contracts. Strictly dependency-free.
- **Application Layer (`internal/application`)**: Orchestrates user requests, data transfers (DTOs), and core transactions.
- **Interfaces Layer (`internal/interfaces`)**: Exposes REST endpoints (using Gin) and handles request validations and HTTP controllers.
- **Infrastructure Layer (`internal/infrastructure`)**: Integrates database connections, cache systems (Redis), and email providers.

---

## Features
- **Authentication**: JWT validation, secure cookies, Refresh Token rotation, and Redis-based Token Blacklisting (logout).
- **Security**: Account lockout after 5 consecutive failed logins, password complexity validation, CORS headers, secure HTTP frames, and token-bucket Rate Limiting.
- **Authorization**: Granular Permission-based access control (RBAC) supporting multiple roles:
  - `SUPER_ADMIN`: Full access to users, roles, permissions, and audit logs.
  - `ADMIN`: Manage users, update user states.
  - `USER`: Read/write own profile only.
- **Audit Logging**: Asynchronously logs all state-changing API transactions directly into the `audit_logs` table.

---

## Technologies
- **Golang** (1.22+)
- **PostgreSQL** (Gorm)
- **Redis**
- **Docker & Docker Compose**
- **Viper** (Configuration management)
- **Zap Logger** (Structured JSON Logging)

---

## Getting Started

### Prerequisites
Make sure you have the following installed:
- Docker and Docker Compose
- Golang (if running locally without Docker)

### Run with Docker Compose (Recommended)
1. Build and boot all containers (App, Postgres, Redis):
   ```bash
   make docker-up
   ```
2. The server will start and listen on port `8080`.
3. Stop the containers:
   ```bash
   make docker-down
   ```

### Run Locally (Without Docker)
1. Boot Postgres and Redis on your machine.
2. Setup environment variables in the [.env](file:///.env) file:
   ```env
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=password
   DB_NAME=b2b_backend_db
   REDIS_HOST=localhost
   REDIS_PORT=6379
   ```
3. Run migrations and start the server:
   ```bash
   make run
   ```

---

## Seed Data & Credentials
Upon first start or database migration, the following resources are seeded:
- **Default Super Admin**:
  - **Email**: `superadmin@b2b-backend.com`
  - **Password**: `SuperPassword@2026`
- **Default Roles**: `SUPER_ADMIN`, `ADMIN`, `USER`
- **Default Permissions**: `CREATE_USER`, `READ_USER`, `UPDATE_USER`, `DELETE_USER`, `MANAGE_ROLES`, `MANAGE_PERMISSIONS`, `VIEW_AUDIT_LOGS`

---

## Running Tests
Run unit and integration tests with coverage details:
```bash
make test
```

---

## API Endpoints List

### Authentication APIs
- `POST /api/v1/auth/register` - Create standard user.
- `POST /api/v1/auth/login` - Authenticates user, returns tokens.
- `POST /api/v1/auth/logout` - Blacklists current access token (Auth required).
- `POST /api/v1/auth/refresh` - Rotate tokens with refresh token.
- `POST /api/v1/auth/forgot-password` - Trigger reset password email.
- `POST /api/v1/auth/reset-password` - Resets password with valid token.
- `POST /api/v1/auth/change-password` - Change password (Auth required).
- `GET /api/v1/auth/verify-email` - Verifies email with registration token.

### User APIs (Auth required)
- `GET /api/v1/users` - List all users (Admin/SuperAdmin).
- `GET /api/v1/users/{id}` - Fetch user profile (Owner or Admin).
- `POST /api/v1/users` - Create user with custom roles (Admin only).
- `PUT /api/v1/users/{id}` - Update user profile (Owner or Admin).
- `DELETE /api/v1/users/{id}` - Delete user profile (Admin only).

### RBAC & Audit APIs (Auth + Admin/SuperAdmin required)
- `GET /api/v1/roles` - Get all roles.
- `POST /api/v1/roles` - Create custom roles.
- `GET /api/v1/permissions` - Get system permissions.
- `GET /api/v1/audit-logs` - View system audit logs.

---

## Postman Integration
A pre-configured Postman Collection is available at [docs/postman_collection.json](file:///Users/naren/IdeaProjects/B2B-back/docs/postman_collection.json).

### How to use:
1. Open Postman.
2. Click **Import** and select the [postman_collection.json](file:///Users/naren/IdeaProjects/B2B-back/docs/postman_collection.json) file.
3. Once imported, the collection will use the `{{base_url}}` variable pointing to `http://localhost:8080/api/v1`.
4. Triggering the **Login User** request will automatically extract the `access_token` and `refresh_token` from the response payload and set them as variables, making subsequent requests authenticated automatically.

