# Instrucciones de Ejecución

## Requisitos

- **Go 1.21+** (recomendado 1.24.6)
- **Puerto 8080** disponible (configurable)

## Ejecución Local

### 1. Instalar dependencias
```bash
go mod download
```

### 2. Ejecutar aplicación
```bash
# Ejecución básica
go run ./cmd/api

# Con configuración personalizada
LOG_LEVEL=DEBUG PORT=3000 go run ./cmd/api
```

### 3. Verificar funcionamiento
```bash
# Health check
curl http://localhost:8080/health

# Test del endpoint principal
curl -X POST http://localhost:8080/productsByIDs \
  -H "Content-Type: application/json" \
  -d '["1", "2"]'
```

## Ejecución con Docker

### 1. Construir imagen
```bash
docker build -t api-go-getitems .
```

### 2. Ejecutar contenedor
```bash
# Ejecución básica
docker run -p 8080:8080 api-go-getitems

# Con variables de entorno
docker run -p 3000:3000 \
  -e PORT=3000 \
  -e LOG_LEVEL=DEBUG \
  api-go-getitems
```

### 3. Verificar contenedor
```bash
# Health check
curl http://localhost:8080/health

# Logs del contenedor
docker logs <container-id>
```

## Variables de Entorno

| Variable | Descripción | Default |
|----------|-------------|---------|
| `PORT` | Puerto del servidor | `8080` |
| `LOG_LEVEL` | Nivel de logging (DEBUG, INFO, WARN, ERROR) | `INFO` |

## Testing

### Ejecutar tests unitarios
```bash
# Tests básicos
go test ./internal/usecase ./internal/domain

# Tests con cobertura
go test ./internal/usecase ./internal/domain -cover

# Tests verbose
go test ./internal/usecase ./internal/domain -v
```

## Compilación

### Binary local
```bash
go build -o api-server ./cmd/api
./api-server
```

### Binary optimizado para producción
```bash
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o api-server ./cmd/api
```

## Troubleshooting

### Puerto en uso
```bash
# Verificar puerto
lsof -i :8080

# Cambiar puerto
PORT=3000 go run ./cmd/api
```

### Archivo de productos no encontrado
- Verificar que existe `internal/resources/products.json`
- Logs mostrarán: `"error_type":"STORAGE_ERROR"`

### Logs estructurados
```bash
# Ejemplo de log exitoso
{"time":"2025-01-01T12:00:00Z","level":"INFO","msg":"Server starting","port":"8080"}

# Ejemplo de log de error
{"time":"2025-01-01T12:00:00Z","level":"ERROR","msg":"Application error occurred","error_type":"PRODUCT_NOT_FOUND"}
```

## Datos de Prueba

Los productos están en `internal/resources/products.json`:
- ID disponibles: `"1"`, `"2"`, `"3"`
- Formato esperado en requests: array de strings

### Ejemplos de requests:
```bash
# Todos los productos
curl -X POST http://localhost:8080/productsByIDs -H "Content-Type: application/json" -d '["1", "2", "3"]'

# Algunos no encontrados (partial success)
curl -X POST http://localhost:8080/productsByIDs -H "Content-Type: application/json" -d '["1", "999"]'

# Request vacío (error)
curl -X POST http://localhost:8080/productsByIDs -H "Content-Type: application/json" -d '[]'
```