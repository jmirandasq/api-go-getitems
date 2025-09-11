# Prompts Utilizados - Claude Code

Este documento registra los prompts utilizados durante el desarrollo.

## Análisis Inicial de Requisitos

### Prompt:
```
Explora este proyecto, dame recomendacionces de buenas practicas en go
```

## Revisión de Completitud

### Prompt:
```
Evalua este proyecto Go contra los siguientes requisitos? [Requisitos del challenge pegados]
```

## Implementación de Logging Estructurado

### Prompt:
```
Dame opciones para implementar logging estructurado en esta API Go, con las siguientes caracteristicas:
- Usar slog nativo de Go 1.21+
- Incluye ejemplos de configuración y uso.
```

## Comentarios en Código

### Prompt:
```
Agrega comentarios inline en español siguiendo estos criterios:
- Funciones/metodos principales con proposito no obvio
- Logica compleja
- TODOs para mejoras futuras
```

## Testing Strategy

### Prompt:
```
Implementa una suite de tests unitarios enfocada en:

Scope:
- Use cases
- Domain
- Functions/utilities sin dependencias externas
```

## Documentación Técnica

### Prompt:
```
Estructura la documentación del proyecto en múltiples archivos:

README.md (breve):
- Descripción en 2-3 líneas
- Endpoints principales con ejemplos
- Comandos básicos (run, test, build)
- Configuración esencial
```

## Decisiones de Performance

### Prompt original:
```
Documenta en technical-strategy.md la decisión de estructura de datos con esta informacion:
Decision: `map[string]Product` vs `[]Product` para storage en memoria
```

## Containerización

### Prompt mejorado:
```
Crea documentacion de deployment completa:

run.md debe incluir:
- Prerequisitos (Go version, puertos)
- Instrucciones paso a paso para desarrollo local
- Opciones de ejecución (basic, con env vars)
- Comandos de testing y build
- Troubleshooting de problemas comunes
- Ejemplos de requests con curl

Dockerfile requirements:
- Multi-stage build para imagen optimizada

Incluir comandos Docker:
- Build, run, logs, cleanup
- Ejemplos con diferentes configuraciones de env vars

Asegúrate de que ambas opciones (local/Docker) sean funcionales.
```

## Proceso Colaborativo

### Prompt mejorado:
```
Actualiza la sección "Integración con Herramientas GenAI" en technical-strategy.md para mostrar el rol de asistencia:

Areas de colaboración IA:
- Gap analysis: revision de completitud vs requisitos
- Testing implementation: generación de tests unitarios con mocks
- Go language queries: resolución de dudas sintácticas/idiomáticas  
- Code documentation: comentarios inline estratégicos
- Observability: implementación de structured logging
- Technical documentation: creación de documentación técnica

Proceso colaborativo:
- Humano: arquitectura base, decisiones de negocio, code review
- IA: implementación específica, best practices, documentación

Valor agregado cuantificable:
- Cobertura de tests alcanzada
- Tiempo ahorrado en tareas específicas
- Consistencia en patrones aplicados
```

## Recomendaciones para Prompting

### Estructura recomendada:
```
Contexto:[Tipo de proyecto, tecnología, audiencia]
Objetivo: [Qué quieres lograr específicamente]
Requisitos: [Lista de must-haves técnicos/funcionales]
Restricciones: [Qué NO incluir o limitaciones]
Output esperado: [Formato, estructura, ejemplos]
Criterios de exito: [Cómo evaluar si está correcto]
```

### Lecciones aprendidas:
1. **Especificidad > Generalidad**: Prompts detallados dan mejores resultados
2. **Iteración efectiva**: Refinar basado en outputs parciales
3. **Context switching**: Explicitar cambios de enfoque (análisis → implementación)
4. **Validation loops**: Pedir confirmación de entendimiento en tareas complejas