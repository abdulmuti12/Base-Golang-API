# Go RBAC API - MySQL Without Docker

**Production-ready REST API** with JWT Authentication, RBAC, and Dynamic Menus.


✅ JWT Authentication (HS256)  
✅ Bcrypt Password Hashing  
✅ Role-Based Access Control (RBAC)  
✅ Dynamic Navigation Menu System  
✅ Auto-Migration (GORM)  
✅ Clean Code Architecture  
✅ **MySQL 8.0 (Local - No Docker!)**

##  Quick Start (5 minutes)

### 1. Prerequisites

```bash
# Go 1.21+
go version

# MySQL 8.0+ (local installation, NOT Docker)
mysql --version
mysql -u root -p
```

### 2. Setup MySQL Database

```bash
mysql -u root -p
```

Run these SQL commands:

```sql
CREATE DATABASE go_rbac_api CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER 'rbac_user'@'localhost' IDENTIFIED BY 'rbac_password';
GRANT ALL PRIVILEGES ON go_rbac_api.* TO 'rbac_user'@'localhost';
FLUSH PRIVILEGES;
EXIT;
```

### 3. Configure Project

```bash
cd go-rbac-api-mysql-no-docker
cp .env.example .env
```

Edit `.env`:
```env
DATABASE_URL=root:root@tcp(localhost:3306)/go_rbac_api?charset=utf8mb4&parseTime=True&loc=Local
JWT_SECRET=your-secret-key
```

### 4. Install Dependencies

```bash
go mod download
go mod tidy
```

### 5. Run API Server

```bash
go run ./cmd/api/main.go
```

Expected output:
```
[DB] Connected to MySQL
[DB] Running auto-migrations...
[DB] Admin user created: admin@example.com / admin123
[INFO] Server starting on :8080
```

##  Test the API

### Health Check
```bash
curl http://localhost:8080/health
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"admin123"}'
```

### Response
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "user": {...}
  }
}
```

### Use Token
```bash
TOKEN="<token-from-response>"
curl http://localhost:8080/api/v1/auth/me \
  -H "Authorization: Bearer $TOKEN"
```

## 🗄️ MySQL Setup Guide

### Prerequisites

**Windows:**
- Download MySQL installer: https://dev.mysql.com/downloads/mysql/
- Run installer and choose **Server only**
- Configure port: 3306
- Run as service

**macOS:**
```bash
brew install mysql@8.0
brew services start mysql@8.0
```

**Linux:**
```bash
# Ubuntu/Debian
sudo apt-get install mysql-server

# CentOS/RHEL
sudo yum install mysql-server

# Start service
sudo systemctl start mysql
```

### Verify Installation

```bash
# Should show version
mysql --version

# Should connect successfully
mysql -u root -p
# (hit Enter if no password set)
```

### Create Database

Option 1: Using MySQL CLI (recommended)
```bash
mysql -u root -p -e "CREATE DATABASE go_rbac_api CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
```

Option 2: Interactive
```bash
mysql -u root -p
```
```sql
CREATE DATABASE go_rbac_api CHARACTER SET utf8mb4;
EXIT;
```

### Verify Database Created

```bash
mysql -u root -p -e "SHOW DATABASES;"
# Should show: go_rbac_api
```

##  Configuration

### Environment Variables (.env)

```env
# App
APP_ENV=development
PORT=8080

# JWT
JWT_SECRET=your-secret-key-here
JWT_EXPIRY_HOURS=24

# MySQL Connection String
DATABASE_URL=root:root@tcp(localhost:3306)/go_rbac_api?charset=utf8mb4&parseTime=True&loc=Local
```

### Connection String Options

**With root user (default password):**
```
DATABASE_URL=root:root@tcp(localhost:3306)/go_rbac_api?charset=utf8mb4&parseTime=True&loc=Local
```

**With root user (no password):**
```
DATABASE_URL=root@tcp(localhost:3306)/go_rbac_api?charset=utf8mb4&parseTime=True&loc=Local
```

**With application user:**
```
DATABASE_URL=rbac_user:rbac_password@tcp(localhost:3306)/go_rbac_api?charset=utf8mb4&parseTime=True&loc=Local
```

**Remote MySQL server:**
```
DATABASE_URL=user:password@tcp(mysql.example.com:3306)/go_rbac_api?charset=utf8mb4&parseTime=True&loc=Local
```

##  Default Credentials

| Field | Value |
|-------|-------|
| Email | admin@example.com |
| Password | admin123 |
| Role | admin |

##  Common Tasks

### View Database Tables

```bash
mysql -u root -p go_rbac_api
SHOW TABLES;
```

### View Users

```bash
mysql -u root -p go_rbac_api -e "SELECT id, name, email FROM users;"
```

### View All Data

```bash
mysql -u root -p
USE go_rbac_api;
DESCRIBE users;
SELECT * FROM users;
SELECT * FROM roles;
SELECT * FROM menus;
```

### Reset Admin Password

```bash
# Option 1: Recreate default user (delete user, restart app)
mysql -u root -p go_rbac_api -e "DELETE FROM users WHERE email='admin@example.com';"
# Then run app again to recreate

# Option 2: Keep existing setup
# Use API to change password via endpoint
```

## 🐛 Troubleshooting

### "Connection refused" / "Can't connect to MySQL"

**Check MySQL is running:**
```bash
# Windows: NET START MySQL80
# macOS: mysql.server status
# Linux: sudo systemctl status mysql
```

**Start MySQL:**
```bash
# Windows: NET START MySQL80
# macOS: mysql.server start
# Linux: sudo systemctl start mysql
```

### "Unknown database 'go_rbac_api'"

```bash
mysql -u root -p -e "CREATE DATABASE go_rbac_api CHARACTER SET utf8mb4;"
```

### "Access denied for user 'root'@'localhost'"

**Check your .env DATABASE_URL password matches MySQL root password.**

Or reset MySQL:
```bash
# Linux
sudo mysql
FLUSH PRIVILEGES;
ALTER USER 'root'@'localhost' IDENTIFIED BY 'newpassword';
EXIT;

# macOS with Homebrew
mysql_secure_installation
```

### "Port 3306 already in use"

Change MySQL port in `.env`:
```
DATABASE_URL=root:root@tcp(localhost:3307)/go_rbac_api?charset=utf8mb4&parseTime=True&loc=Local
```

And configure MySQL to listen on port 3307.

### "Port 8080 already in use"

Change port in `.env`:
```
PORT=9000
```

Then visit `http://localhost:9000/health`

## 📚 Project Structure

```
go-rbac-api-mysql-no-docker/
├── cmd/api/main.go              # Entry point
├── internal/
│   ├── domain/                  # Models & interfaces
│   ├── repository/              # Database layer
│   ├── usecase/                 # Business logic
│   ├── handler/                 # HTTP handlers
│   ├── middleware/              # JWT & RBAC
│   └── router/                  # Routes
├── pkg/
│   ├── database/               # MySQL connection
│   ├── jwt/                    # Token generation
│   └── response/               # Response helpers
├── docs/                       # Documentation
├── go.mod                      # Module definition
├── .env.example                # Configuration template
└── README_NO_DOCKER.md         # This file
```

## 🚀 Development Workflow

### 1. Start MySQL (if not running)

```bash
# macOS: mysql.server start
# Linux: sudo systemctl start mysql
# Windows: NET START MySQL80
```

### 2. Check Database

```bash
mysql -u root -p -e "USE go_rbac_api; SHOW TABLES;"
```

### 3. Run API

```bash
go run ./cmd/api/main.go
```

### 4. Test in Another Terminal

```bash
curl http://localhost:8080/health
```

### 5. View Logs

Check MySQL for created data:
```bash
mysql -u root -p go_rbac_api -e "SELECT * FROM users;"
```

## 📖 Documentation

- **SETUP_NO_DOCKER.md** - Detailed MySQL setup guide (this repo)
- **docs/FRONTEND_INTEGRATION_GUIDE.md** - Panduan integrasi frontend + dynamic menu
- **docs/API.md** - API endpoints & examples
- **docs/ARCHITECTURE.md** - Code structure & design
- **docs/FLOWS.md** - Request flow diagrams
- **docs/MYSQL.md** - MySQL-specific details

##  Production Deployment

### Before Production

1. Change `JWT_SECRET` to long random string (32+ chars)
2. Use strong MySQL password
3. Set `APP_ENV=production`
4. Use HTTPS/TLS
5. Configure firewall
6. Regular backups

### Docker Deployment (Optional)

If you later want Docker:
```bash
docker build -t go-rbac-api:v1 .
docker run -e DATABASE_URL=... -e JWT_SECRET=... -p 8080:8080 go-rbac-api:v1
```

### Cloud Deployment

Requires MySQL server on cloud provider:
- AWS RDS for MySQL
- Google Cloud SQL
- Azure Database for MySQL
- DigitalOcean Managed MySQL

Update DATABASE_URL to cloud server address.

## 📝 Environment Variables Reference

| Variable | Default | Notes |
|----------|---------|-------|
| APP_ENV | development | Change to "production" for release |
| PORT | 8080 | API server port |
| JWT_SECRET | change-me-in-production | At least 32 chars in prod |
| DATABASE_URL | (required) | MySQL connection string |

## Verification Checklist

- [ ] Go 1.21+ installed
- [ ] MySQL 8.0+ installed locally
- [ ] Database `go_rbac_api` created
- [ ] .env file created and configured
- [ ] `go mod download` completed
- [ ] `go run ./cmd/api/main.go` starts without errors
- [ ] Health check: `curl http://localhost:8080/health`
- [ ] Can login with admin credentials
- [ ] Tables exist in MySQL

## Next Steps

1. Review **docs/API.md** for endpoints
2. Review **docs/ARCHITECTURE.md** for code structure
3. Test all endpoints
4. Customize for your needs
5. Deploy!

## Support

- Check **SETUP_NO_DOCKER.md** for detailed setup
- Review **docs/** folder for documentation
- Check GitHub issues or documentation

---

**Ready to build!** No Docker required, just MySQL and Go. 🚀

All authentication, RBAC, and dynamic menu features are production-ready!

go run ./cmd/api/main.go
