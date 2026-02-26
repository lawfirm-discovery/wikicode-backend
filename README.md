# WikiCode Backend

Go/Gin API server for WikiCode - a collaborative code platform with AI assistance and revenue sharing.

## Features

- 🔐 JWT Authentication with bcrypt password hashing
- 📦 Project and branch management
- 👥 Team collaboration with role-based access control
- 🤖 AI code generation and modification (stub implementation)
- 🐳 Docker sandbox environment for code execution
- 💰 Revenue tracking and distribution system
- 🗳️ Governance proposals and voting
- 📊 Contribution tracking and scoring

## Tech Stack

- **Backend**: Go 1.23, Gin framework
- **Database**: PostgreSQL 16
- **Cache**: Redis 7
- **Authentication**: JWT with golang-jwt/jwt/v5
- **Password Hashing**: bcrypt
- **Containerization**: Docker & Docker Compose
- **Sandbox**: Docker SDK for Go

## Quick Start

### Prerequisites

- Go 1.23+
- Docker & Docker Compose
- GitHub CLI (for repository creation)

### 1. Clone and Setup

```bash
cd /home/ubuntu/.openclaw/workspace/wikicode-backend
```

### 2. Start Infrastructure

```bash
# Start PostgreSQL and Redis
docker-compose up -d

# Wait for services to be ready
docker-compose logs postgres
docker-compose logs redis
```

### 3. Environment Configuration

```bash
# Copy environment template
cp .env.example .env

# Edit environment variables (optional for local development)
# The defaults work for local development
```

### 4. Install Dependencies

```bash
go mod download
go mod tidy
```

### 5. Run the Server

```bash
# Development mode
go run cmd/server/main.go

# Or build and run
go build -o wikicode-backend cmd/server/main.go
./wikicode-backend
```

The server will start on `http://localhost:4000`

## API Endpoints

### Health Check
- `GET /health` - Service health status

### Authentication
- `POST /api/auth/register` - User registration
- `POST /api/auth/login` - User login
- `GET /api/auth/me` - Get current user (requires JWT)

### Projects
- `GET /api/projects` - List projects (with pagination)
- `POST /api/projects` - Create project (requires JWT)
- `GET /api/projects/:id` - Get project details
- `PUT /api/projects/:id` - Update project (requires JWT)
- `GET /api/projects/:id/branches` - List project branches
- `POST /api/projects/:id/branches` - Create branch (requires JWT)
- `GET /api/projects/:id/members` - List project members
- `POST /api/projects/:id/members` - Add member (requires JWT)

### AI Services (Stub Implementation)
- `POST /api/ai/generate` - Generate code from prompt (requires JWT)
- `POST /api/ai/modify` - Modify code with instruction (requires JWT)

### Sandbox Management
- `POST /api/sandbox/create` - Create development sandbox (requires JWT)
- `GET /api/sandbox/:id/status` - Get sandbox status (requires JWT)
- `GET /api/sandbox/:id/preview` - Get preview URL (requires JWT)

## Database Schema

The database consists of 8 main tables:

- **users** - User accounts and profiles
- **projects** - Project information and metadata
- **branches** - Development branches for projects
- **contributions** - User contributions tracking
- **revenues** - Revenue records for projects
- **revenue_distributions** - Revenue sharing calculations
- **governance_proposals** - Community governance and voting
- **project_members** - Project membership and roles

## Development

### Database Migration

The database schema is automatically applied when PostgreSQL starts via Docker Compose. The migration files are in `/migrations/`.

### Testing the API

```bash
# Health check
curl http://localhost:4000/health

# Register user
curl -X POST http://localhost:4000/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","username":"testuser","password":"password123"}'

# Login
curl -X POST http://localhost:4000/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'

# Use the JWT token from login response for authenticated endpoints
```

### Docker Build

```bash
# Build Docker image
docker build -t wikicode-backend .

# Run with Docker
docker run -p 4000:4000 --env-file .env wikicode-backend
```

## Configuration

Environment variables (see `.env.example`):

- `DATABASE_URL` - PostgreSQL connection string
- `REDIS_URL` - Redis connection string  
- `JWT_SECRET` - Secret key for JWT token signing
- `PORT` - Server port (default: 4000)
- `GIN_MODE` - Gin mode (debug/release)

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Architecture

```
wikicode-backend/
├── cmd/server/           # Application entry point
├── internal/
│   ├── api/             # HTTP handlers and routing
│   ├── model/           # Data models and DTOs
│   └── sandbox/         # Docker sandbox management
├── migrations/          # Database schema migrations
├── docker-compose.yml   # Development infrastructure
├── Dockerfile          # Production container build
└── README.md           # This file
```

## Roadmap

- [ ] Integrate real AI services (OpenAI, Anthropic Claude)
- [ ] Implement WebSocket for real-time collaboration
- [ ] Add comprehensive test suite
- [ ] Implement file system management for projects
- [ ] Add metrics and monitoring
- [ ] Implement rate limiting
- [ ] Add API documentation with Swagger/OpenAPI
- [ ] Implement background job processing
- [ ] Add email notifications
- [ ] Implement OAuth integration (GitHub, Google)

## Support

For support and questions, please open an issue in the GitHub repository.