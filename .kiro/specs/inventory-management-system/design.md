# Design Document: Multi-Tenant SaaS Inventory Management System

## Overview

The Multi-Tenant SaaS Inventory Management System is designed as a scalable, secure, and maintainable solution using modern Go ecosystem tools. The architecture follows Domain-Driven Design (DDD) principles with clear separation of concerns, implementing a multi-tenant data isolation strategy and comprehensive role-based access control.

### Key Design Decisions

**Framework Choice: Gin vs Fiber**
- **Selected: Gin Framework**
- **Rationale**: Gin provides excellent performance with mature ecosystem support, extensive middleware availability, and strong community adoption. While Fiber offers slightly better raw performance, Gin's stability and documentation make it more suitable for enterprise SaaS applications.

**Database Strategy: GORM vs Pure SQL**
- **Selected: GORM with Custom SQL for Complex Queries**
- **Rationale**: GORM provides excellent developer productivity for standard CRUD operations and automatic migrations, while custom SQL handles complex multi-tenant queries and performance-critical operations.

**Multi-Tenancy Pattern: Shared Database with Tenant ID**
- **Selected: Row-Level Security with Tenant Isolation**
- **Rationale**: Provides optimal resource utilization while maintaining strong data isolation. Each table includes a tenant_id column with database-level constraints ensuring complete data separation.

## Architecture

### System Architecture

```mermaid
graph TB
    Client[Client Applications] --> LB[Load Balancer]
    LB --> API[API Gateway/Gin Router]
    
    API --> Auth[Authentication Middleware]
    API --> Tenant[Tenant Context Middleware]
    API --> RBAC[Role-Based Access Control]
    
    Auth --> JWT[JWT Service]
    
    API --> ProductSvc[Product Service]
    API --> StockSvc[Stock Service]
    API --> AlertSvc[Alert Service]
    API --> UserSvc[User Service]
    
    ProductSvc --> Cache[Redis Cache]
    StockSvc --> Cache
    AlertSvc --> Queue[Redis Queue]
    
    ProductSvc --> DB[(PostgreSQL)]
    StockSvc --> DB
    AlertSvc --> DB
    UserSvc --> DB
    
    Queue --> NotificationWorker[Notification Worker]
    NotificationWorker --> EmailSvc[Email Service]
```

### Multi-Tenant Data Model

```mermaid
erDiagram
    TENANTS {
        uuid id PK
        string name
        string domain
        timestamp created_at
        timestamp updated_at
        boolean active
    }
    
    USERS {
        uuid id PK
        uuid tenant_id FK
        string email
        string password_hash
        string role
        timestamp created_at
        timestamp updated_at
        boolean active
    }
    
    PRODUCTS {
        uuid id PK
        uuid tenant_id FK
        string name
        string description
        string sku
        decimal current_stock
        decimal low_stock_threshold
        uuid created_by FK
        timestamp created_at
        timestamp updated_at
    }
    
    STOCK_MOVEMENTS {
        uuid id PK
        uuid tenant_id FK
        uuid product_id FK
        uuid user_id FK
        string movement_type
        decimal quantity
        decimal balance_after
        string reason
        timestamp created_at
    }
    
    LOW_STOCK_ALERTS {
        uuid id PK
        uuid tenant_id FK
        uuid product_id FK
        boolean active
        timestamp created_at
        timestamp resolved_at
    }
    
    TENANTS ||--o{ USERS : contains
    TENANTS ||--o{ PRODUCTS : owns
    TENANTS ||--o{ STOCK_MOVEMENTS : tracks
    TENANTS ||--o{ LOW_STOCK_ALERTS : monitors
    USERS ||--o{ PRODUCTS : creates
    USERS ||--o{ STOCK_MOVEMENTS : performs
    PRODUCTS ||--o{ STOCK_MOVEMENTS : involves
    PRODUCTS ||--o{ LOW_STOCK_ALERTS : triggers
```

## Components and Interfaces

### Core Services

#### Authentication Service
```go
type AuthService interface {
    Login(email, password string) (*TokenResponse, error)
    ValidateToken(token string) (*Claims, error)
    RefreshToken(refreshToken string) (*TokenResponse, error)
    Logout(token string) error
}

type Claims struct {
    UserID   uuid.UUID `json:"user_id"`
    TenantID uuid.UUID `json:"tenant_id"`
    Role     string    `json:"role"`
    Email    string    `json:"email"`
    jwt.StandardClaims
}
```

#### Product Service
```go
type ProductService interface {
    CreateProduct(ctx context.Context, req CreateProductRequest) (*Product, error)
    GetProduct(ctx context.Context, id uuid.UUID) (*Product, error)
    ListProducts(ctx context.Context, filter ProductFilter) (*ProductList, error)
    UpdateProduct(ctx context.Context, id uuid.UUID, req UpdateProductRequest) (*Product, error)
    DeleteProduct(ctx context.Context, id uuid.UUID) error
}

type Product struct {
    ID                 uuid.UUID `json:"id" gorm:"type:uuid;primary_key"`
    TenantID          uuid.UUID `json:"tenant_id" gorm:"type:uuid;not null;index"`
    Name              string    `json:"name" gorm:"not null"`
    Description       string    `json:"description"`
    SKU               string    `json:"sku" gorm:"uniqueIndex:idx_tenant_sku"`
    CurrentStock      decimal.Decimal `json:"current_stock" gorm:"type:decimal(15,2)"`
    LowStockThreshold decimal.Decimal `json:"low_stock_threshold" gorm:"type:decimal(15,2)"`
    CreatedBy         uuid.UUID `json:"created_by" gorm:"type:uuid"`
    CreatedAt         time.Time `json:"created_at"`
    UpdatedAt         time.Time `json:"updated_at"`
}
```

#### Stock Service
```go
type StockService interface {
    RecordEntry(ctx context.Context, req StockEntryRequest) (*StockMovement, error)
    RecordExit(ctx context.Context, req StockExitRequest) (*StockMovement, error)
    GetMovementHistory(ctx context.Context, filter MovementFilter) (*MovementList, error)
    GetProductStock(ctx context.Context, productID uuid.UUID) (*StockSummary, error)
}

type StockMovement struct {
    ID           uuid.UUID       `json:"id" gorm:"type:uuid;primary_key"`
    TenantID     uuid.UUID       `json:"tenant_id" gorm:"type:uuid;not null;index"`
    ProductID    uuid.UUID       `json:"product_id" gorm:"type:uuid;not null"`
    UserID       uuid.UUID       `json:"user_id" gorm:"type:uuid;not null"`
    MovementType string          `json:"movement_type" gorm:"not null"` // "entry" or "exit"
    Quantity     decimal.Decimal `json:"quantity" gorm:"type:decimal(15,2);not null"`
    BalanceAfter decimal.Decimal `json:"balance_after" gorm:"type:decimal(15,2);not null"`
    Reason       string          `json:"reason"`
    CreatedAt    time.Time       `json:"created_at"`
}
```

#### Alert Service
```go
type AlertService interface {
    CheckLowStock(ctx context.Context, productID uuid.UUID) error
    GetActiveAlerts(ctx context.Context) (*AlertList, error)
    ResolveAlert(ctx context.Context, alertID uuid.UUID) error
    ProcessAlertQueue(ctx context.Context) error
}

type LowStockAlert struct {
    ID         uuid.UUID  `json:"id" gorm:"type:uuid;primary_key"`
    TenantID   uuid.UUID  `json:"tenant_id" gorm:"type:uuid;not null;index"`
    ProductID  uuid.UUID  `json:"product_id" gorm:"type:uuid;not null"`
    Active     bool       `json:"active" gorm:"default:true"`
    CreatedAt  time.Time  `json:"created_at"`
    ResolvedAt *time.Time `json:"resolved_at"`
}
```

### Middleware Components

#### Tenant Context Middleware
```go
func TenantContextMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        claims, exists := c.Get("claims")
        if !exists {
            c.JSON(401, gin.H{"error": "unauthorized"})
            c.Abort()
            return
        }
        
        userClaims := claims.(*Claims)
        c.Set("tenant_id", userClaims.TenantID)
        c.Set("user_id", userClaims.UserID)
        c.Set("user_role", userClaims.Role)
        c.Next()
    }
}
```

#### Role-Based Access Control
```go
func RequireRole(allowedRoles ...string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userRole, exists := c.Get("user_role")
        if !exists {
            c.JSON(401, gin.H{"error": "unauthorized"})
            c.Abort()
            return
        }
        
        role := userRole.(string)
        for _, allowedRole := range allowedRoles {
            if role == allowedRole {
                c.Next()
                return
            }
        }
        
        c.JSON(403, gin.H{"error": "insufficient permissions"})
        c.Abort()
    }
}
```

## Data Models

### Database Schema Design

The database schema implements row-level security through consistent tenant_id columns across all tables. Each table includes:

- **Primary Key**: UUID for global uniqueness
- **Tenant ID**: UUID foreign key for data isolation
- **Audit Fields**: created_at, updated_at for tracking
- **Soft Delete**: deleted_at for data retention (where applicable)

### Indexing Strategy

```sql
-- Multi-tenant optimized indexes
CREATE INDEX idx_products_tenant_id ON products(tenant_id);
CREATE INDEX idx_products_tenant_sku ON products(tenant_id, sku);
CREATE INDEX idx_stock_movements_tenant_product ON stock_movements(tenant_id, product_id);
CREATE INDEX idx_stock_movements_created_at ON stock_movements(created_at DESC);
CREATE INDEX idx_alerts_tenant_active ON low_stock_alerts(tenant_id, active);
```

### Caching Strategy

**Redis Cache Layers:**
1. **User Sessions**: JWT token blacklist and user context
2. **Product Catalog**: Frequently accessed product information
3. **Stock Levels**: Current stock quantities for dashboard display
4. **Alert Queue**: Pending low stock notifications

**Cache Keys Pattern:**
```
tenant:{tenant_id}:product:{product_id}
tenant:{tenant_id}:stock:{product_id}
tenant:{tenant_id}:alerts:active
user:session:{user_id}
```

## Error Handling

### Error Response Structure
```go
type ErrorResponse struct {
    Error   string            `json:"error"`
    Message string            `json:"message"`
    Code    string            `json:"code"`
    Details map[string]string `json:"details,omitempty"`
}
```

### Error Categories
1. **Authentication Errors**: Invalid credentials, expired tokens
2. **Authorization Errors**: Insufficient permissions, tenant access violations
3. **Validation Errors**: Invalid input data, business rule violations
4. **Resource Errors**: Not found, already exists, constraint violations
5. **System Errors**: Database connectivity, external service failures

### Tenant Isolation Error Handling
All database queries must include tenant context validation. Any attempt to access cross-tenant data results in immediate error response without data exposure.

## Testing Strategy

The testing strategy implements a dual approach combining unit tests for specific scenarios and property-based tests for comprehensive validation of system correctness.

### Unit Testing Approach
- **Service Layer Tests**: Mock dependencies, test business logic
- **Handler Tests**: Test HTTP endpoints with various input scenarios
- **Repository Tests**: Test database operations with test database
- **Integration Tests**: Test complete request flows with test containers

### Property-Based Testing Approach
Property-based tests will validate universal system behaviors across randomized inputs using a Go property testing library such as `gopter` or `rapid`. Each test will run a minimum of 100 iterations to ensure comprehensive coverage.

**Property Test Configuration:**
- Library: `gopter` for Go property-based testing
- Iterations: Minimum 100 per property test
- Test tagging: Each property test references its design document property
- Tag format: `// Feature: inventory-management-system, Property {number}: {property_text}`

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

Based on the prework analysis and property reflection, the following properties capture the essential correctness behaviors of the inventory management system:

### Property 1: Tenant Data Isolation
*For any* authenticated user and any data operation, all returned data should belong exclusively to the user's tenant, and no cross-tenant data should ever be accessible
**Validates: Requirements 1.2, 1.3, 3.4, 9.4**

### Property 2: Tenant Record Attribution  
*For any* data record created in the system, it should include the correct tenant_id matching the authenticated user's tenant
**Validates: Requirements 1.5**

### Property 3: Unique Tenant Creation
*For any* company registration request, the system should create a tenant with a globally unique identifier
**Validates: Requirements 1.1**

### Property 4: JWT Authentication Completeness
*For any* valid user credentials, the generated JWT token should contain all required claims (user_id, tenant_id, role, email) with correct values
**Validates: Requirements 2.1**

### Property 5: Token Validation Consistency
*For any* API request to protected endpoints, invalid or expired tokens should result in authentication errors, while valid tokens should allow processing
**Validates: Requirements 2.2, 2.3**

### Property 6: Role-Based Authorization
*For any* user attempting to access a protected resource, access should be granted if and only if their role has the required permissions
**Validates: Requirements 2.4, 2.5**

### Property 7: Product Creation Integrity
*For any* valid product creation request by a manager, the system should store the product with unique identification within the user's tenant
**Validates: Requirements 3.1**

### Property 8: Product Input Validation
*For any* product creation request missing required fields (name, description, SKU, initial stock), the system should reject the request with appropriate error messages
**Validates: Requirements 3.2**

### Property 9: SKU Uniqueness Within Tenant
*For any* product creation request, if the SKU already exists within the same tenant, the system should reject the request; if the SKU exists in a different tenant, the creation should succeed
**Validates: Requirements 3.3**

### Property 10: Movement History Preservation
*For any* product update operation, all existing movement history records should remain unchanged and accessible
**Validates: Requirements 3.5**

### Property 11: Stock Entry Calculation
*For any* valid stock entry, the product's current stock level should increase by exactly the entry quantity
**Validates: Requirements 4.1**

### Property 12: Stock Exit Calculation
*For any* valid stock exit, the product's current stock level should decrease by exactly the exit quantity
**Validates: Requirements 5.1**

### Property 13: Stock Movement Input Validation
*For any* stock movement request (entry or exit) missing required fields (product_id, quantity, reason), the system should reject the request with appropriate error messages
**Validates: Requirements 4.2, 5.2**

### Property 14: Stock Movement Audit Trail
*For any* stock movement (entry or exit), the system should create a movement history record with timestamp, user information, and all movement details
**Validates: Requirements 4.3, 5.3, 6.1, 6.2**

### Property 15: Product Existence Validation
*For any* stock movement request, if the specified product does not exist within the user's tenant, the system should reject the request
**Validates: Requirements 4.4, 5.6**

### Property 16: Timestamp Update Consistency
*For any* stock quantity change, the product's last modified timestamp should be updated to reflect the change time
**Validates: Requirements 4.5**

### Property 17: Insufficient Stock Prevention
*For any* stock exit request where the exit quantity exceeds available stock, the system should reject the request and maintain current stock levels
**Validates: Requirements 5.4**

### Property 18: Low Stock Alert Triggering
*For any* stock level change that results in quantity falling below the product's threshold, the system should generate an active low stock alert
**Validates: Requirements 5.5, 7.1**

### Property 19: Movement History Chronological Ordering
*For any* movement history query, the returned records should be ordered chronologically from oldest to newest
**Validates: Requirements 6.3**

### Property 20: Movement History Filtering
*For any* movement history query with filters (product, date range, movement type), all returned records should match the specified criteria
**Validates: Requirements 6.4**

### Property 21: Running Balance Accuracy
*For any* sequence of stock movements, the running balance calculations should accurately reflect the cumulative effect of all movements
**Validates: Requirements 6.5**

### Property 22: Alert Threshold Configuration
*For any* manager updating a product's low stock threshold, the new threshold should be stored and applied to future stock level checks
**Validates: Requirements 7.2**

### Property 23: Alert Notification Delivery
*For any* generated low stock alert, all managers within the same tenant should receive notifications
**Validates: Requirements 7.3**

### Property 24: Alert Deduplication
*For any* product with an active low stock alert, additional stock decreases below the threshold should not create duplicate alerts
**Validates: Requirements 7.4**

### Property 25: Alert Resolution
*For any* product with an active low stock alert, when stock is replenished above the threshold, the alert should be marked as resolved
**Validates: Requirements 7.5**

### Property 26: Active Alert Querying
*For any* request to view active alerts, the system should return all and only alerts that are currently active within the user's tenant
**Validates: Requirements 7.6**

### Property 27: HTTP Status Code Correctness
*For any* API response scenario (success, client error, server error), the returned HTTP status code should match the standard HTTP specification for that scenario type
**Validates: Requirements 8.3**

### Property 28: Structured Error Response Format
*For any* API error condition, the response should include a structured error object with error type, message, code, and relevant details
**Validates: Requirements 8.4**

### Property 29: JSON Format Consistency
*For any* API endpoint, both request acceptance and response generation should use valid JSON format
**Validates: Requirements 8.5**

### Property 30: Role-Based UI Elements
*For any* user accessing the dashboard, the displayed interface elements should correspond exactly to their assigned role's permissions
**Validates: Requirements 9.3**

### Property 31: Real-Time Data Display Accuracy
*For any* data displayed in the dashboard, the values should match the current state in the system database
**Validates: Requirements 9.6**

### Property 32: Transaction Atomicity
*For any* multi-step operation (such as stock movement with alert checking), either all steps should complete successfully or all should be rolled back
**Validates: Requirements 10.2**

### Property 33: Cache Operation Correctness
*For any* cached data retrieval, the returned value should match the corresponding database value or be properly refreshed if stale
**Validates: Requirements 10.3, 10.4**

### Property 34: Cache-Database Consistency
*For any* data modification operation, both cache and database should reflect the same final state
**Validates: Requirements 10.5**

### Property 35: Health Check Responsiveness
*For any* container health check request, the system should return appropriate status indicating current operational state
**Validates: Requirements 11.4**

### Property 36: Environment Configuration Loading
*For any* deployment environment, the system should load and apply the correct configuration values for that environment
**Validates: Requirements 11.5**

### Property 37: Monitoring and Logging Functionality
*For any* system operation, appropriate log entries should be generated and monitoring metrics should be updated
**Validates: Requirements 12.6**

## Error Handling

### Error Response Structure
```go
type ErrorResponse struct {
    Error   string            `json:"error"`
    Message string            `json:"message"`
    Code    string            `json:"code"`
    Details map[string]string `json:"details,omitempty"`
}
```

### Error Categories
1. **Authentication Errors**: Invalid credentials, expired tokens
2. **Authorization Errors**: Insufficient permissions, tenant access violations
3. **Validation Errors**: Invalid input data, business rule violations
4. **Resource Errors**: Not found, already exists, constraint violations
5. **System Errors**: Database connectivity, external service failures

### Tenant Isolation Error Handling
All database queries must include tenant context validation. Any attempt to access cross-tenant data results in immediate error response without data exposure.

## Testing Strategy

The testing strategy implements a dual approach combining unit tests for specific scenarios and property-based tests for comprehensive validation of system correctness.

### Unit Testing Approach
- **Service Layer Tests**: Mock dependencies, test business logic with specific examples
- **Handler Tests**: Test HTTP endpoints with various input scenarios and edge cases
- **Repository Tests**: Test database operations with test database containers
- **Integration Tests**: Test complete request flows with test containers
- **Error Condition Tests**: Verify proper error handling for invalid inputs and system failures

### Property-Based Testing Approach
Property-based tests validate universal system behaviors across randomized inputs using the `gopter` library for Go. Each test runs a minimum of 100 iterations to ensure comprehensive coverage.

**Property Test Configuration:**
- **Library**: `gopter` for Go property-based testing
- **Iterations**: Minimum 100 per property test
- **Test Tagging**: Each property test references its design document property
- **Tag Format**: `// Feature: inventory-management-system, Property {number}: {property_text}`

**Testing Balance:**
- **Unit Tests Focus**: Specific examples, edge cases, error conditions, integration points
- **Property Tests Focus**: Universal properties across all valid inputs, comprehensive input coverage
- **Complementary Coverage**: Unit tests catch concrete bugs, property tests verify general correctness

### Test Data Management
- **Test Isolation**: Each test uses isolated database transactions or containers
- **Tenant Separation**: Tests create separate tenants to verify isolation
- **Data Generation**: Property tests use randomized but valid data generators
- **Cleanup**: Automated cleanup ensures tests don't interfere with each other

### Performance Testing
- **Load Testing**: Verify system handles expected concurrent users per tenant
- **Stress Testing**: Identify breaking points and resource limits
- **Cache Performance**: Validate cache hit rates and response time improvements
- **Database Performance**: Monitor query performance with multi-tenant data volumes