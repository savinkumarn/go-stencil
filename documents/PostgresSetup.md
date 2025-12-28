# PostgreSQL Setup with Docker

This guide provides step-by-step instructions for setting up a local PostgreSQL database using Docker for the Go-Stencil project.

## Prerequisites

- Docker installed and running on your system
- Basic familiarity with command line/terminal

## Setup Steps

### 1. Pull PostgreSQL Docker Image

Pull the PostgreSQL 14.5 image from Docker Hub:

```bash
docker pull postgres:14.5
```

This downloads the official PostgreSQL 14.5 image to your local machine.

### 2. Run PostgreSQL Container

Start a PostgreSQL container with the following configuration:

```bash
docker run --name local-postgres -e POSTGRES_PASSWORD=password -d -p 5432:5432 postgres
```

**Parameters explained:**
- `--name local-postgres`: Names the container "local-postgres" for easy reference
- `-e POSTGRES_PASSWORD=password`: Sets the password for the default `postgres` superuser
- `-d`: Runs the container in detached mode (background)
- `-p 5432:5432`: Maps port 5432 on your host to port 5432 in the container
- `postgres`: The image to use

**Note:** The container will start automatically and PostgreSQL will be accessible at `localhost:5432`.

### 3. Access the PostgreSQL Container

Connect to the running container's bash shell:

```bash
docker exec -it local-postgres /bin/bash
```

**Parameters explained:**
- `-it`: Interactive terminal mode
- `local-postgres`: The container name
- `/bin/bash`: The shell to execute

You should now be inside the container's shell.

### 4. Connect to PostgreSQL

From within the container, connect to PostgreSQL using the `psql` client:

```bash
psql -U postgres
```

**Parameters explained:**
- `-U postgres`: Connect as the `postgres` superuser

You should now see the PostgreSQL prompt: `postgres=#`

### 5. Create Application User

Create a dedicated database user for the application:

```sql
CREATE USER zophy WITH PASSWORD 'password';
```

**Best Practice:** In production environments, use a strong, unique password and store it securely (e.g., environment variables, secrets manager).

### 6. Create Application Database

Create the application database and assign the user as owner:

```sql
CREATE DATABASE hospitalmgmtdb OWNER zophy;
```

This creates a database named `hospitalmgmtdb` with `zophy` as the owner, granting full privileges.

## Verification

To verify the setup:

1. List all databases:
   ```sql
   \l
   ```

2. Verify the user exists:
   ```sql
   \du
   ```

3. Connect to the new database:
   ```sql
   \c hospitalmgmtdb
   ```

4. Exit psql:
   ```sql
   \q
   ```

5. Exit the container:
   ```bash
   exit
   ```

## Connection Details

Use these details to connect your Go application to the database:

- **Host:** `localhost`
- **Port:** `5432`
- **Database:** `hospitalmgmtdb`
- **User:** `zophy`
- **Password:** `password`

**Connection String Example:**
```
postgres://zophy:password@localhost:5432/hospitalmgmtdb?sslmode=disable
```

## Useful Docker Commands

### Stop the PostgreSQL container:
```bash
docker stop local-postgres
```

### Start the PostgreSQL container:
```bash
docker start local-postgres
```

### Remove the PostgreSQL container:
```bash
docker rm -f local-postgres
```

### View container logs:
```bash
docker logs local-postgres
```

### View running containers:
```bash
docker ps
```

## Troubleshooting

### Port Already in Use
If port 5432 is already in use, you can:
1. Stop the conflicting service
2. Use a different port: `-p 5433:5432` (then connect to `localhost:5433`)

### Permission Denied
If you encounter permission errors when running Docker commands, you may need to:
- Run commands with `sudo` (Linux/Mac)
- Ensure your user is in the `docker` group
- Run Docker Desktop as administrator (Windows)

### Container Won't Start
Check the logs for error messages:
```bash
docker logs local-postgres
```

## Security Notes

- The passwords in this guide (`password`) are for local development only
- Never use default passwords in production environments
- Consider using Docker volumes to persist data: `-v postgres-data:/var/lib/postgresql/data`
- In production, use proper network isolation and secrets management

## PostgreSQL Driver

This project uses **pgx** (`github.com/jackc/pgx/v5`), a high-performance PostgreSQL driver for Go.

### Why pgx?

- **Better Performance**: Faster than lib/pq with lower memory usage
- **Native PostgreSQL Support**: Full support for PostgreSQL-specific features
- **Advanced Connection Pooling**: Built-in connection pool with pgxpool
- **Type Safety**: Comprehensive PostgreSQL type support
- **Active Development**: Regularly updated with new PostgreSQL features

### Installation

The pgx driver is already included in the project dependencies:

```bash
go get github.com/jackc/pgx/v5/stdlib
```

The project uses pgx through the standard `database/sql` interface for compatibility and ease of use.

## Next Steps

1. ✅ PostgreSQL driver installed (pgx v5)
2. ✅ Database connection utilities created in the `da` module
3. ✅ Connection pooling configured
4. Implement database migrations (if needed)
5. Create additional database tables as required
