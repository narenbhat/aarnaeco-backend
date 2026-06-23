# Coolify Production Deployment Guide

This guide details how to deploy the B2B platform—consisting of the Go Backend (`B2B-back`), React Frontend (`b2b-frontend`), PostgreSQL, and Redis Cache—onto a Virtual Private Server (VPS) using [Coolify](https://coolify.io/).

---

## Prerequisites
1. **VPS with Coolify**: Coolify installed on a clean VPS running Ubuntu or another supported Linux distribution.
2. **DNS Configurations**: Point your custom domains to the VPS public IP address via DNS `A` records:
   - `api.yourdomain.com` (for the backend API)
   - `app.yourdomain.com` (for the frontend React SPA)
3. **Repository Access**: Ensure Coolify has access to your Git provider (GitHub, GitLab, etc.) to fetch `B2B-back` and `b2b-frontend`.

---

## Architecture: Decoupled Production Services (Recommended)

For production, it is highly recommended to separate stateful database services from stateless applications. This allows Coolify to perform automatic daily backups, manage connection pools, and monitor database health independently.

```
                    +------------------------------------+
                    |             Caddy/Nginx            |
                    |           (Coolify Proxy)          |
                    +---------+----------------+---------+
                              |                |
             (api.yourdomain.com)            (app.yourdomain.com)
                              |                |
                              v                v
                    +---------+--------+  +----+-------------+
                    |     B2B-back     |  |   b2b-frontend   |
                    |    (Go Server)   |  |   (Static SPA)   |
                    +----+--------+----+  +------------------+
                         |        |
         (Private network)        (Private network)
                         v        v
                    +----+---+  +-+------+
                    |Postgres|  | Redis  |
                    |  (DB)  |  |(Cache) |
                    +--------+  +--------+
```

---

## Step-by-Step Deployment Setup

### Step 1: Spin Up the Databases in Coolify
1. In the Coolify Dashboard, select your **Project** and **Environment** (e.g. `production`).
2. Click **+ New Resource** and select **PostgreSQL**.
   - **Name**: `b2b-postgres`
   - **Username**: `postgres`
   - **Database Name**: `b2b_backend_db`
   - **Password**: Provide a strong, randomly generated password.
   - **Expose Publicly**: Disable (highly recommended; keep it secure inside the internal Docker network).
   - Click **Deploy**.
3. Click **+ New Resource** again and select **Redis**.
   - **Name**: `b2b-redis`
   - **Password**: Provide a strong, randomly generated password.
   - **Expose Publicly**: Disable.
   - Click **Deploy**.

> [!NOTE]
> Once deployed, copy the **Internal Connection String** or **Service Name** for both databases from their respective pages in Coolify (e.g., `postgresql://postgres:password@b2b-postgres:5432/b2b_backend_db` and `redis://default:password@b2b-redis:6379`).

---

### Step 2: Deploy the Backend API (`B2B-back`)
1. Click **+ New Resource** -> select **Application** -> select **Private Repository** (link your GitHub/GitLab account if you haven't already).
2. Choose the `B2B-back` repository and your production branch (e.g. `main`).
3. Set the **Build Pack** to `Dockerfile`.
4. In the **Domains** input, enter: `https://api.yourdomain.com`. Coolify will automatically set up free Let's Encrypt SSL certificates.
5. In the **Environment Variables** tab, add the following production variables:
   - `APP_ENV`: `production`
   - `PORT`: `8080` (Coolify will automatically map incoming port 80/443 traffic to this port)
   - `DB_HOST`: `b2b-postgres` (or the internal service DNS name of your Coolify PostgreSQL instance)
   - `DB_PORT`: `5432`
   - `DB_USER`: `postgres`
   - `DB_PASSWORD`: `<your-postgres-password>`
   - `DB_NAME`: `b2b_backend_db`
   - `REDIS_HOST`: `b2b-redis` (or the internal service DNS name of your Coolify Redis instance)
   - `REDIS_PORT`: `6379`
   - `REDIS_PASSWORD`: `<your-redis-password>`
   - `JWT_SECRET`: `<secure-random-32+-character-string>`
6. Click **Deploy**.

---

### Step 3: Database Migrations and Seeding (Automated)
No manual action is required for database schema initialization or seeding.

The backend application's Docker container is configured to automatically download and run `golang-migrate` on container startup. When the backend container boots up, it automatically executes all SQL migration scripts in `./migrations` to initialize tables and seed the default roles, permissions, and superadmin account, followed by GORM's structural auto-migrations.

Any subsequent updates to migration SQL files will automatically apply on the next deployment build/restart.

---

### Step 4: Deploy the Frontend (`b2b-frontend`)
1. Click **+ New Resource** -> select **Application** -> select **Private Repository**.
2. Select the `b2b-frontend` repository and the production branch.
3. Set the **Build Pack** to `Dockerfile`.
4. In the **Domains** input, enter: `https://app.yourdomain.com`.
5. Under the **Environment Variables** tab, define the build parameter for Vite:
   - **Key**: `VITE_API_BASE_URL`
   - **Value**: `https://api.yourdomain.com/api/v1`
   - **Crucial**: Check the **Build-time variable** checkbox (Vite loads configurations during production asset building, not at runtime).
6. Click **Deploy**.

---

## Post-Deployment Verification

1. **Verify Backend Health**: Visit `https://api.yourdomain.com/health` (or your health endpoint) in your browser. It should respond successfully.
2. **Access App Portal**: Load `https://app.yourdomain.com` in your browser. The login page should render.
3. **Admin Sign-in**: Log in with the default admin account:
   - **Email**: `superadmin@b2b-backend.com`
   - **Password**: `SuperPassword@2026`
4. **Operation Check**: Navigate to your profile settings page and submit a test edit to confirm dynamic DB writes are working.

---

## Troubleshooting Common Production Setup Issues

### CORS Policy Errors
If the browser console displays `blocked by CORS policy` during API calls:
- Make sure `VITE_API_BASE_URL` ends with `/api/v1` and utilizes `https://` (since the frontend runs on HTTPS, non-secure `http` API requests will be blocked by mixed-content browser policies).
- Verify the backend container has successfully loaded `APP_ENV=production` so it whitelist-enables correct production CORS origins.

### Backend Connection Errors
If your backend logs report connection timeouts to the DB or Cache:
- Confirm that the database resources (`postgres`, `redis`) and applications are placed within the same Coolify **Project** and **Environment** so they share the same internal bridge network.
