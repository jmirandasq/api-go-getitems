# Ejemplos de Código y Mejores Prácticas

## Estructura Completa del Proyecto

### 1. Domain Layer - Entidades e Interfaces

```go
// internal/domain/product.go
package domain

import "time"

type Specifications struct {
    Color      string  `json:"color"`
    Weight     float64 `json:"weight"`
    WeightUnit string  `json:"weight_unit"`
}

type Product struct {
    ID             string         `json:"id"`
    Name           string         `json:"name"`
    ImageURL       string         `json:"image_url"`
    Description    string         `json:"description"`
    Price          float64        `json:"price"`
    Rating         float64        `json:"rating"`
    Specifications Specifications `json:"specifications"`
    CreatedAt      time.Time      `json:"created_at"`
}

// Métodos de dominio (reglas de negocio)
func (p *Product) IsValid() bool {
    return p.Name != "" && p.Price > 0
}

func (p *Product) IsExpensive() bool {
    return p.Price > 100.0
}
```

```go
// internal/domain/product_repository.go
package domain

type ProductRepository interface {
    Get() ([]Product, error)
    GetByID(id string) (*Product, error)
    Create(product *Product) error
    Update(product *Product) error
    Delete(id string) error
}
```

```go
// internal/domain/product_service.go  
package domain

type ProductService interface {
    GetProducts() ([]Product, error)
    GetProductByID(id string) (*Product, error)
    CreateProduct(name, description string, price float64) (*Product, error)
}
```

### 2. Use Case Layer - Lógica de Negocio

```go
// internal/usecase/product.go
package usecase

import (
    "api-go-getitems/internal/domain"
    "errors"
    "log"
    "time"
)

type ProductUseCase struct {
    productRepo domain.ProductRepository
}

func NewProductUseCase(repo domain.ProductRepository) domain.ProductService {
    return &ProductUseCase{productRepo: repo}
}

func (p *ProductUseCase) GetProducts() ([]domain.Product, error) {
    products, err := p.productRepo.Get()
    if err != nil {
        log.Printf("Error getting products: %v", err)
        return nil, err
    }

    // Lógica de negocio: filtrar productos inválidos
    validProducts := make([]domain.Product, 0)
    for _, product := range products {
        if product.IsValid() {
            validProducts = append(validProducts, product)
        }
    }

    return validProducts, nil
}

func (p *ProductUseCase) GetProductByID(id string) (*domain.Product, error) {
    if id == "" {
        return nil, errors.New("id cannot be empty")
    }

    product, err := p.productRepo.GetByID(id)
    if err != nil {
        log.Printf("Error getting product %s: %v", id, err)
        return nil, err
    }

    return product, nil
}

func (p *ProductUseCase) CreateProduct(name, description string, price float64) (*domain.Product, error) {
    // Validaciones de negocio
    if name == "" {
        return nil, errors.New("name is required")
    }
    if price <= 0 {
        return nil, errors.New("price must be greater than 0")
    }

    product := &domain.Product{
        Name:        name,
        Description: description,
        Price:       price,
        CreatedAt:   time.Now(),
    }

    if !product.IsValid() {
        return nil, errors.New("invalid product")
    }

    err := p.productRepo.Create(product)
    if err != nil {
        log.Printf("Error creating product: %v", err)
        return nil, err
    }

    return product, nil
}
```

### 3. Infrastructure Layer - Implementaciones Técnicas

```go
// internal/infrastructure/storage/json_storage.go
package storage

import (
    "api-go-getitems/internal/domain"
    "encoding/json"
    "errors"
    "os"
)

type JSONStorage struct {
    FilePath string
}

func NewJSONStorage(filePath string) domain.ProductRepository {
    return &JSONStorage{FilePath: filePath}
}

func (s *JSONStorage) Get() ([]domain.Product, error) {
    file, err := os.Open(s.FilePath)
    if err != nil {
        return nil, err
    }
    defer file.Close()

    var products []domain.Product
    decoder := json.NewDecoder(file)
    if err := decoder.Decode(&products); err != nil {
        return nil, err
    }

    return products, nil
}

func (s *JSONStorage) GetByID(id string) (*domain.Product, error) {
    products, err := s.Get()
    if err != nil {
        return nil, err
    }

    for _, product := range products {
        if product.ID == id {
            return &product, nil
        }
    }

    return nil, errors.New("product not found")
}

func (s *JSONStorage) Create(product *domain.Product) error {
    // Implementación para crear producto en JSON
    // Por simplicidad, retornamos not implemented
    return errors.New("create not implemented")
}

func (s *JSONStorage) Update(product *domain.Product) error {
    return errors.New("update not implemented")
}

func (s *JSONStorage) Delete(id string) error {
    return errors.New("delete not implemented")
}
```

### 4. Handler Layer - Controladores HTTP

```go
// cmd/handler/product.go
package handler

import (
    "api-go-getitems/internal/domain"
    "net/http"

    "github.com/gin-gonic/gin"
)

type ProductHandler struct {
    productService domain.ProductService
}

func NewProductHandler(service domain.ProductService) *ProductHandler {
    return &ProductHandler{productService: service}
}

func (h *ProductHandler) GetProducts(c *gin.Context) {
    products, err := h.productService.GetProducts()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Failed to get products",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "data":    products,
        "count":   len(products),
        "success": true,
    })
}

func (h *ProductHandler) GetProductByID(c *gin.Context) {
    id := c.Param("id")
    
    product, err := h.productService.GetProductByID(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "error": "Product not found",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "data":    product,
        "success": true,
    })
}

type CreateProductRequest struct {
    Name        string  `json:"name" binding:"required"`
    Description string  `json:"description"`
    Price       float64 `json:"price" binding:"required,gt=0"`
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
    var req CreateProductRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": err.Error(),
        })
        return
    }

    product, err := h.productService.CreateProduct(req.Name, req.Description, req.Price)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": err.Error(),
        })
        return
    }

    c.JSON(http.StatusCreated, gin.H{
        "data":    product,
        "success": true,
    })
}
```

### 5. Main - Dependency Injection y Configuración

```go
// cmd/api/main.go
package main

import (
    "api-go-getitems/cmd/handler"
    "api-go-getitems/internal/infrastructure/storage"
    "api-go-getitems/internal/usecase"

    "github.com/gin-gonic/gin"
)

func main() {
    // Infrastructure layer
    repository := storage.NewJSONStorage("internal/infrastructure/storage/products.json")
    
    // Use case layer
    productUseCase := usecase.NewProductUseCase(repository)
    
    // Handler layer
    productHandler := handler.NewProductHandler(productUseCase)
    
    // HTTP server setup
    router := gin.Default()
    
    // Health check
    router.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "API is running"})
    })
    
    // API routes
    api := router.Group("/api/v1")
    {
        api.GET("/products", productHandler.GetProducts)
        api.GET("/products/:id", productHandler.GetProductByID)
        api.POST("/products", productHandler.CreateProduct)
    }
    
    // Start server
    router.Run(":8080")
}
```

## Mejores Prácticas

### 1. Error Handling

```go
// ✅ Buena práctica
func (p *ProductUseCase) GetProducts() ([]domain.Product, error) {
    products, err := p.productRepo.Get()
    if err != nil {
        // Log con contexto
        log.Printf("ProductUseCase.GetProducts: failed to get products: %v", err)
        // Retornar error sin exponer detalles internos
        return nil, errors.New("failed to retrieve products")
    }
    return products, nil
}

// ❌ Mala práctica
func (p *ProductUseCase) GetProducts() []domain.Product {
    products, _ := p.productRepo.Get() // Ignorar errores
    return products
}
```

### 2. Validación en Capas

```go
// Handler - Validación HTTP
type CreateProductRequest struct {
    Name  string  `json:"name" binding:"required,min=1,max=100"`
    Price float64 `json:"price" binding:"required,gt=0"`
}

// UseCase - Validación de negocio  
func (p *ProductUseCase) CreateProduct(name string, price float64) (*domain.Product, error) {
    if strings.TrimSpace(name) == "" {
        return nil, errors.New("product name cannot be empty")
    }
    // ... más validaciones de negocio
}

// Domain - Validación de entidad
func (p *Product) IsValid() bool {
    return p.Name != "" && p.Price > 0
}
```

### 3. Testing

```go
// internal/usecase/product_test.go
package usecase_test

import (
    "api-go-getitems/internal/domain"
    "api-go-getitems/internal/usecase"
    "errors"
    "testing"
)

// Mock del repository
type mockProductRepository struct {
    products []domain.Product
    err      error
}

func (m *mockProductRepository) Get() ([]domain.Product, error) {
    return m.products, m.err
}

func TestProductUseCase_GetProducts(t *testing.T) {
    // Arrange
    expectedProducts := []domain.Product{
        {Name: "Test Product", Price: 10.0},
    }
    mockRepo := &mockProductRepository{
        products: expectedProducts,
    }
    useCase := usecase.NewProductUseCase(mockRepo)

    // Act
    products, err := useCase.GetProducts()

    // Assert
    if err != nil {
        t.Errorf("Expected no error, got %v", err)
    }
    if len(products) != len(expectedProducts) {
        t.Errorf("Expected %d products, got %d", len(expectedProducts), len(products))
    }
}
```

### 4. Configuración

```go
// internal/config/config.go
package config

import (
    "os"
    "strconv"
)

type Config struct {
    Server   ServerConfig
    Database DatabaseConfig
}

type ServerConfig struct {
    Port string
    Host string
}

type DatabaseConfig struct {
    FilePath string
}

func Load() *Config {
    return &Config{
        Server: ServerConfig{
            Port: getEnv("PORT", "8080"),
            Host: getEnv("HOST", "localhost"),
        },
        Database: DatabaseConfig{
            FilePath: getEnv("DB_FILE_PATH", "data/products.json"),
        },
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}
```

## Patrones Avanzados

### 1. Context Pattern

```go
func (p *ProductUseCase) GetProducts(ctx context.Context) ([]domain.Product, error) {
    // Check if context is cancelled
    select {
    case <-ctx.Done():
        return nil, ctx.Err()
    default:
    }

    return p.productRepo.Get(ctx)
}
```

### 2. Middleware

```go
// cmd/handler/middleware.go
func LoggingMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()
        log.Printf("%s %s %d %v", 
            c.Request.Method, 
            c.Request.URL.Path, 
            c.Writer.Status(), 
            time.Since(start))
    }
}
```

### 3. Graceful Shutdown

```go
// cmd/api/main.go
func main() {
    // ... setup code ...

    srv := &http.Server{
        Addr:    ":8080",
        Handler: router,
    }

    // Graceful shutdown
    go func() {
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("Server failed to start: %v", err)
        }
    }()

    // Wait for interrupt signal
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    log.Println("Shutting down server...")
    
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    if err := srv.Shutdown(ctx); err != nil {
        log.Fatal("Server forced to shutdown:", err)
    }
}