package controllers

// ============================================================================
// GUIA DEL FLUJO DE AUTENTICACION (rama barreto)
// Todas las rutas van al MID: http://localhost:8080
// Body en JSON (en Postman: Body -> raw -> JSON).
// "sin token" = ruta publica. "con token" = Authorization: Bearer <token>
// ============================================================================
//
// ----------------------------------------------------------------------------
// 0. ANTES DE PROBAR
// ----------------------------------------------------------------------------
//
//   1. Encender crud_auth (8081). Para la parte E tambien crud_soporte (8085),
//      ahi queda el historial de los cambios que hace el admin.
//   2. Encender el MID desde la carpeta api_mid:  go run .
//      No debe salir el aviso de JWT_SECRETO (llenarlo en MID_FINANCEUP/.env).
//   3. En Postman crear un Environment con:  url = http://localhost:8080/v1
//      token y token_verificacion (vacios).
//      En la coleccion: Authorization -> Bearer Token -> {{token}}
//   4. En los pasos 1, 2 y 3, en Scripts -> Post-response, pegar:
//        const r = pm.response.json();
//        if (r.token) pm.environment.set("token", r.token);
//        if (r.token_verificacion) pm.environment.set("token_verificacion", r.token_verificacion);
//   5. Los usuarios de prueba de la base tienen correos falsos (@email.com):
//      el codigo nunca les llega. Usar un correo real (registrarse en el paso 1
//      o cambiar el correo de uno en pgAdmin). Su clave es Financeup2026*
<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
//   6. Los codigos al correo se prenden con CODIGOS_POR_CORREO=true en el .env
//      y salen del Gmail de SMTP_USUARIO / SMTP_CLAVE (ver .env.example).
//      Sin Gmail y en modo dev, el codigo aparece en la consola del MID.
//      Con CODIGOS_POR_CORREO=false nadie usa codigo: el registro y el paso 2
//      entregan la sesion directo y el paso 5 cambia la clave en un solo paso.
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
//
// ----------------------------------------------------------------------------
// A. REGISTRO (solo la primera vez)
// ----------------------------------------------------------------------------
//
// PASO 1. Registrarse (deja la sesion iniciada: entrega el token de una vez)
//   POST /v1/registro   (sin token)
<<<<<<< HEAD
<<<<<<< HEAD
//   Body (obligatorios: nombre, apellido, email, contrasena, acepta_terminos):
=======
//   Body (obligatorios: nombre, apellido, email, contrasena, fecha_nacimiento,
//         acepta_terminos y version_politica):
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
//   Body (obligatorios: nombre, apellido, email, contrasena, fecha_nacimiento,
//         acepta_terminos y version_politica):
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
//     {
//       "nombre": "Laura",
//       "apellido": "Gomez",
//       "email": "laura.gomez@email.com",
//       "contrasena": "Financeup2026",
<<<<<<< HEAD
<<<<<<< HEAD
//       "acepta_terminos": true,
=======
//       "fecha_nacimiento": "1998-04-12",
//       "acepta_terminos": true,
//       "version_politica": "1.0",
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
//       "fecha_nacimiento": "1998-04-12",
//       "acepta_terminos": true,
//       "version_politica": "1.0",
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
//       "id_tipo_documento": 1,
//       "cedula": "1098765432",
//       "telefono": "3157778899",
//       "ciudad": "Bogota",
//       "direccion": "Calle 45 # 12-30"
//     }
//   Reglas: nombre y apellido minimo 3 letras; contrasena de 8 a 72
<<<<<<< HEAD
<<<<<<< HEAD
//   caracteres con una mayuscula y un numero; la cedula no se puede repetir.
=======
//   caracteres con una mayuscula y un numero; la cedula no se puede repetir;
//   hay que ser mayor de 18 anos (tambien al cambiar la fecha en el perfil).
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
//   caracteres con una mayuscula y un numero; la cedula no se puede repetir;
//   hay que ser mayor de 18 anos (tambien al cambiar la fecha en el perfil).
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
//   id_tipo_documento: 1 = CC, 2 = CE, 3 = Pasaporte, 4 = NIT.
//   Al registrarse queda con el rol "Usuario".
//   Respuesta 201 (igual que el paso 3 del login, con otro mensaje):
//     {
//       "mensaje": "Usuario registrado",
//       "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
//       "expira_en": 28800,
//       "id_usuario": 7,
//       "nombre": "Laura",
//       "apellido": "Gomez",
//       "email": "laura.gomez@email.com",
//       "rol": "user",
<<<<<<< HEAD
<<<<<<< HEAD
//       "estado": "activo"
//     }
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
//       "estado": "activo",
//       "debe_aceptar_politica": false
//     }
//   version_politica debe ser la vigente ("1.0"); si no, responde 400.
//   CON CODIGOS_POR_CORREO=true la cuenta TODAVIA NO SE CREA: los datos esperan
//   en la tabla registro_pendiente y se envia el codigo al correo:
//     { "mensaje": "Te enviamos un codigo a tu correo para confirmar la cuenta",
<<<<<<< HEAD
//       "requiere_codigo": true, "id_usuario": 7, "token_verificacion": "eyJ..." }
//   Se confirma con el PASO 3 (mismo body); ese paso entrega la sesion.
//   Si no confirma, en el paso 2 se le envia otra vez el codigo de confirmar.
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
//       "requiere_codigo": true, "token_verificacion": "eyJ..." }
//   (con los codigos prendidos solo se guardan nombre, apellido, email,
//   contrasena, fecha_nacimiento y version_politica; telefono, ciudad y
//   direccion se llenan despues en el perfil)
//
// PASO 1B. Confirmar el correo (crea la cuenta y entrega la sesion, como el paso 3)
//   POST /v1/registro/verificar   (sin token)
//   Body: { "token_verificacion": "{{token_verificacion}}", "codigo": "123456" }
//   Codigo mal: 401 "El codigo no es correcto" (5 intentos). Vencido: 401.
//   Si el token vencio (30 min) o el registro ya no existe: 401 "Registrate de nuevo".
//
// PASO 1C. Reenviar el codigo del registro (maximo uno por minuto)
//   POST /v1/registro/reenviar   (sin token)
//   Body: { "token_verificacion": "{{token_verificacion}}" }
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
//
// ----------------------------------------------------------------------------
// B. INICIO DE SESION (cada vez que se entra)
// ----------------------------------------------------------------------------
//
// PASO 2. Correo y contrasena (envia un codigo que vence en 10 minutos)
//   POST /v1/login   (sin token)
//   Body:
//     { "email": "laura.gomez@email.com", "contrasena": "Financeup2026" }
//   Respuesta 200 (guardar el token_verificacion para el paso 3):
//     { "id_usuario": 7, "mensaje": "Te enviamos un codigo de verificacion a tu correo",
//       "requiere_codigo": true, "token_verificacion": "eyJhbGciOiJIUzI1NiIs..." }
//   El token_verificacion dura 10 minutos y SOLO sirve para los pasos 3 y 3b:
//   con el no se puede entrar a ninguna otra ruta.
<<<<<<< HEAD
<<<<<<< HEAD
=======
//   TODOS LOS ROLES USAN CODIGO: el administrador tambien sigue al paso 3.
//   Solo con CODIGOS_POR_CORREO apagado (en el .env) nadie usa codigo: la
//   respuesta ya es la sesion con "requiere_codigo": false.
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
//   TODOS LOS ROLES USAN CODIGO: el administrador tambien sigue al paso 3.
//   Solo con CODIGOS_POR_CORREO apagado (en el .env) nadie usa codigo: la
//   respuesta ya es la sesion con "requiere_codigo": false.
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
//
// PASO 3. Codigo del login (entrega el token de la sesion, dura 8 horas)
//   POST /v1/login/verificar   (sin token)
//   Body (el usuario sale del token_verificacion, ya no se manda id_usuario):
//     { "token_verificacion": "{{token_verificacion}}", "codigo": "654321" }
//   Respuesta 200:
//     {
//       "mensaje": "Inicio de sesion exitoso",
//       "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
//       "expira_en": 28800,
//       "id_usuario": 7,
//       "nombre": "Laura",
//       "apellido": "Gomez",
//       "email": "laura.gomez@email.com",
//       "rol": "user",
<<<<<<< HEAD
<<<<<<< HEAD
//       "estado": "activo"
//     }
//   "rol" es "admin" si el usuario tiene el rol Administrador; si no, "user".
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
//       "estado": "activo",
//       "debe_aceptar_politica": false
//     }
//   "rol" es "admin" si el usuario tiene el rol Administrador; si no, "user".
//   "roles" son los nombres de sus roles y "permisos" los del panel que le dan
//   ("usuarios.ver", "pqr.responder"...). Van dentro del token: si un admin le
//   cambia el rol o los permisos del rol, debe iniciar sesion de nuevo.
//   "debe_aceptar_politica" es true si un usuario normal todavia no acepto la
//   version vigente (cuenta creada por el admin, con Google o politica nueva):
//   la pagina le muestra la politica y llama al PASO 4b antes de dejarlo seguir.
//   Para el admin siempre es false.
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
//
// PASO 3b. Reenviar el codigo (solo si no llego; esperar 1 minuto entre codigos)
//   POST /v1/login/reenviar   (sin token)
//   Body:
//     { "token_verificacion": "{{token_verificacion}}" }
//   Respuesta 200:
//     { "mensaje": "Te enviamos un codigo nuevo a tu correo", "id_usuario": 7 }
//
// PASO 3c. Entrar con Google (no se prueba en Postman: el id_token lo da el
// boton de Google en la pagina). Necesita GOOGLE_CLIENT_ID en el .env.
//   POST /v1/login/social   (sin token)
//   Body:
//     { "proveedor": "google", "id_token": "<el que entrega Google>" }
//   Responde igual que el paso 3. "apple" y "facebook" responden 501.
//
// ----------------------------------------------------------------------------
// C. CON LA SESION INICIADA (todas con token)
// ----------------------------------------------------------------------------
//
// PASO 4. Ver el perfil (el id de la URL debe ser el propio; el admin ve todos)
//   GET /v1/perfil/7   (con token, sin body)
//   Respuesta 200:
//     { "id_usuario": 7, "nombre": "Laura", "apellido": "Gomez",
//       "email": "laura.gomez@email.com", "tipo_documento": "CC",
//       "cedula": "1098765432", "telefono": "3157778899", "ciudad": "Bogota",
//       "direccion": "Calle 45 # 12-30", "fecha_nacimiento": "",
<<<<<<< HEAD
<<<<<<< HEAD
//       "estado": "activo", "rol": "user" }
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
//       "estado": "activo", "rol": "user",
//       "version_politica": "1.0",
//       "fecha_aceptacion_terminos": "2026-11-27T15:00:00Z" }
//
// PASO 4b. Aceptar la politica de datos (cuando debe_aceptar_politica es true)
//   PUT /v1/perfil/7/politica   (con token)
//   Body:
//     { "acepta_terminos": true, "version_politica": "1.0" }
//   Respuesta 200: el perfil del paso 4 con la version y la fecha de aceptacion.
//   Errores 400: acepta_terminos en false o una version que no es la vigente.
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
//
// PASO 5. Cambiar la contrasena (opcional)
//   PUT /v1/perfil/7/contrasena   (con token)
//   Body:
//     { "contrasena_actual": "Financeup2026", "contrasena_nueva": "Financeup2027" }
//   Respuesta 200:
//     { "mensaje": "Contrasena actualizada" }
<<<<<<< HEAD
<<<<<<< HEAD
=======
//   CON CODIGOS_POR_CORREO=true va en 2 envios del mismo PUT:
//     1) el body de arriba -> { "mensaje": "Te enviamos un codigo...", "requiere_codigo": true }
//     2) el mismo body con "codigo": "123456" -> { "mensaje": "Contrasena actualizada" }
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
//   CON CODIGOS_POR_CORREO=true va en 2 envios del mismo PUT:
//     1) el body de arriba -> { "mensaje": "Te enviamos un codigo...", "requiere_codigo": true }
//     2) el mismo body con "codigo": "123456" -> { "mensaje": "Contrasena actualizada" }
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
//
// PASO 6. Cerrar sesion (despues el token ya no sirve: volver al paso 2)
//   POST /v1/logout   (con token, sin body)
//   Respuesta 200:
//     { "mensaje": "Sesion cerrada" }
//
<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
//   POST /v1/logout/todas   (con token, sin body: cierra la sesion en todos los navegadores)
//   Respuesta 200:
//     { "mensaje": "Se cerraron todas las sesiones" }
//
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// ----------------------------------------------------------------------------
// D. RECUPERAR LA CONTRASENA (sin token)
// ----------------------------------------------------------------------------
//
// PASO 7. Pedir el codigo (vence en 15 minutos; siempre responde lo mismo
// para no revelar que correos estan registrados)
//   POST /v1/recuperar-contrasena   (sin token)
//   Body:
//     { "email": "laura.gomez@email.com" }
//   Respuesta 200:
//     { "mensaje": "Si el correo esta registrado, te enviamos un codigo" }
//
// PASO 8. Poner la contrasena nueva (tambien quita el bloqueo de 15 minutos)
//   PUT /v1/recuperar-contrasena   (sin token)
//   Body:
//     { "email": "laura.gomez@email.com", "codigo": "112233",
//       "contrasena_nueva": "Financeup2028" }
//   Respuesta 200:
//     { "mensaje": "Contrasena actualizada" }
//   Despues se vuelve al paso 2 con la contrasena nueva.
//
// ----------------------------------------------------------------------------
// E. ADMINISTRAR USUARIOS (con token de un usuario con rol Administrador)
// ----------------------------------------------------------------------------
// Si el token no es de admin responde 403. El admin no puede cambiarse
// su propio rol ni su propio estado. Cada cambio queda en el historial
// (soporte.registro_actividad) y al usuario se le cierran las sesiones:
// debe volver a entrar (paso 2) para que el cambio se le note.
//
// PASO 9. Ver todos los usuarios con su rol
//   GET /v1/admin/usuarios   (con token de admin, sin body)
//   Respuesta 200 (lista, del mas nuevo al mas viejo):
//     [ { "id_usuario": 7, "nombre": "Laura", "apellido": "Gomez",
//         "email": "laura.gomez@email.com", "telefono": "3157778899",
//         "cedula": "1098765432", "estado": "activo", "activo": true,
//         "rol": "user", "roles": ["Usuario"],
//         "fecha_registro": "2026-10-22T15:04:05Z", "ultima_sesion": null } ]
//   "roles" trae el nombre real (Administrador, Asesor, Usuario, Gerente).
//   "ultima_sesion" es null si nunca ha entrado.
//
// PASO 10. Cambiar el rol (queda con un solo rol)
//   PUT /v1/admin/usuarios/7/rol   (con token de admin)
//   Body ("admin", "user" o el nombre real del rol):
//     { "rol": "admin" }
//   Respuesta 200:
//     { "mensaje": "Rol actualizado. El usuario debe iniciar sesion de nuevo.",
//       "id_usuario": 7, "rol": "admin", "roles": ["Administrador"] }
//
// PASO 11. Activar, suspender o inactivar una cuenta
//   PUT /v1/admin/usuarios/7/estado   (con token de admin)
//   Body (estado: activo, suspendido o inactivo; el motivo es obligatorio
//   para suspender o inactivar, minimo 5 caracteres):
//     { "estado": "suspendido", "motivo": "Actividad sospechosa" }
//   Respuesta 200:
//     { "mensaje": "Estado actualizado", "id_usuario": 7, "estado": "suspendido" }
//   "inactivo" se usa en vez de borrar la cuenta. Para reactivarla:
//     { "estado": "activo" }
//
//   El resto de la pagina de admin no necesita rutas nuevas:
//     editar datos      -> directo al CRUD: GET /v1/usuario/7, cambiar campos
//                          y PUT /v1/usuario/7 con el objeto COMPLETO
//     crear usuario     -> paso 1 y luego paso 10
//     restablecer clave -> paso 7
//     ver su historial  -> CRUD soporte: GET /v1/registro_actividad?query=id_usuario:7
//
// ----------------------------------------------------------------------------
// ERRORES COMUNES (todos responden { "error": "mensaje" })
// ----------------------------------------------------------------------------
//   400  Datos invalidos (contrasena debil, correo mal escrito, falta un campo)
//   400  "No se pudo guardar..." (la cedula o el correo ya existen en la base)
//   400  "No puedes cambiar tu propio rol" / "...el estado de tu propia cuenta"
//   400  "Ese rol no existe" / "El estado debe ser activo, inactivo o suspendido"
//   401  "Correo o contrasena incorrectos"
//   401  "El codigo no es correcto" / "El codigo vencio. Pide uno nuevo."
//   401  "Inicia sesion de nuevo para recibir un codigo" (pasos 3 y 3b sin
//        token_verificacion, o ya vencio: volver al paso 2)
//   401  "La sesion no es valida" (sin token, vencido, despues del logout
//        o despues de que un admin le cambio el rol o el estado)
//   403  "No puedes ver ni cambiar datos de otro usuario"
<<<<<<< HEAD
<<<<<<< HEAD
//   403  "Solo un administrador puede ver esta informacion"
=======
//   403  "Tu rol no tiene permiso para esta accion" (rutas /v1/admin/*)
//   403  "Solo un Administrador puede cambiar la cuenta de otro Administrador"
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
//   403  "Tu rol no tiene permiso para esta accion" (rutas /v1/admin/*)
//   403  "Solo un Administrador puede cambiar la cuenta de otro Administrador"
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
//   403  "Tu cuenta esta suspendida..." / "...inactiva..." (al iniciar sesion)
//   404  "El usuario no existe"
//   409  "Ya existe un usuario con ese correo" / "El usuario ya esta suspendido"
//   423  "Cuenta bloqueada..." (5 intentos fallidos: esperar 15 minutos)
//   429  "Ya te enviamos un codigo hace menos de un minuto"
//   501  Login con Apple o Facebook (todavia no existe)
//   502  "No fue posible comunicarse con un CRUD" (el CRUD esta apagado)
//   503  Falta GOOGLE_CLIENT_ID en el .env (login con Google), o Gmail no
//        esta configurado y el MID no esta en modo dev
//
// ----------------------------------------------------------------------------
// TIEMPOS (se cambian en services/auth.go)
// ----------------------------------------------------------------------------
//   Codigo del login ................... 10 minutos (minutosCodigoLogin)
//   Codigo para recuperar contrasena ... 15 minutos (minutosCodigoRecuperar)
//   Espera entre codigos ............... 60 segundos (segundosEntreCodigos)
//   Bloqueo por intentos fallidos ...... 15 minutos tras 5 intentos
//   Duracion de la sesion (token) ...... 8 horas (helpers/token.go)
//
<<<<<<< HEAD
<<<<<<< HEAD
// Correos: salen por Gmail si existen api_mid/credentials/credentials.json y
// api_mid/token/token.json. Sin ellos, en modo dev el codigo sale en la consola
// del MID. Si Gmail deja de enviar (pasa cada 7 dias mientras la app de Google
// esta "en prueba"): borrar token/token.json, arrancar el MID y autorizar otra vez.
=======
// Correos: salen por el SMTP de Gmail con SMTP_USUARIO y SMTP_CLAVE del .env
// (ver helpers/correo.go). Los codigos se piden solo con CODIGOS_POR_CORREO=true.
// Sin cuenta de Gmail, en modo dev el correo sale en la consola del MID.
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
// Correos: salen por el SMTP de Gmail con SMTP_USUARIO y SMTP_CLAVE del .env
// (ver helpers/correo.go). Los codigos se piden solo con CODIGOS_POR_CORREO=true.
// Sin cuenta de Gmail, en modo dev el correo sale en la consola del MID.
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// ============================================================================
