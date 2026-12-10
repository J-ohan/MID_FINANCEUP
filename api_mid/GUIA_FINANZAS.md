<<<<<<< HEAD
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
=======
# Guía del MID (Go + Beego), con énfasis en Finanzas

Esta guía explica **qué es cada carpeta y cada archivo**, en pocas palabras.
Los archivos de finanzas y los helpers tienen arriba una línea `GUÍA:` con lo mismo, resumido.
Las rutas son desde `api_mid/`.

> **Consejo de instructor:** el MID es el **intermediario**. No tiene base de datos propia:
> recibe lo que pide Angular, **valida**, le pide los datos a los CRUD por HTTP, **combina o calcula** y responde.
> Si entiendes eso y la sección 2, puedes defender cualquier archivo.

---

## 1. Palabras que te van a preguntar

| Palabra | Qué es, en corto |
|---|---|
| **MID** | La API del medio: Angular → **MID** → CRUD → PostgreSQL. Aquí está la lógica de negocio. |
| **CRUD** | Las APIs que sí tocan la base de datos (Crear, Leer, Actualizar, Borrar). Son 5: auth, finanzas, educación, negocio y soporte. |
| **Beego** | El framework web de Go que usamos: rutas, controllers y filtros. |
| **Router** | La tabla que dice "esta URL + este método (GET, POST...) → esta función". |
| **Controller** | Recibe la petición y responde. **No piensa**: solo lee, llama al service y contesta. |
| **Service** | Donde está **la lógica**: valida, calcula y llama a los CRUD. |
| **Model / struct** | La "forma" de un dato: qué campos tiene y de qué tipo. `json:"nombre"` dice cómo se llama el campo en el JSON. |
| **Helper** | Herramienta común que usan todos los módulos (llamar a un CRUD, responder, cifrar...). |
| **Filtro** | Código que corre **antes** de cada ruta. Aquí revisa el token y los permisos. |
| **JWT / token** | El "carné" firmado que demuestra quién eres. Se manda en cada petición: `Authorization: Bearer ...`. |
| **bcrypt** | Forma de cifrar claves y códigos **sin poder descifrarlos**. Solo se puede comparar si coinciden. |
| **Código HTTP** | El número de la respuesta: 200 bien · 201 creado · 400 dato mal · 401 sin sesión · 403 sin permiso · 404 no existe · 409 repetido · 429 demasiado seguido · 502 un CRUD no responde. |
| **`.env`** | El archivo con secretos y direcciones (claves, Gmail, URLs de los CRUD). **Nunca se sube a git**. |
| **`error` en Go** | Go no lanza excepciones: cada función devuelve `(resultado, err)` y siempre se revisa `if err != nil`. |
| **goroutine (`go ...`)** | Corre algo **en segundo plano**, como el correo de bienvenida, para no hacer esperar al usuario. |

---

## 2. El camino de una petición (lo más importante)

Ejemplo: Angular edita un movimiento → `PUT /v1/movimientos/15`.

```
1. main.go               el filtro CORS deja entrar a Angular
2. helpers/filtro.go     revisa el token: ¿hay sesión? ¿tiene permiso?
3. routers/router.go     PUT /v1/movimientos/:id → PutMovimiento
4. controllers/finanzas/libro_mayor.go   PutMovimiento:
       1. lee el id (helpers.LeerId)
       2. lee el body (helpers.LeerBody)
       3. llama al service
       4. responde (helpers.Responder o helpers.ResponderError)
5. services/finanzas/libro_mayor.go      EditarMovimiento: revisa que el movimiento
       sea de ese usuario, valida los datos y lo guarda
6. helpers/crud.go       PUT http://localhost:8082/v1/movimiento/15  (crud_finanzas)
7. crud_finanzas         UPDATE en PostgreSQL
8. La respuesta vuelve por el mismo camino hasta Angular, en JSON
```

**Regla del proyecto:** el controller **no tiene lógica**. Si ves un `if` de negocio en un controller, va en el service.

---

## 3. Carpetas y archivos de la raíz

| Carpeta / archivo | Qué es |
|---|---|
| `main.go` | **El arranque.** Lee el `.env`, carga las URLs de los CRUD, el secreto del token y Gmail, prende CORS y el filtro, y enciende el servidor (`beego.Run()`). |
| `conf/app.conf` | Configuración de Beego: el **puerto 8080** y el modo (`dev` / `prod`). |
| `routers/router.go` | **Todas** las rutas `/v1/...` del MID, en un solo archivo. |
| `controllers/` | Los controllers. Los de finanzas están en `controllers/finanzas/`. |
| `services/` | La lógica. Los de finanzas están en `services/finanzas/`. |
| `models/` | Los structs (la forma de los datos), uno por módulo. |
| `helpers/` | Las herramientas comunes. |
| `go.mod` / `go.sum` | La lista de librerías que usa el proyecto y sus versiones (como el `package.json` de Angular). |
| `credentials/`, `token/` | Archivos locales que **ignora git** (`.gitignore`). Ningún código los usa. **No los subas.** |
| `GUIA_FINANZAS.md` | Esta guía. |

---

## 4. Finanzas, archivo por archivo

### Rutas de finanzas (`routers/router.go`)
| Ruta | Para qué |
|---|---|
| `GET /v1/resumen-financiero/:id` | El resumen del Panel |
| `GET /v1/movimientos/usuario/:id` | Los movimientos de un usuario (con filtros) |
| `POST /v1/movimientos` · `PUT` y `DELETE /v1/movimientos/:id` | Crear, editar y borrar un movimiento |
| `POST /v1/movimientos/importar` | Importar las filas del Excel |
| `GET /v1/metas/usuario/:id` · `POST /v1/metas` · `PUT` y `DELETE /v1/metas/:id` | Metas |
| `PUT /v1/metas/:id/abono` | Abonar dinero a una meta |
| `GET /v1/inversiones/usuario/:id` · `POST /v1/inversiones` · `PUT` y `DELETE /v1/inversiones/:id` | Inversiones |
| `GET /v1/movimientos/usuario/:id/exportar` · `GET /v1/inversiones/usuario/:id/exportar` | Exportar (**hoy el cliente no las usa**: arma el Excel solo) |
| `GET /v1/admin/finanzas` · `GET /v1/admin/libro-mayor` | Finanzas de todos los usuarios, para el admin |

### `controllers/finanzas/`: solo leen, llaman y responden
| Archivo | Funciones |
|---|---|
| `finanzas.go` | `GetResumenFinanciero`. También define `FinanzasController` y `leerFiltros` (lee de la URL los filtros opcionales del libro mayor: `?tipo=&desde=&hasta=&q=&categoria=`). |
| `libro_mayor.go` | `GetMovimientos` · `PostMovimiento` · `PutMovimiento` · `DeleteMovimiento` |
| `metas.go` | `GetMetas` · `PostMeta` · `PutMeta` · `PutAbonoMeta` · `DeleteMeta` |
| `inversiones.go` | `GetInversiones` · `PostInversion` · `PutInversion` · `DeleteInversion` |
| `excel.go` | `PostImportarMovimientos` · `GetExportarMovimientos` · `GetExportarInversiones` |
| `admin.go` | `GetAdminFinanzas` · `GetAdminLibroMayor` |

### `services/finanzas/`: la lógica
| Archivo | Qué hace y funciones principales |
|---|---|
| `resumen.go` | `ResumenFinanciero`: ingresos, gastos, balance, **salud financiera**, gasto por categoría y los últimos 5 movimientos. |
| `libro_mayor.go` | `LibroMayor` (lista con filtros y totales) · `CrearMovimiento` · `EditarMovimiento` · `BorrarMovimiento` · `validarFiltros` (revisa fechas y tipo). |
| `metas.go` | `MetasUsuario` · `CrearMeta` · `EditarMeta` · `AbonarMeta` · `BorrarMeta` · `validarMeta` (nombre, monto objetivo, fecha). |
| `inversiones.go` | `InversionesUsuario` (lista, totales y datos de la gráfica) · `CrearInversion` · `EditarInversion` · `BorrarInversion` · `validarInversion`. |
| `excel.go` | `ImportarMovimientos`: revisa el modo (`validar` o `confirmar`), el límite de filas y cada fila (`revisarFilas`), y guarda **todo o nada** (`guardarMovimientos`). También `ExportarMovimientos` y `ExportarInversiones`. |
| `admin.go` | `FinanzasAdmin` y `LibroMayorAdmin`: los datos de **todos** los usuarios. |
| `apoyo.go` | Funciones que usan los demás: categorías por id y por nombre, `usuarioExiste`, **`registroDelUsuario`** (revisa que el dato sea del usuario), **`borrarRegistro`** (no borra: deja `Activo = false`), `armarMovimiento` (traduce el formato del CRUD al de la página) y **`saludFinanciera`**. |
| `errores.go` | **Todos** los mensajes de error de finanzas, en un solo lugar, con su código HTTP. También `LimiteFilasExcel = 1000`. |

### `models/finanzas.go`
La forma de los datos: cómo llegan del CRUD (`Movimiento` con `Nombre`, `Monto`, `EsIngreso`...) y cómo se devuelven a la página (`concepto`, `valor`, `tipo`...). También `FilaExcel` (una fila del Excel) y `DatosImportar`.

> **¿Por qué hay dos formatos?** El CRUD usa los nombres de la base de datos. La página usa nombres más claros.
> El MID **traduce** entre los dos (`armarMovimiento`). Así, si cambia la base, la página no se entera.

---

## 5. Helpers (`helpers/`): las herramientas de todos

| Archivo | Qué hace | Funciones |
|---|---|---|
| `crud.go` | **Habla con los CRUD** por HTTP. Si el CRUD está apagado → 502. | `ConsultarUno` · `ConsultarLista` · `Crear` · `Actualizar` · `Borrar` |
| `respuestas.go` | Leer la petición y responder siempre igual. | `LeerId` · `LeerBody` · `Responder` · `ResponderError` (responde `{"error": "mensaje"}`) |
| `errores.go` | El error con código HTTP. | `NuevoError(http.StatusBadRequest, "mensaje")` |
| `filtro.go` | **El portero.** Antes de cada ruta revisa el token, los permisos del admin y **que cada quien pida solo sus datos**. | `FiltroAutenticacion` · `DuenoQuePide` · `EsAdmin` · `IdUsuarioDeLaSesion` |
| `token.go` | Crea y lee los tokens (JWT): el de la sesión (8 horas) y los temporales del código del login y del registro. | `CrearToken` · `LeerToken` · `RevocarToken` (logout) |
| `seguridad.go` | Cifra claves y códigos con bcrypt y genera el código de 6 números. | `Cifrar` · `CoincideCifrado` · `NumeroAleatorio` |
| `correo.go` | Envía correos por Gmail (SMTP). Sin Gmail y en modo dev, el correo se imprime en la consola. | `EnviarCorreo` |
| `google.go` | Verifica con Google el inicio de sesión con Google. | `VerificarTokenGoogle` |
| `urls.go` | Las direcciones de los 5 CRUD (salen del `.env`; si no están, usa `localhost`). | `CargarUrls` |

---

## 6. Los demás módulos (una línea cada uno)

### `services/`
| Archivo | Qué hace |
|---|---|
| `auth.go` | Usuarios: login con código, perfil, contraseña, Google, política de datos. |
| `registro.go` | **Registro con confirmación de correo**: la cuenta se crea solo cuando la persona escribe el código (tabla `registro_pendiente`). |
| `correos.go` | Correos de aviso: bienvenida, curso nuevo y respuesta de una PQR. |
| `educacion.go` | Cursos, lecciones y progreso del usuario. |
| `quiz.go` | Cuestionarios de las clases. |
| `textos_educacion.go` · `textos_alianzas.go` | Textos de las páginas que el admin puede editar. |
| `negocio.go` | Alianzas: bancos aliados y sus productos. |
| `soporte.go` | PQR y preguntas frecuentes. |
| `general.go` | Ruta de prueba (`/v1/estado`) y el dashboard general. |
| `usuarios_admin.go` · `roles_admin.go` · `actividad_admin.go` | Admin: usuarios, roles y permisos, bitácora. |
| `cursos_admin.go` · `maestros_educacion.go` | Admin: cursos, escuelas e instructores. |
| `aliados_admin.go` · `ofertas_admin.go` · `ficha_admin.go` | Admin: aliados, ofertas y su ficha comercial. |

### `controllers/`
Uno por módulo, con el mismo patrón de 3 pasos: `auth.go`, `educacion.go`, `negocio.go`, `soporte.go`, `general.go` y los `*_admin.go`.
`guia_auth.go` **no tiene código**: es una guía para probar el login y el registro en Postman.

### `models/`
Uno por CRUD: `auth.go`, `finanzas.go`, `educacion.go`, `negocio.go`, `soporte.go`.
`general.go` tiene `Ref` (una llave foránea tal como llega del CRUD: `{"Id": 1}`).

### Pruebas (`*_test.go`)
Simulan los CRUD **en memoria**, así que no necesitan la base de datos. Se corren con `go test ./...`.

---

## 7. Quiero cambiar…

| Qué | Dónde |
|---|---|
| Un mensaje de error de finanzas | `services/finanzas/errores.go` |
| Una validación (monto mínimo, fecha...) | La función `validar...` del service de ese tema |
| El límite de filas del Excel | `LimiteFilasExcel` en `services/finanzas/errores.go` (y el texto `errDemasiadasFilas`, que dice "1000" a mano) |
| La regla de salud financiera | `saludFinanciera` en `services/finanzas/apoyo.go` |
| Una ruta | `routers/router.go` (y si es pública, `rutasPublicas` en `helpers/filtro.go`) |
| La dirección de un CRUD | `.env` (lo lee `helpers/urls.go`) |
| El puerto del MID | `conf/app.conf` |
| El diseño de los correos | `services/auth.go` (`enviarCodigoPorCorreo`) y `services/correos.go` (`plantillaCorreo`) |
| Cuánto dura la sesión | `DuracionToken` en `helpers/token.go` |

---

## 8. Cosas que un jurado puede notar (y cómo responder)

- **"¿Por qué el MID valida si Angular ya valida?"** → Porque el cliente se puede saltar (F12, Postman). *"El cliente valida para ayudar al usuario; el MID valida para proteger los datos."*
- **"¿Un usuario puede ver o editar datos de otro?"** → No. El filtro y `DuenoQuePide` sacan el usuario **del token**, no de lo que manda la página. Si pide un registro ajeno, responde **404**, para no revelar que existe. El admin sí puede ver todo.
- **"¿Por qué no se borra de verdad?"** → `borrarRegistro` deja `Activo = false`. Así no se pierde la historia y se puede revisar después.
- **"Si falla la fila 300 de 500 del Excel, ¿qué pasa?"** → Se guarda **todo o nada**: si una falla al guardar, se desactivan las que ya se habían guardado.
- **"¿Por qué existen las rutas `/exportar` si el cliente no las usa?"** → Quedaron listas en el MID, pero el cliente arma el Excel solo en el navegador. Es honesto decirlo: *"están disponibles para otro cliente, como una app móvil"*.
- **"¿Qué pasa si un CRUD está apagado?"** → `helpers/crud.go` responde **502** con un mensaje claro, en vez de que el MID se caiga.
- **"¿Dónde están las claves?"** → En el `.env`, que no se sube a git. Las contraseñas y los códigos se guardan **cifrados con bcrypt**.
>>>>>>> f9ac36d0e99fa81e060ccdf1bef5c72dd704ce02
