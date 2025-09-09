# Clean Architecture - Go API Project

## Estructura del Proyecto

```
/
├── cmd/                    # Aplicaciones principales
│   ├── api/
│   │   └── main.go        # Punto de entrada de la API
│   └── handler/           # Controladores HTTP
│       └── product.go
├── internal/              # Código privado de la aplicación
│   ├── domain/           # Entidades y reglas de negocio
│   │   ├── product.go    # Entidad Product
│   │   ├── product_repository.go  # Interface ProductRepository
│   │   └── product_service.go     # Interface ProductService
│   ├── usecase/          # Casos de uso y lógica de aplicación
│   │   └── product.go    # Implementación ProductService
│   └── infrastructure/   # Capa de infraestructura
│       └── storage/
│           └── json_storage.go  # Implementación ProductRepository
├── docs/                 # Documentación
│   └── architecture.md   # Este archivo
└── README.md
```

## Capas de la Arquitectura

### 1. **Domain Layer** (`internal/domain/`)
- **Propósito**: Contiene las entidades y reglas de negocio puras
- **Características**: 
  - Sin dependencias externas
  - Solo reglas de negocio
  - Interfaces (ports) definidas aquí

**Archivos:**
- `product.go` - Entidad Product con sus reglas de negocio
- `product_repository.go` - Interface para acceso a datos
- `product_service.go` - Interface para servicios de aplicación

### 2. **Use Case Layer** (`internal/usecase/`)
- **Propósito**: Lógica de aplicación y orquestación
- **Características**:
  - Implementa interfaces de domain
  - Coordina entre repositorios
  - Sin conocimiento de detalles técnicos

**Archivos:**
- `product.go` - Implementa ProductService, usa ProductRepository

### 3. **Infrastructure Layer** (`internal/infrastructure/`)
- **Propósito**: Implementaciones técnicas y acceso a recursos externos
- **Características**:
  - Implementa interfaces de domain
  - Acceso a BD, APIs, archivos, etc.
  - Detalles técnicos específicos

**Archivos:**
- `storage/json_storage.go` - Implementa ProductRepository para archivos JSON

### 4. **Handler Layer** (`cmd/handler/`)
- **Propósito**: Controladores HTTP/gRPC/CLI
- **Características**:
  - Maneja requests/responses
  - Validación de entrada
  - Formateo de salida
  - Usa interfaces de domain

**Archivos:**
- `product.go` - Handler HTTP para endpoints de productos

### 5. **Main Layer** (`cmd/api/`)
- **Propósito**: Composición e inyección de dependencias
- **Características**:
  - Dependency injection
  - Configuración de servidor
  - Inicialización de componentes

## Flujo de Dependencias

```
main.go → Handler → UseCase → Repository
   ↓         ↓         ↓         ↓
  DI    → HTTP     → Business → Infrastructure
       Controller   Logic      (JSON/DB/API)
```

### Principios Aplicados:

1. **Dependency Inversion**: Las capas internas definen interfaces, las externas las implementan
2. **Single Responsibility**: Cada capa tiene una responsabilidad específica
3. **Open/Closed**: Fácil extensión sin modificar código existente
4. **Interface Segregation**: Interfaces pequeñas y específicas

## Interfaces vs Implementaciones

### Interfaces (en domain/):
```go
// domain/product_repository.go
type ProductRepository interface {
    Get() ([]Product, error)
}

// domain/product_service.go  
type ProductService interface {
    GetProducts() ([]Product, error)
}
```

### Implementaciones:
```go
// usecase/product.go - Implementa ProductService
type ProductUseCase struct {
    productRepo domain.ProductRepository
}

// infrastructure/storage/json_storage.go - Implementa ProductRepository
type JSONStorage struct {
    FilePath string
}
```

## Ventajas de esta Arquitectura

✅ **Testabilidad**: Fácil mock de interfaces
✅ **Mantenibilidad**: Cambios aislados por capa
✅ **Escalabilidad**: Fácil agregar nuevas features
✅ **Flexibilidad**: Cambiar implementaciones sin afectar negocio
✅ **Separación de responsabilidades**: Cada capa tiene un propósito claro

## Convenciones de Naming en Go

- `cmd/` - Aplicaciones principales
- `internal/` - Código privado
- `pkg/` - Código reutilizable público
- `domain/` - Entidades y reglas de negocio
- `usecase/` o `service/` - Lógica de aplicación
- `infrastructure/` o `repository/` - Acceso a datos
- `handler/` o `controller/` - Controladores

## Próximos Pasos

1. **Configuración**: Agregar `internal/config/`
2. **Tests**: Agregar `test/` con unit tests
3. **Middleware**: Agregar autenticación, logging, etc.
4. **Validación**: Validar inputs en handlers
5. **Error handling**: Manejo consistente de errores
6. **Logging**: Sistema de logs estructurado