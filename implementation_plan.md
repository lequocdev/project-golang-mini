# Implementation Plan - JWT Login API

Implement a secure login endpoint using JWT (JSON Web Tokens) and Bcrypt for password verification.

## Proposed Changes

### Configuration
- Add `JWT_SECRET` and `JWT_EXPIRES_HOUR` to [.env](file:///e:/project-golang/first-golang-app/.env).

### Repositories
#### [MODIFY] [user_repository.go](file:///e:/project-golang/first-golang-app/internal/repositories/user_repository.go)
- Add `GetByEmail(email string)` method.

### Models
#### [NEW] [auth.go](file:///e:/project-golang/first-golang-app/internal/models/auth.go)
- Define `LoginRequest` (email, password) and `LoginResponse` (token).

### Utilities
#### [NEW] [auth_utils.go](file:///e:/project-golang/first-golang-app/internal/utils/auth_utils.go)
- `GenerateToken`: Create JWT tokens.
- `ComparePassword`: Verify Bcrypt hashes.
- `HashPassword`: (Optional but useful for registration).

### Services
#### [NEW] [auth_service.go](file:///e:/project-golang/first-golang-app/internal/services/auth_service.go)
- `Login`: Verify user, check password, return token.

### Controllers
#### [NEW] [auth_controller.go](file:///e:/project-golang/first-golang-app/internal/controllers/auth_controller.go)
- Handle `POST /auth/login`.

### Routes
#### [MODIFY] [routes.go](file:///e:/project-golang/first-golang-app/internal/routes/routes.go)
- Register `/api/v1/auth` group and `login` route.

## Verification Plan
### Manual Verification
- Attempt to login with valid/invalid credentials using Postman or `curl`.
- Verify the generated JWT on [jwt.io](https://jwt.io).
