# 🔍 Findomax - Lost & Found Platform

A comprehensive, modern lost and found platform built with **Go** (backend) and **Nuxt 3** (frontend). Features include multi-language support, geolocation-based search with PostGIS, police integration, announcement promotion system, and secure authentication with JWT and OTP.

## ✨ Features

### Core Features
- 🔐 **Multi-Auth System**: Email/password for users + OTP email authentication for admin/police
- 📍 **Geolocation Search**: PostGIS-powered spatial queries with radius search
- 🎯 **Dual Announcement Types**: Lost & Found items
- ⭐ **Promotion System**: Boost announcements for better visibility
- 👮 **Police Integration**: Official police offices, verified badges, deposited items
- 📧 **Contact System**: Masked email/phone with internal messaging
- 🌍 **Multilingual**: French & English (i18n ready)
- 📱 **Mobile-First**: Responsive design with beautiful UI

### Technical Features
- 🗄️ **PostgreSQL with PostGIS**: Spatial database for location queries
- 📦 **MinIO Storage**: S3-compatible object storage for images
- 🔒 **JWT Authentication**: Secure token-based auth with refresh tokens
- 📨 **Gmail SMTP**: Email service for OTP and password reset
- 🐳 **Docker**: Complete containerization with Docker Compose
- 🎨 **Modern UI**: Tailwind CSS with custom design system

## 🏗️ Architecture

```
findomax/
├── backend/                 # Go backend (Gin + GORM)
│   ├── cmd/api/            # Application entry point
│   ├── internal/
│   │   ├── config/         # Configuration management
│   │   ├── database/       # Database connection & migrations
│   │   ├── models/         # GORM models
│   │   ├── handlers/       # HTTP handlers
│   │   ├── middleware/     # JWT, rate limit, etc.
│   │   ├── services/       # Email, MinIO, search services
│   │   └── utils/          # JWT utilities
│   └── migrations/         # SQL migrations
│
├── frontend/               # Nuxt 3 frontend
│   ├── assets/css/        # Tailwind CSS
│   ├── components/        # Vue components
│   ├── composables/       # Composable functions
│   ├── layouts/           # App layouts
│   ├── locales/           # i18n translations
│   ├── pages/             # Route pages
│   └── stores/            # Pinia state management
│
└── docker-compose.yml     # Docker orchestration
```

## 🚀 Quick Start

### Prerequisites
- Docker & Docker Compose
- Git

### Installation

1. **Clone the repository**
```bash
git clone https://github.com/yourusername/findomax.git
cd findomax
```

2. **Start all services with Docker Compose**
```bash
docker-compose up -d
```

This will start:
- PostgreSQL with PostGIS (port 5432)
- MinIO (port 9000 for API, 9001 for console)
- Backend API (port 8080)
- Frontend (port 3000)

3. **Access the application**
- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080
- **MinIO Console**: http://localhost:9001 (minioadmin/minioadmin)

4. **Default Admin Account** (create manually via SQL):
```sql
-- Connect to PostgreSQL and run:
INSERT INTO users (email, password_hash, role, first_name, is_active, verified_by_admin)
VALUES (
  'admin@findomax.com',
  '$2a$10$...', -- Use bcrypt to hash your password
  'admin',
  'Admin',
  true,
  true
);
```

## 🛠️ Development Setup

### Backend Development (without Docker)

1. **Install Go 1.21+**

2. **Set up PostgreSQL with PostGIS**
```bash
# Install PostgreSQL and PostGIS extension
createdb findomax
psql findomax -c "CREATE EXTENSION postgis;"
```

3. **Set up MinIO locally**
```bash
# Run MinIO
docker run -p 9000:9000 -p 9001:9001 minio/minio server /data --console-address ":9001"
```

4. **Configure environment**
```bash
cd backend
cp .env.example .env
# Edit .env with your configuration
```

5. **Install dependencies & run**
```bash
go mod download
go run cmd/api/main.go
```

### Frontend Development (without Docker)

1. **Install Node.js 20+**

2. **Install dependencies**
```bash
cd frontend
npm install
```

3. **Run development server**
```bash
npm run dev
```

Frontend will be available at http://localhost:3000

## 📋 Environment Variables

### Backend (.env)

```env
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=findomax
DB_PASSWORD=findomax_secure_password
DB_NAME=findomax
DB_SSLMODE=disable

# JWT
JWT_SECRET=your-super-secret-jwt-key-change-in-production
JWT_EXPIRY=24h
REFRESH_TOKEN_EXPIRY=168h

# MinIO
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin
MINIO_BUCKET=findomax
MINIO_USE_SSL=false

# SMTP (Gmail)
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your-email@gmail.com
SMTP_PASSWORD=your-app-password
SMTP_FROM_ADDRESS=your-email@gmail.com
SMTP_FROM_NAME=Findomax

# App
APP_ENV=development
APP_PORT=8080
FRONTEND_URL=http://localhost:3000
```

### Frontend

```env
NUXT_PUBLIC_API_BASE=http://localhost:8080/api
```

## 📡 API Endpoints

### Authentication
```
POST   /api/auth/register              # Register new user
POST   /api/auth/login                 # Login with email/password
POST   /api/auth/request-otp           # Request OTP for admin/police
POST   /api/auth/verify-otp            # Verify OTP code
POST   /api/auth/password-reset-request # Request password reset
POST   /api/auth/password-reset        # Reset password
POST   /api/auth/refresh               # Refresh access token
```

### Announcements
```
GET    /api/announcements              # List announcements (with filters)
GET    /api/announcements/:id          # Get announcement details
POST   /api/announcements              # Create announcement
PUT    /api/announcements/:id          # Update announcement
PUT    /api/announcements/:id/mark-retrieved  # Mark as retrieved
POST   /api/announcements/:id/promote  # Promote announcement
POST   /api/announcements/:id/contact  # Contact owner
```

### Uploads
```
POST   /api/uploads/presign            # Get presigned URL for upload
```

### Police (requires police/admin role)
```
POST   /api/police/announcements/:id/note       # Add police note
POST   /api/police/announcements/:id/deposited  # Mark as deposited
GET    /api/police/offices                      # List police offices
```

## 🔍 API Examples

### Register a New User
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "SecurePass123!",
    "first_name": "John",
    "last_name": "Doe",
    "preferred_language": "fr"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "SecurePass123!"
  }'
```

### Create Lost Item Announcement
```bash
curl -X POST http://localhost:8080/api/announcements \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -d '{
    "type": "lost",
    "title": "Lost iPhone 14 Pro",
    "description": "Black iPhone 14 Pro lost near Central Park",
    "category": "electronics",
    "country": "France",
    "city": "Paris",
    "latitude": 48.8566,
    "longitude": 2.3522,
    "contact_phone": "+33612345678",
    "contact_email": "user@example.com"
  }'
```

### Search Announcements
```bash
# Search by location (radius in km)
curl "http://localhost:8080/api/announcements?latitude=48.8566&longitude=2.3522&radius_km=10"

# Search by type and country
curl "http://localhost:8080/api/announcements?type=lost&country=France&city=Paris"

# Get promoted announcements
curl "http://localhost:8080/api/announcements?promoted=true"
```

### Request OTP (Admin/Police Login)
```bash
curl -X POST http://localhost:8080/api/auth/request-otp \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@findomax.com",
    "role": "admin"
  }'
```

### Verify OTP
```bash
curl -X POST http://localhost:8080/api/auth/verify-otp \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@findomax.com",
    "code": "123456"
  }'
```

## 🗃️ Database Schema

The application uses PostgreSQL with PostGIS for spatial queries. Key tables:

- `users` - User accounts with roles (user/admin/police)
- `announcements` - Lost/found item listings with PostGIS location
- `police_offices` - Police station information
- `transactions` - Promotion payments
- `activities` - Audit logs
- `otp_codes` - OTP authentication codes
- `password_resets` - Password reset tokens

See `backend/migrations/001_initial_schema.sql` for complete schema.

## 🔒 Security Features

- **JWT Authentication**: Secure token-based auth with refresh tokens
- **Password Hashing**: Bcrypt for secure password storage
- **OTP Authentication**: Time-limited one-time passwords for admin/police
- **Rate Limiting**: Protect against brute force attacks
- **CORS**: Configured for frontend-backend communication
- **Contact Privacy**: Masked email/phone numbers
- **Role-Based Access**: Admin, police, and user roles

## 🌍 Production Deployment

### Security Checklist
- [ ] Change `JWT_SECRET` to a strong random value
- [ ] Update database passwords
- [ ] Enable SSL/TLS for all services
- [ ] Configure proper CORS origins
- [ ] Set up SSL certificates (Let's Encrypt)
- [ ] Use environment-specific secrets management
- [ ] Configure backup strategy
- [ ] Set up monitoring and logging
- [ ] Enable rate limiting in production
- [ ] Review and update firewall rules

### Recommended Stack
- **Database**: Managed PostgreSQL with PostGIS (AWS RDS, Google Cloud SQL)
- **Object Storage**: AWS S3 or MinIO cluster
- **Frontend**: Vercel, Netlify, or static hosting
- **Backend**: Docker on VPS, Kubernetes, or container platform
- **Email**: SendGrid, Mailgun, or AWS SES
- **Monitoring**: Sentry, DataDog, or Prometheus

## 📚 Tech Stack

### Backend
- **Language**: Go 1.21
- **Web Framework**: Gin
- **ORM**: GORM
- **Database**: PostgreSQL with PostGIS
- **Storage**: MinIO (S3-compatible)
- **Authentication**: JWT (golang-jwt/jwt)
- **Email**: gomail

### Frontend
- **Framework**: Nuxt 3
- **UI**: Tailwind CSS
- **State Management**: Pinia
- **i18n**: @nuxtjs/i18n
- **Maps**: Leaflet

### Infrastructure
- **Containerization**: Docker & Docker Compose
- **Database**: PostgreSQL 15 + PostGIS 3.3

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📄 License

This project is licensed under the MIT License.

## 👨‍💻 Author

Developed with ❤️ for helping people find their lost items.

## 🙏 Acknowledgments

- PostGIS for spatial database capabilities
- MinIO for S3-compatible storage
- The Go and Vue.js communities

---

**Need help?** Check the [API documentation](docs/API.md) or open an issue on GitHub.
