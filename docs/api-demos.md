# API demonstrations

Replace `8080` if `APP_PORT` differs. These requests assume the backend is running and connected to the initialized MySQL database.

## Register

```http
POST http://localhost:8080/api/auth/register
Content-Type: application/json
```

```json
{
  "name": "Test Student",
  "email": "student@example.com",
  "password": "SecurePassword123"
}
```

New users are assigned the `student` role. Do not send role or status fields as a way to control account permissions.

## Log in

```http
POST http://localhost:8080/api/auth/login
Content-Type: application/json
```

```json
{
  "email": "student@example.com",
  "password": "SecurePassword123"
}
```

Copy the `token` from the successful response. It is an HS256 JWT that expires after 24 hours.

## Read the current user

```http
GET http://localhost:8080/api/auth/me
Authorization: Bearer <JWT_TOKEN>
```

The API retrieves the current account from MySQL on each request. Responses contain no password or password hash. Disabled accounts are rejected even if their previously issued JWT has not expired.
