# Findomax API Documentation

## Base URL
```
http://localhost:8080/api
```

## Authentication

All authenticated endpoints require a JWT token in the Authorization header:
```
Authorization: Bearer <access_token>
```

### Register
Create a new user account.

**Endpoint:** `POST /auth/register`

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123!",
  "first_name": "John",
  "last_name": "Doe",
  "phone": "+33612345678",
  "preferred_language": "fr"
}
```

**Response (201):**
```json
{
  "message": "Registration successful",
  "user": {
    "id": 1,
    "email": "user@example.com",
    "role": "user",
    "first_name": "John",
    "last_name": "Doe",
    "created_at": "2024-01-01T00:00:00Z"
  },
  "access_token": "eyJhbGc...",
  "refresh_token": "eyJhbGc..."
}
```

### Login
Authenticate with email and password.

**Endpoint:** `POST /auth/login`

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123!"
}
```

**Response (200):**
```json
{
  "message": "Login successful",
  "user": { ... },
  "access_token": "eyJhbGc...",
  "refresh_token": "eyJhbGc..."
}
```

### Request OTP (Admin/Police)
Request an OTP code for admin or police login.

**Endpoint:** `POST /auth/request-otp`

**Request Body:**
```json
{
  "email": "admin@findomax.com",
  "role": "admin"
}
```

**Response (200):**
```json
{
  "message": "OTP sent to your email"
}
```

### Verify OTP
Verify the OTP code and receive JWT tokens.

**Endpoint:** `POST /auth/verify-otp`

**Request Body:**
```json
{
  "email": "admin@findomax.com",
  "code": "123456"
}
```

**Response (200):**
```json
{
  "message": "Login successful",
  "user": { ... },
  "access_token": "eyJhbGc...",
  "refresh_token": "eyJhbGc..."
}
```

## Announcements

### List Announcements
Get a paginated list of announcements with optional filters.

**Endpoint:** `GET /announcements`

**Query Parameters:**
- `type` (string): Filter by type ("lost" or "found")
- `category` (string): Filter by category
- `country` (string): Filter by country
- `city` (string): Filter by city
- `neighborhood` (string): Filter by neighborhood
- `deposited_police` (boolean): Filter items deposited at police
- `promoted` (boolean): Only promoted items
- `latitude` (number): Center latitude for radius search
- `longitude` (number): Center longitude for radius search
- `radius_km` (number): Search radius in kilometers
- `page` (number): Page number (default: 1)
- `per_page` (number): Items per page (default: 20, max: 100)
- `sort_by` (string): Sort field ("created_at", "promoted", "distance")
- `sort_order` (string): Sort order ("asc" or "desc")

**Example:**
```bash
GET /announcements?type=lost&city=Paris&latitude=48.8566&longitude=2.3522&radius_km=10&page=1
```

**Response (200):**
```json
{
  "announcements": [
    {
      "id": 1,
      "type": "lost",
      "title": "Lost iPhone 14 Pro",
      "description": "Black iPhone 14 Pro lost near Central Park",
      "category": "electronics",
      "country": "France",
      "city": "Paris",
      "location": {
        "lat": 48.8566,
        "lng": 2.3522
      },
      "images": ["https://minio.../image1.jpg"],
      "contact_phone": "****5678",
      "contact_email": "us***@example.com",
      "promoted": true,
      "promoted_until": "2024-02-01T00:00:00Z",
      "created_at": "2024-01-01T00:00:00Z"
    }
  ],
  "total": 42,
  "page": 1,
  "per_page": 20,
  "total_pages": 3
}
```

### Create Announcement
Create a new lost or found item announcement.

**Endpoint:** `POST /announcements`

**Authentication:** Required for "lost" items, optional for "found" (if guest posts enabled)

**Request Body:**
```json
{
  "type": "lost",
  "title": "Lost iPhone 14 Pro",
  "description": "Black iPhone 14 Pro lost near Central Park on January 15th",
  "category": "electronics",
  "country": "France",
  "city": "Paris",
  "neighborhood": "16th arrondissement",
  "address": "Near Eiffel Tower",
  "latitude": 48.8584,
  "longitude": 2.2945,
  "lost_found_date": "2024-01-15T14:30:00Z",
  "images": ["https://minio.../image1.jpg"],
  "documents": [],
  "contact_phone": "+33612345678",
  "contact_email": "user@example.com"
}
```

**Response (201):**
```json
{
  "message": "Announcement created successfully",
  "announcement": { ... }
}
```

### Get Announcement Details
Get details of a specific announcement.

**Endpoint:** `GET /announcements/:id`

**Response (200):**
```json
{
  "id": 1,
  "type": "lost",
  "status": "active",
  "title": "Lost iPhone 14 Pro",
  ...
}
```

### Update Announcement
Update an existing announcement (owner or admin only).

**Endpoint:** `PUT /announcements/:id`

**Authentication:** Required

**Request Body:**
```json
{
  "title": "Updated title",
  "description": "Updated description",
  "images": ["new-image-url.jpg"]
}
```

### Mark as Retrieved
Mark an announcement as retrieved (owner or admin only).

**Endpoint:** `PUT /announcements/:id/mark-retrieved`

**Authentication:** Required

**Response (200):**
```json
{
  "message": "Announcement marked as retrieved",
  "announcement": { ... }
}
```

### Promote Announcement
Promote an announcement for better visibility (owner only).

**Endpoint:** `POST /announcements/:id/promote`

**Authentication:** Required

**Request Body:**
```json
{
  "days": 7
}
```

**Response (200):**
```json
{
  "message": "Announcement promoted successfully",
  "announcement": { ... },
  "transaction": {
    "id": 1,
    "amount": 7.0,
    "currency": "USD",
    "status": "completed"
  },
  "promoted_until": "2024-01-08T00:00:00Z"
}
```

### Contact Owner
Send a message to the announcement owner.

**Endpoint:** `POST /announcements/:id/contact`

**Authentication:** Required

**Request Body:**
```json
{
  "name": "Jane Doe",
  "email": "jane@example.com",
  "message": "I think I found your item!"
}
```

## Uploads

### Get Presigned Upload URL
Generate a presigned URL for uploading files to MinIO.

**Endpoint:** `POST /uploads/presign`

**Authentication:** Required

**Request Body:**
```json
{
  "filename": "photo.jpg",
  "content_type": "image/jpeg",
  "folder": "images"
}
```

**Response (200):**
```json
{
  "upload_url": "https://minio.../presigned-url",
  "file_url": "https://minio.../findomax/images/2024/01/01/uuid.jpg",
  "filename": "images/2024/01/01/uuid.jpg",
  "expires_in": 900
}
```

**Usage:**
1. Get presigned URL from backend
2. Upload file directly to MinIO using PUT request
3. Use `file_url` in announcement

## Police Endpoints

### Add Police Note
Add an official police note to an announcement (verified police/admin only).

**Endpoint:** `POST /police/announcements/:id/note`

**Authentication:** Required (Police/Admin)

**Request Body:**
```json
{
  "note": "Item verified and catalogued. Reference: P12345"
}
```

### Mark as Deposited
Mark item as deposited at a police office.

**Endpoint:** `POST /police/announcements/:id/deposited`

**Authentication:** Required (Police/Admin)

**Request Body:**
```json
{
  "police_office_id": 1
}
```

### Get Police Offices
List all active police offices.

**Endpoint:** `GET /police/offices`

**Query Parameters:**
- `country` (string): Filter by country
- `city` (string): Filter by city

**Response (200):**
```json
[
  {
    "id": 1,
    "name": "Paris Central Police Station",
    "code": "PARIS-001",
    "country": "France",
    "city": "Paris",
    "address": "1 Rue de la Cité, 75001 Paris",
    "location": {
      "lat": 48.8566,
      "lng": 2.3488
    },
    "phone": "+33 1 23 45 67 89",
    "email": "paris-central@police.fr",
    "working_hours": "Mon-Sun: 24/7"
  }
]
```

## Error Responses

All endpoints may return the following error responses:

### 400 Bad Request
```json
{
  "error": "Invalid request parameters"
}
```

### 401 Unauthorized
```json
{
  "error": "Authorization header required"
}
```

### 403 Forbidden
```json
{
  "error": "Insufficient permissions"
}
```

### 404 Not Found
```json
{
  "error": "Resource not found"
}
```

### 429 Too Many Requests
```json
{
  "error": "Rate limit exceeded. Please try again later."
}
```

### 500 Internal Server Error
```json
{
  "error": "Internal server error"
}
```
