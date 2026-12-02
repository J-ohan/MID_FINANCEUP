# Guía rápida de Finanzas (MID)

Cada archivo tiene arriba una línea `GUÍA:` que dice para qué sirve.

## Camino de una petición
`routers/router.go` → `controllers/finanzas/` → `services/finanzas/` → CRUD (`helpers/crud.go`)

## Carpetas
| Carpeta | Qué hace |
|---|---|
| `routers/router.go` | Qué URL llama a qué función |
| `controllers/finanzas/` | Lee la petición, llama al service y responde (sin lógica) |
| `services/finanzas/` | La lógica: valida, calcula y guarda en crud_finanzas |
| `models/finanzas.go` | Forma de los datos (campos y tipos) |
| `helpers/` | Herramientas que usan todos los módulos |

## Archivos por tema
| Tema | Controller | Service |
|---|---|---|
| Panel | `finanzas.go` | `resumen.go` |
| Movimientos | `libro_mayor.go` | `libro_mayor.go` |
| Metas | `metas.go` | `metas.go` |
| Inversiones | `inversiones.go` | `inversiones.go` |
| Excel | `excel.go` | `excel.go` |
| Admin | `admin.go` | `admin.go` |

## Quiero cambiar…
| Qué | Dónde |
|---|---|
| Un mensaje de error | `services/finanzas/errores.go` |
| Una validación (ej. monto mínimo) | `validar...` en el service del tema |
| Límite de filas del Excel | `LimiteFilasExcel` en `services/finanzas/errores.go` |
| Una ruta | `routers/router.go` |
| Dirección de un CRUD | `.env` (lo lee `helpers/urls.go`) |
