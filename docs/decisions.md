# Decisiones Arquitectónicas

## ADR (Architecture Decision Records)

### ADR-001: Clean Architecture Pattern
**Fecha**: 2025-09-09  
**Estado**: Aceptado  

**Contexto**: Necesitamos una arquitectura escalable y mantenible para la API de productos.

**Decisión**: Implementar Clean Architecture con las siguientes capas:
- Domain (entidades + interfaces)
- Use Case (lógica de negocio) 
- Infrastructure (implementaciones técnicas)
- Handler (controladores HTTP)

**Consecuencias**:
- ✅ Código más testeable y mantenible
- ✅ Fácil cambiar implementaciones
- ❌ Más complejidad inicial
- ❌ Más archivos y carpetas

### ADR-002: Interfaces en Domain Layer
**Fecha**: 2025-09-09  
**Estado**: Aceptado

**Contexto**: Decidir dónde ubicar las interfaces del sistema.

**Decisión**: Las interfaces se definen en el domain layer, siguiendo el principio de Dependency Inversion.

**Razones**:
- Las interfaces pertenecen a quien las consume
- Domain no depende de capas externas
- Facilita testing con mocks

### ADR-003: JSON Storage como Primera Implementación  
**Fecha**: 2025-09-09  
**Estado**: Aceptado

**Contexto**: Necesitamos persistencia simple para empezar.

**Decisión**: Implementar `JSONStorage` que lee productos desde archivo JSON.

**Razones**:
- Desarrollo rápido
- Sin dependencias externas
- Fácil migrar a BD después

### ADR-004: Gin como Framework HTTP
**Fecha**: 2025-09-09  
**Estado**: Aceptado  

**Contexto**: Necesitamos un framework HTTP para la API REST.

**Decisión**: Usar Gin-Gonic como framework HTTP.

**Razones**:
- Popular en ecosistema Go
- Alto rendimiento
- Documentación clara
- Middleware extenso

### ADR-005: Constructor Pattern
**Fecha**: 2025-09-09  
**Estado**: Aceptado

**Contexto**: Necesitamos inicializar structs con dependencias.

**Decisión**: Usar funciones `New*()` como constructores para todas las capas.

**Ejemplo**:
```go
func NewProductUseCase(repo domain.ProductRepository) *ProductUseCase
func NewProductHandler(service domain.ProductService) *ProductHandler
func NewJSONStorage(filePath string) *JSONStorage
```

**Razones**:
- Patrón estándar en Go
- Dependency injection explícita
- Fácil testing

## Decisiones de Naming

### Carpetas
- `internal/` - Código privado del proyecto
- `cmd/` - Aplicaciones (main.go + handlers)
- `domain/` - En lugar de `entity/` (más clara)
- `infrastructure/` - En lugar de `repository/` (más específica)

### Archivos  
- `product.go` - Entidad + métodos de dominio
- `product_repository.go` - Interface del repositorio
- `product_service.go` - Interface del servicio
- `json_storage.go` - Implementación específica

### Funciones
- `New*()` - Constructores
- `Get*()` - Obtener datos
- Métodos en interfaces usan verbos claros

## Patrones Aplicados

### 1. Repository Pattern
- Abstrae acceso a datos
- Interface en domain, implementación en infrastructure
- Permite intercambiar BD/JSON/API fácilmente

### 2. Dependency Injection
- Manual en main.go
- Constructores reciben dependencias
- No framework DI (simplicidad)

### 3. Interface Segregation
- Interfaces pequeñas y específicas
- `ProductRepository` solo para datos
- `ProductService` solo para lógica de negocio

### 4. Single Responsibility
- Cada capa tiene una responsabilidad
- Handlers solo HTTP
- UseCases solo lógica de negocio
- Infrastructure solo acceso a datos

## Razones de Rechazar Alternativas

### ❌ MVC Simple
**Por qué no**: 
- Modelos mixtos (datos + lógica)
- Controladores con mucha responsabilidad
- Difícil testing

### ❌ Hexagonal puro
**Por qué no**:
- Más complejo para API simple
- Demasiada abstracción inicial
- Clean Architecture es más conocida

### ❌ Framework full-stack
**Por qué no**:
- Solo necesitamos API REST
- Control total sobre arquitectura
- Evitar vendor lock-in

## Futuras Decisiones

### Pendientes de evaluar:
- [ ] Framework de validación (validator.v10)
- [ ] Logger estructurado (logrus/zap)
- [ ] Base de datos (PostgreSQL/MongoDB)
- [ ] Cache (Redis)
- [ ] Autenticación (JWT)
- [ ] Testing framework (testify)
- [ ] Documentación API (Swagger)

### Criterios para futuras decisiones:
1. **Performance**: Medible impacto
2. **Mantenibilidad**: Fácil evolución
3. **Team knowledge**: Conocimiento del equipo  
4. **Community support**: Soporte de comunidad
5. **Documentation**: Documentación disponible