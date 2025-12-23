# Project Portfolio Golang

Aplikasi web portfolio berbasis Golang dengan arsitektur clean architecture, RESTful API, dan PostgreSQL database.

## 🚀 Fitur

- ✅ RESTful API dengan Go Chi Router
- ✅ Clean Architecture (Handler, Service, Repository)
- ✅ PostgreSQL Database dengan pgx driver
- ✅ Validasi input yang ketat
- ✅ Zap Logger untuk logging
- ✅ Unit Testing dengan coverage >50%
- ✅ HTML Template Rendering
- ✅ Responsive Design

## 📁 Struktur Project

```
project-app-portfolio-golang-nama/
├── cmd/app/main.go          # Entry point
├── internal/
│   ├── handler/             # HTTP handlers
│   ├── service/             # Business logic
│   ├── repository/          # Database operations
│   ├── model/               # Data models
│   ├── dto/                 # Data transfer objects
│   └── util/                # Utilities
├── config/                  # Configuration
├── pkg/logger/              # Logger setup
├── templates/               # HTML templates
├── static/                  # CSS, JS, images
├── migrations/              # SQL migrations
└── tests/                   # Unit tests
```

## 🛠️ Tech Stack

- **Backend**: Go 1.21+
- **Router**: go-chi/chi v5
- **Database**: PostgreSQL 15+
- **Driver**: jackc/pgx/v5
- **Logger**: uber-go/zap
- **Environment**: godotenv

## 📦 Installation

### 1. Clone Repository

```bash
git clone https://github.com/username/project-app-portfolio-golang-nama.git
cd project-app-portfolio-golang-nama
```

### 2. Install Dependencies

```bash
go mod download
# atau
make deps
```

### 3. Setup Database

#### Menggunakan Docker:
```bash
make docker-up
```

#### Atau install PostgreSQL manual dan create database:
```bash
createdb portfolio_db
```

### 4. Setup Environment Variables

```bash
cp .env.example .env
```

Edit `.env` sesuai konfigurasi database Anda:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=yourpassword
DB_NAME=portfolio_db
DB_SSLMODE=disable

SERVER_PORT=8080
SERVER_HOST=localhost

LOG_LEVEL=info
```

### 5. Run Migrations

```bash
make migrate-up
```

### 6. Run Application

```bash
make run
# atau
go run cmd/app/main.go
```

Server akan berjalan di `http://localhost:8080`

## 🧪 Testing

### Run All Tests

```bash
make test
```

### Run Tests with Coverage

```bash
make coverage
```

Coverage report akan di-generate di `coverage.html`

## 📡 API Endpoints

### Users

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/users` | Create user |
| GET | `/api/v1/users` | Get all users |
| GET | `/api/v1/users/{id}` | Get user by ID |
| PUT | `/api/v1/users/{id}` | Update user |
| DELETE | `/api/v1/users/{id}` | Delete user |

### Projects

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/projects` | Create project |
| GET | `/api/v1/projects` | Get all projects |
| GET | `/api/v1/projects/{id}` | Get project by ID |
| GET | `/api/v1/projects/user/{userId}` | Get projects by user |
| PUT | `/api/v1/projects/{id}` | Update project |
| DELETE | `/api/v1/projects/{id}` | Delete project |

### Example Request

#### Create User

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "bio": "Full Stack Developer",
    "github_url": "https://github.com/johndoe",
    "linkedin_url": "https://linkedin.com/in/johndoe"
  }'
```

#### Create Project

```bash
curl -X POST http://localhost:8080/api/v1/projects \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "title": "Portfolio Website",
    "description": "Personal portfolio built with Go",
    "tech_stack": "Go, PostgreSQL, HTML, CSS",
    "github_url": "https://github.com/johndoe/portfolio",
    "start_date": "2024-01-01",
    "end_date": "2024-12-31"
  }'
```

## 🎨 Frontend Pages

- **Home** (`/`) - Landing page dengan profil dan recent projects
- **Projects** (`/projects`) - Daftar semua projects
- **About** (`/about`) - Halaman about/profil detail

## 📝 Development

### Build Binary

```bash
make build
```

Binary akan tersedia di `bin/portfolio`

### Clean Build Artifacts

```bash
make clean
```

## 🧹 Code Quality

Project ini mengikuti:
- ✅ Go idiomatik code style
- ✅ Clean Architecture principles
- ✅ SOLID principles
- ✅ Error handling yang konsisten
- ✅ Comprehensive logging
- ✅ Input validation

## 📊 Test Coverage

Target coverage minimal: **50%**

Untuk melihat coverage:
```bash
make coverage
```

## 🐳 Docker Support

Start PostgreSQL dengan Docker:
```bash
make docker-up
```

Stop PostgreSQL:
```bash
make docker-down
```

## 🤝 Contributing

1. Fork repository
2. Create feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to branch (`git push origin feature/AmazingFeature`)
5. Open Pull Request

## 📄 License

This project is licensed under the MIT License.

## 👤 Author

**Your Name**
- GitHub: [@yourusername](https://github.com/yourusername)
- LinkedIn: [Your Name](https://linkedin.com/in/yourname)

## 🙏 Acknowledgments

- Go Chi Router
- PostgreSQL
- Uber Zap Logger
- All contributors

---

**Happy Coding! 🚀**