package services

import (
	"fmt"
<<<<<<< HEAD
<<<<<<< HEAD
	"net/http"
	"net/mail"
	"net/url"
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	"html"
	"net/http"
	"net/mail"
	"net/url"
	"os"
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

// ============================================================
// SERVICE DE USUARIOS (crud_auth)
// Registro, login con codigo, Google, contrasenas y sesion.
// ============================================================

// Tiempos y limites
const (
	minutosCodigoLogin      = 10 // vigencia del codigo del login
	minutosCodigoRecuperar  = 15 // vigencia del codigo para recuperar la clave
	segundosEntreCodigos    = 60 // maximo un codigo por minuto
	intentosAntesDeBloquear = 5
	minutosDeBloqueo        = 15
)

<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// codigosPorCorreo dice si se pide el codigo de 6 numeros al correo al
// crear la cuenta, iniciar sesion y cambiar la contrasena.
// Para prenderlo: CODIGOS_POR_CORREO=true en el archivo .env del MID
// (LOGIN_CON_CODIGO=true, el nombre anterior, tambien sirve).
func codigosPorCorreo() bool {
	return os.Getenv("CODIGOS_POR_CORREO") == "true" || os.Getenv("LOGIN_CON_CODIGO") == "true"
}

// textosDelCodigo: asunto del correo y para que sirve el codigo.
var textosDelCodigo = map[string][2]string{
	"login_2fa":            {"Tu codigo para iniciar sesion en FinanceUp", "iniciar sesion"},
	"verificar_registro":   {"Confirma tu correo en FinanceUp", "confirmar tu correo y activar"},
	"cambiar_contrasena":   {"Codigo para cambiar tu contrasena de FinanceUp", "cambiar la contrasena"},
	"recuperar_contrasena": {"Codigo para recuperar tu contrasena de FinanceUp", "recuperar la contrasena"},
}

// propositoDelLogin: si la cuenta no ha confirmado el correo, el codigo del
// login sirve para confirmarlo; si ya lo confirmo, es el codigo normal.
// Solo aplica a cuentas ANTIGUAS: el registro nuevo (registro.go) ya no
// crea cuentas sin confirmar (las viejas se borran con 16_borrar_cuentas_sin_confirmar.sql).
func propositoDelLogin(usuario models.Usuario) string {
	if !usuario.EmailVerificado {
		return "verificar_registro"
	}
	return "login_2fa"
}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// ------------------------------------------------------------
// Apoyo: usuarios, roles y validaciones
// ------------------------------------------------------------

// BuscarUsuario trae un usuario por su id (lo usan otros modulos).
func BuscarUsuario(id int) (models.Usuario, error) {
	var usuario models.Usuario
	err := helpers.ConsultarUno(fmt.Sprintf("%s/usuario/%d", helpers.UrlCrudAuth, id), &usuario, "El usuario no existe")
	return usuario, err
}

// buscarUsuarioPorEmail devuelve el usuario y si existe.
func buscarUsuarioPorEmail(email string) (models.Usuario, bool, error) {

	var usuarios []models.Usuario

	if err := helpers.ConsultarLista(helpers.UrlCrudAuth+"/usuario?query=email:"+url.QueryEscape(email), &usuarios); err != nil {
		return models.Usuario{}, false, err
	}

	if len(usuarios) == 0 {
		return models.Usuario{}, false, nil
	}

	return usuarios[0], true, nil
}

// NombresUsuarios devuelve id -> "Nombre Apellido" de todos (lo usan otros modulos).
func NombresUsuarios() (map[int]string, error) {

	var usuarios []models.Usuario

	if err := helpers.ConsultarLista(helpers.UrlCrudAuth+"/usuario?limit=10000", &usuarios); err != nil {
		return nil, err
	}

	nombres := map[int]string{}
	for _, usuario := range usuarios {
		nombres[usuario.Id] = usuario.Nombre + " " + usuario.Apellido
	}

	return nombres, nil
}

// normalizarEmail deja el correo en minuscula y revisa que sea valido.
func normalizarEmail(email string) (string, error) {

	email = strings.ToLower(strings.TrimSpace(email))
	invalido := helpers.NuevoError(http.StatusBadRequest, "El correo no es valido")

	// Comas y dos puntos se rechazan porque rompen el ?query= del CRUD
	direccion, err := mail.ParseAddress(email)
	if err != nil || direccion.Address != email || strings.ContainsAny(email, ",:") {
		return "", invalido
	}

	dominio := email[strings.LastIndex(email, "@")+1:]
	if !strings.Contains(dominio, ".") || utf8.RuneCountInString(email) > 150 {
		return "", invalido
	}

	return email, nil
}

// validarContrasena: minimo 8, una mayuscula, un numero y maximo 72 (como la pagina).
func validarContrasena(clave string) error {

	if utf8.RuneCountInString(clave) < 8 {
		return helpers.NuevoError(http.StatusBadRequest, "La contrasena debe tener minimo 8 caracteres")
	}

	if len(clave) > helpers.LargoMaximoClave {
		return helpers.NuevoError(http.StatusBadRequest, fmt.Sprintf("La contrasena no puede tener mas de %d caracteres", helpers.LargoMaximoClave))
	}

	tieneMayuscula, tieneNumero := false, false
	for _, letra := range clave {
		tieneMayuscula = tieneMayuscula || unicode.IsUpper(letra)
		tieneNumero = tieneNumero || unicode.IsDigit(letra)
	}

	if !tieneMayuscula || !tieneNumero {
		return helpers.NuevoError(http.StatusBadRequest, "La contrasena debe tener al menos una mayuscula y un numero")
	}

	return nil
}

// revisarEstado dice si la cuenta puede entrar (activo, inactivo o suspendido).
func revisarEstado(usuario models.Usuario) error {

	if !usuario.Activo {
		return helpers.NuevoError(http.StatusForbidden, "Esta cuenta fue desactivada. Comunicate con soporte.")
	}

	switch usuario.Estado {
	case "activo":
		return nil
	case "suspendido":
		return helpers.NuevoError(http.StatusForbidden, "Tu cuenta esta suspendida temporalmente. Comunicate con soporte para mas informacion.")
	case "inactivo":
		return helpers.NuevoError(http.StatusForbidden, "Tu cuenta esta inactiva. Comunicate con soporte para activarla.")
	}

	return helpers.NuevoError(http.StatusForbidden, "Tu cuenta no puede iniciar sesion. Comunicate con soporte.")
}

// asignarRolUsuario le da el rol "Usuario" a una cuenta nueva.
func asignarRolUsuario(idUsuario int) error {

	var roles []models.Rol

	if err := helpers.ConsultarLista(helpers.UrlCrudAuth+"/rol?query=nombre_rol:Usuario", &roles); err != nil {
		return err
	}

	if len(roles) == 0 {
		return helpers.NuevoError(http.StatusInternalServerError, "No existe el rol Usuario en la base de datos")
	}

	asignacion := models.UsuarioRol{IdUsuario: &models.Ref{Id: idUsuario}, IdRol: &models.Ref{Id: roles[0].Id}, Activo: true}

	return helpers.Crear(helpers.UrlCrudAuth+"/usuario_rol", asignacion, nil)
}

// rolesDelUsuario devuelve los nombres de sus roles (Administrador, Usuario...).
func rolesDelUsuario(idUsuario int) ([]string, error) {

	var asignaciones []models.UsuarioRol

	if err := helpers.ConsultarLista(fmt.Sprintf("%s/usuario_rol?query=id_usuario:%d,activo:true&limit=1000", helpers.UrlCrudAuth, idUsuario), &asignaciones); err != nil {
		return nil, err
	}

	roles := []string{}

	for _, asignacion := range asignaciones {

		if asignacion.IdRol == nil {
			continue
		}

		var rol models.Rol
		if helpers.ConsultarUno(fmt.Sprintf("%s/rol/%d", helpers.UrlCrudAuth, asignacion.IdRol.Id), &rol, "") == nil {
			roles = append(roles, rol.NombreRol)
		}
	}

	return roles, nil
}

// rolPrincipal: "admin" si es Administrador, si no "user" (lo que usa la pagina).
func rolPrincipal(roles []string) string {
	for _, rol := range roles {
		if strings.EqualFold(rol, "Administrador") {
			return "admin"
		}
	}
	return "user"
}

// buscarCredencial trae la clave cifrada del usuario (si tiene).
func buscarCredencial(idUsuario int) (models.Credencial, bool, error) {

	var credenciales []models.Credencial

	if err := helpers.ConsultarLista(fmt.Sprintf("%s/credencial?query=id_usuario:%d", helpers.UrlCrudAuth, idUsuario), &credenciales); err != nil {
		return models.Credencial{}, false, err
	}

	if len(credenciales) == 0 {
		return models.Credencial{}, false, nil
	}

	return credenciales[0], true, nil
}

// auditar guarda un evento en auditoria_login (si falla, no detiene nada).
func auditar(idUsuario int, tipoEvento string, exitoso bool, ip string, navegador string) {

	estado := "exitoso"
	if !exitoso {
		estado = "fallido"
	}

	helpers.Crear(helpers.UrlCrudAuth+"/auditoria_login", models.AuditoriaLogin{
		IdUsuario:    &models.Ref{Id: idUsuario},
		TipoEvento:   tipoEvento,
		IpAddress:    ip,
		Navegador:    navegador,
		EstadoEvento: estado,
	}, nil)
}

// ------------------------------------------------------------
// Codigos del login y de recuperar contrasena (tabla codigo_verificacion)
// ------------------------------------------------------------

// ultimoCodigo trae el codigo mas reciente (soloActivos ignora los ya usados).
func ultimoCodigo(idUsuario int, proposito string, soloActivos bool) (models.CodigoVerificacion, bool, error) {

	filtro := fmt.Sprintf("id_usuario:%d,proposito:%s", idUsuario, proposito)
	if soloActivos {
		filtro += ",activo:true"
	}

	var codigos []models.CodigoVerificacion

	if err := helpers.ConsultarLista(helpers.UrlCrudAuth+"/codigo_verificacion?query="+filtro+"&sortby=Id&order=desc&limit=1", &codigos); err != nil {
		return models.CodigoVerificacion{}, false, err
	}

	if len(codigos) == 0 {
		return models.CodigoVerificacion{}, false, nil
	}

	return codigos[0], true, nil
}

<<<<<<< HEAD
<<<<<<< HEAD
// crearCodigo genera un codigo de 6 numeros, lo guarda cifrado y lo envia por Gmail.
=======
// crearCodigo genera un codigo de 6 numeros, lo guarda cifrado y lo envia por correo (SMTP de Gmail).
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
// crearCodigo genera un codigo de 6 numeros, lo guarda cifrado y lo envia por correo (SMTP de Gmail).
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
func crearCodigo(usuario models.Usuario, proposito string, minutos int) error {

	ahora := time.Now().UTC()

	// 1. Maximo un codigo por minuto
	if anterior, existe, err := ultimoCodigo(usuario.Id, proposito, false); err != nil {
		return err
	} else if existe && !anterior.FechaCreacion.IsZero() && ahora.Sub(anterior.FechaCreacion) < segundosEntreCodigos*time.Second {
		return helpers.NuevoError(http.StatusTooManyRequests, "Ya te enviamos un codigo hace menos de un minuto. Revisa tu correo o espera un momento.")
	}

	// 2. Crear y guardar cifrado
	codigo := helpers.NumeroAleatorio()

	hash, err := helpers.Cifrar(codigo)
	if err != nil {
		return err
	}

	nuevoCodigo := models.CodigoVerificacion{
		IdUsuario:       &models.Ref{Id: usuario.Id},
		Proposito:       proposito,
		Canal:           "email",
		CodigoHash:      hash,
		FechaExpiracion: ahora.Add(time.Duration(minutos) * time.Minute),
		Activo:          true,
	}

	if err := helpers.Crear(helpers.UrlCrudAuth+"/codigo_verificacion", nuevoCodigo, &nuevoCodigo); err != nil {
		return err
	}

	// 3. Enviarlo; si el correo falla, el codigo se anula
<<<<<<< HEAD
<<<<<<< HEAD
	asunto, motivo := "Tu codigo para iniciar sesion en FinanceUp", "iniciar sesion"
	if proposito == "recuperar_contrasena" {
		asunto, motivo = "Codigo para recuperar tu contrasena de FinanceUp", "cambiar tu contrasena"
	}

	mensaje := fmt.Sprintf("Hola %s,\n\nTu codigo para %s es: %s\n\nVence en %d minutos y solo sirve una vez.\nSi no fuiste tu, ignora este correo y cambia tu contrasena.\n\nFinanceUp",
		usuario.Nombre, motivo, codigo, minutos)
=======
	asunto, motivo := textosDelCodigo[proposito][0], textosDelCodigo[proposito][1]

	mensaje := fmt.Sprintf(`<!doctype html>
<html lang="es">
<head><meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0"><title>FinanceUp</title></head>
<body style="margin:0;padding:0;background-color:#f1f5f4;font-family:Arial,Helvetica,sans-serif;color:#18332f">
  <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" border="0" style="background-color:#f1f5f4;padding:32px 12px">
    <tr><td align="center">
      <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" border="0" style="max-width:560px;background:#ffffff;border-radius:16px;overflow:hidden">
        <tr><td style="background:#145c4b;padding:24px 32px">
          <div style="font-size:23px;font-weight:bold;letter-spacing:-0.5px;color:#ffffff">Finance<span style="color:#8ee0bd">Up</span></div>
          <div style="padding-top:5px;font-size:12px;color:#d5eee5">Tus finanzas, bajo control</div>
        </td></tr>
        <tr><td style="padding:32px">
          <div style="display:inline-block;padding:7px 11px;border-radius:20px;background:#e9f6f0;color:#176b52;font-size:12px;font-weight:bold">VERIFICACIÓN DE SEGURIDAD</div>
          <h1 style="margin:20px 0 12px;font-size:23px;line-height:1.3;color:#18332f">Hola %s</h1>
          <p style="margin:0;font-size:15px;line-height:1.6;color:#52645f">Ingresa este código para %s en tu cuenta de FinanceUp:</p>
          <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" border="0" style="margin:24px 0">
            <tr><td align="center" style="padding:20px 12px;background:#f0f8f4;border:1px solid #d8eee2;border-radius:12px;font-size:32px;font-weight:bold;letter-spacing:9px;color:#145c4b">%s</td></tr>
          </table>
          <p style="margin:0 0 12px;font-size:14px;line-height:1.6;color:#52645f">Este código vence en <strong style="color:#18332f">%d minutos</strong> y solo se puede usar una vez.</p>
          <p style="margin:0;font-size:14px;line-height:1.6;color:#52645f">Si no solicitaste este código, puedes ignorar este mensaje. Por seguridad, nunca compartas tu código.</p>
        </td></tr>
        <tr><td style="padding:18px 32px;background:#f8faf9;border-top:1px solid #edf1ef;font-size:12px;line-height:1.5;color:#778681">Este es un mensaje automático de FinanceUp. Por favor, no respondas a este correo.</td></tr>
      </table>
    </td></tr>
  </table>
</body>
</html>`, html.EscapeString(usuario.Nombre), html.EscapeString(motivo), html.EscapeString(codigo), minutos)
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e

	if err := helpers.EnviarCorreo(usuario.Email, asunto, mensaje); err != nil {
=======
	if err := enviarCodigoPorCorreo(usuario.Email, usuario.Nombre, proposito, codigo, minutos); err != nil {
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
		if nuevoCodigo.Id > 0 {
			nuevoCodigo.Activo = false
			helpers.Actualizar(fmt.Sprintf("%s/codigo_verificacion/%d", helpers.UrlCrudAuth, nuevoCodigo.Id), nuevoCodigo)
		}
		return err
	}

	return nil
}

// enviarCodigoPorCorreo arma el correo verde con el codigo y lo envia.
// Lo usan los codigos de la tabla codigo_verificacion y el registro pendiente.
func enviarCodigoPorCorreo(email string, nombre string, proposito string, codigo string, minutos int) error {

	asunto, motivo := textosDelCodigo[proposito][0], textosDelCodigo[proposito][1]

	mensaje := fmt.Sprintf(`<!doctype html>
<html lang="es">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width,initial-scale=1.0">
  <meta name="color-scheme" content="light">
  <title>Verificación de seguridad · FinanceUp</title>
</head>
<body style="margin:0;padding:0;background:#f5f5f7;color:#1d1d1f;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Arial,sans-serif;-webkit-text-size-adjust:100%%">
  <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" border="0" style="width:100%%;background:#f5f5f7;padding:36px 12px">
    <tr><td align="center">
      <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" border="0" style="width:100%%;max-width:500px;background:#ffffff;border:1px solid #e6e6eb;border-radius:16px;overflow:hidden">
        <tr><td height="5" style="height:5px;background:#1e7a3b;font-size:0;line-height:0">&nbsp;</td></tr>
        <tr><td style="padding:24px 32px 20px;border-bottom:1px solid #e6e6eb">
          <div style="font-size:23px;line-height:1.2;font-weight:750;letter-spacing:-0.6px;color:#1d1d1f">Finance<span style="color:#1e7a3b">Up</span></div>
          <div style="padding-top:5px;font-size:12px;line-height:1.4;color:#6e6e73">Tus finanzas, bajo control</div>
        </td></tr>
        <tr><td style="padding:32px">
          <div style="display:inline-block;padding:6px 10px;border:1px solid #dcf0e1;border-radius:999px;background:#eef8f0;color:#176431;font-size:11px;line-height:1.2;font-weight:700;letter-spacing:0.5px">VERIFICACIÓN DE SEGURIDAD</div>
          <h1 style="margin:20px 0 8px;font-size:24px;line-height:1.3;font-weight:700;letter-spacing:-0.4px;color:#1d1d1f">Hola %s</h1>
          <p style="margin:0;font-size:15px;line-height:1.65;color:#515154">Ingresa este código para %s en tu cuenta de FinanceUp.</p>
          <p style="margin:26px 0 9px;font-size:11px;line-height:1.4;font-weight:700;letter-spacing:0.7px;color:#6e6e73">TU CÓDIGO</p>
          <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" border="0" style="width:100%%">
            <tr><td align="center" style="padding:20px 10px;border:1px solid #dcf0e1;border-radius:12px;background:#eef8f0;color:#176431;font-family:'Courier New',Courier,monospace;font-size:34px;line-height:1.25;font-weight:700;letter-spacing:10px;white-space:nowrap">%s</td></tr>
          </table>
          <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" border="0" style="width:100%%;margin-top:20px">
            <tr><td width="3" style="width:3px;background:#1e7a3b;border-radius:3px;font-size:0;line-height:0">&nbsp;</td><td style="padding:2px 0 2px 12px;font-size:13px;line-height:1.55;color:#515154">Este código vence en <strong style="color:#1d1d1f">%d minutos</strong> y solo se puede usar una vez.</td></tr>
          </table>
          <p style="margin:20px 0 0;font-size:13px;line-height:1.6;color:#6e6e73">Si no solicitaste este código, puedes ignorar este mensaje. Por seguridad, nunca lo compartas.</p>
        </td></tr>
        <tr><td style="padding:17px 32px;background:#fafafc;border-top:1px solid #e6e6eb;font-size:11px;line-height:1.6;color:#6e6e73">Mensaje automático de FinanceUp. Por favor, no respondas a este correo.</td></tr>
      </table>
      <p style="margin:16px 0 0;font-size:11px;line-height:1.5;color:#86868b">© FinanceUp</p>
    </td></tr>
  </table>
</body>
</html>`, html.EscapeString(nombre), html.EscapeString(motivo), html.EscapeString(codigo), minutos)
	return helpers.EnviarCorreo(email, asunto, mensaje)
}

// validarCodigo compara con el ultimo codigo activo: si es correcto lo anula, si no suma un intento.
func validarCodigo(idUsuario int, proposito string, codigoEscrito string) error {

	codigo, err := revisarCodigo(idUsuario, proposito, codigoEscrito)
	if err != nil {
		return err
	}

	anularCodigo(codigo)
	return nil
}

// revisarCodigo dice si el codigo es correcto SIN gastarlo (si esta mal, suma un intento).
// Sirve cuando hay que revisar algo mas antes de gastar el codigo (ver RestablecerContrasena).
func revisarCodigo(idUsuario int, proposito string, codigoEscrito string) (models.CodigoVerificacion, error) {

	codigo, existe, err := ultimoCodigo(idUsuario, proposito, true)
	if err != nil {
		return codigo, err
	}

	if !existe {
		return codigo, helpers.NuevoError(http.StatusUnauthorized, "No hay un codigo pendiente. Pide uno nuevo.")
	}

	if codigo.FechaExpiracion.Before(time.Now().UTC()) || codigo.Intentos >= intentosAntesDeBloquear {
		return codigo, helpers.NuevoError(http.StatusUnauthorized, "El codigo vencio. Pide uno nuevo.")
	}

	if !helpers.CoincideCifrado(codigo.CodigoHash, strings.TrimSpace(codigoEscrito)) {
		codigo.Intentos++
		helpers.Actualizar(fmt.Sprintf("%s/codigo_verificacion/%d", helpers.UrlCrudAuth, codigo.Id), codigo)
		return codigo, helpers.NuevoError(http.StatusUnauthorized, "El codigo no es correcto")
	}

	return codigo, nil
}

// anularCodigo marca el codigo como usado para que no sirva otra vez.
func anularCodigo(codigo models.CodigoVerificacion) {
	codigo.Activo = false
	codigo.FechaUso = time.Now().UTC()
	helpers.Actualizar(fmt.Sprintf("%s/codigo_verificacion/%d", helpers.UrlCrudAuth, codigo.Id), codigo)
}

// ------------------------------------------------------------
// Contrasena y sesion
// ------------------------------------------------------------

// guardarContrasena cifra la clave y la guarda (ver guardarClaveCifrada).
func guardarContrasena(idUsuario int, contrasena string) error {

	hash, err := helpers.Cifrar(contrasena)
	if err != nil {
		return err
	}

	return guardarClaveCifrada(idUsuario, hash)
}

// guardarClaveCifrada guarda una clave que YA viene cifrada (por ejemplo, la del
// registro pendiente) y quita intentos fallidos y bloqueo.
func guardarClaveCifrada(idUsuario int, hash string) error {

	credencial, existe, err := buscarCredencial(idUsuario)
	if err != nil {
		return err
	}

	ahora := time.Now().UTC()

	credencial.ContrasenaHash = hash
	credencial.Salt = hash[7:29] // bcrypt guarda la sal dentro del hash
	credencial.Algoritmo = "bcrypt"
	credencial.Activo = true
	credencial.FechaUltimoCambio = ahora
	credencial.FechaActualizacion = ahora
	credencial.IntentosFallidos = 0
	credencial.BloqueadoHasta = time.Time{}

	if !existe {
		credencial.IdUsuario = &models.Ref{Id: idUsuario}
		return helpers.Crear(helpers.UrlCrudAuth+"/credencial", credencial, nil)
	}

	return helpers.Actualizar(fmt.Sprintf("%s/credencial/%d", helpers.UrlCrudAuth, credencial.Id), credencial)
}

// sumarIntentoFallido cuenta un intento y bloquea 15 minutos al llegar a 5.
func sumarIntentoFallido(credencial *models.Credencial) {

	credencial.IntentosFallidos++

	if credencial.IntentosFallidos >= intentosAntesDeBloquear {
		credencial.IntentosFallidos = 0
		credencial.BloqueadoHasta = time.Now().UTC().Add(minutosDeBloqueo * time.Minute)
	}
}

// borrarUsuario deshace un registro a medias para que el correo quede libre.
func borrarUsuario(idUsuario int) {

	if credencial, existe, err := buscarCredencial(idUsuario); err == nil && existe {
		helpers.Borrar(fmt.Sprintf("%s/credencial/%d", helpers.UrlCrudAuth, credencial.Id))
	}

	var asignaciones []models.UsuarioRol
	helpers.ConsultarLista(fmt.Sprintf("%s/usuario_rol?query=id_usuario:%d", helpers.UrlCrudAuth, idUsuario), &asignaciones)

	for _, asignacion := range asignaciones {
		helpers.Borrar(fmt.Sprintf("%s/usuario_rol/%d", helpers.UrlCrudAuth, asignacion.Id))
	}

<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	// Los codigos que se alcanzaron a crear (por ejemplo, el del registro cuando
	// el correo no sale) tambien se borran: la base no deja borrar un usuario
	// que todavia tiene codigos (ON DELETE RESTRICT) y el correo quedaria ocupado.
	var codigos []models.CodigoVerificacion
	helpers.ConsultarLista(fmt.Sprintf("%s/codigo_verificacion?query=id_usuario:%d&limit=1000", helpers.UrlCrudAuth, idUsuario), &codigos)

	for _, codigo := range codigos {
		helpers.Borrar(fmt.Sprintf("%s/codigo_verificacion/%d", helpers.UrlCrudAuth, codigo.Id))
	}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	helpers.Borrar(fmt.Sprintf("%s/usuario/%d", helpers.UrlCrudAuth, idUsuario))
}

// sesionIniciada arma la respuesta de un login exitoso: token, rol y datos del usuario.
func sesionIniciada(usuario models.Usuario) (map[string]interface{}, error) {

	roles, err := rolesDelUsuario(usuario.Id)
	if err != nil {
		return nil, err
	}

	rol := rolPrincipal(roles)

<<<<<<< HEAD
<<<<<<< HEAD
	token, err := helpers.CrearToken(usuario.Id, rol)
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	permisos, err := permisosDelUsuario(usuario.Id)
	if err != nil {
		return nil, err
	}

	token, err := helpers.CrearToken(usuario.Id, rol, permisos)
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	if err != nil {
		return nil, err
	}

	usuario.FechaUltimaSesion = time.Now().UTC()
	helpers.Actualizar(fmt.Sprintf("%s/usuario/%d", helpers.UrlCrudAuth, usuario.Id), usuario)

	return map[string]interface{}{
		"mensaje":    "Inicio de sesion exitoso",
		"token":      token,
		"expira_en":  int(helpers.DuracionToken.Seconds()),
		"id_usuario": usuario.Id,
		"nombre":     usuario.Nombre,
		"apellido":   usuario.Apellido,
		"email":      usuario.Email,
		"rol":        rol,
<<<<<<< HEAD
<<<<<<< HEAD
		"estado":     usuario.Estado,
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
		"roles":      roles,
		// Permisos del panel; si tiene alguno, la pagina le muestra las secciones que le tocan
		"permisos": permisos,
		"estado":   usuario.Estado,
		// El usuario normal debe aceptar la politica vigente antes de usar la app; el admin no
<<<<<<< HEAD
		"debe_aceptar_politica": rol != "admin" && usuario.VersionPolitica != VersionPoliticaVigente,
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
		"debe_aceptar_politica": rol != "admin" && usuario.VersionPolitica != versionPoliticaVigente(),
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	}, nil
}

// ------------------------------------------------------------
// Funciones que usan los controladores
// ------------------------------------------------------------

// ObtenerPerfil: datos del usuario, tipo de documento y roles.
func ObtenerPerfil(id int) (map[string]interface{}, error) {

	usuario, err := BuscarUsuario(id)
	if err != nil {
		return nil, err
	}

	tipoDocumento := ""
	if usuario.TipoDocumento != nil {
		var tipo models.TipoDocumento
		if helpers.ConsultarUno(fmt.Sprintf("%s/tipo_documento/%d", helpers.UrlCrudAuth, usuario.TipoDocumento.Id), &tipo, "") == nil {
			tipoDocumento = tipo.Codigo
		}
	}

	roles, err := rolesDelUsuario(id)
	if err != nil {
		return nil, err
	}

	cedula := ""
	if usuario.Cedula != nil {
		cedula = *usuario.Cedula
	}

	fechaNacimiento := ""
	if !usuario.FechaNacimiento.IsZero() {
		fechaNacimiento = usuario.FechaNacimiento.Format("2006-01-02")
	}

	return map[string]interface{}{
		"id_usuario":       usuario.Id,
		"nombre":           usuario.Nombre,
		"apellido":         usuario.Apellido,
		"email":            usuario.Email,
		"tipo_documento":   tipoDocumento,
		"cedula":           cedula,
		"telefono":         usuario.Telefono,
		"ciudad":           usuario.Ciudad,
		"direccion":        usuario.Direccion,
		"fecha_nacimiento": fechaNacimiento,
		"estado":           usuario.Estado,
<<<<<<< HEAD
<<<<<<< HEAD
		"rol":              rolPrincipal(roles),
	}, nil
}

=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
		// Prueba de la autorizacion: que version de la politica acepto y cuando
		"version_politica":          usuario.VersionPolitica,
		"fecha_aceptacion_terminos": fechaAceptacion(usuario),
		"rol":                       rolPrincipal(roles),
	}, nil
}

// ActualizarPerfil guarda los datos personales que el usuario edita en "Mi perfil"
// y devuelve el perfil como queda.
func ActualizarPerfil(idUsuario int, datos models.DatosPerfil) (map[string]interface{}, error) {

	// 1. Validar (mismas reglas del registro)
	nombre := strings.TrimSpace(datos.Nombre)
	apellido := strings.TrimSpace(datos.Apellido)
	telefono := strings.TrimSpace(datos.Telefono)

	if utf8.RuneCountInString(nombre) < 3 || utf8.RuneCountInString(apellido) < 3 {
		return nil, helpers.NuevoError(http.StatusBadRequest, "El nombre y el apellido deben tener minimo 3 letras")
	}
	if utf8.RuneCountInString(telefono) > 20 {
		return nil, helpers.NuevoError(http.StatusBadRequest, "El telefono puede tener maximo 20 caracteres")
	}

	// 2. Traer el usuario y cambiar solo los datos personales
	usuario, err := BuscarUsuario(idUsuario)
	if err != nil {
		return nil, err
	}

	usuario.Nombre = nombre
	usuario.Apellido = apellido
	usuario.Telefono = telefono
	usuario.Ciudad = strings.TrimSpace(datos.Ciudad)
	usuario.Direccion = strings.TrimSpace(datos.Direccion)
	usuario.FechaModificacion = time.Now().UTC()

	usuario.FechaNacimiento = time.Time{}
	if datos.FechaNacimiento != "" {
		fecha, err := validarFechaNacimiento(datos.FechaNacimiento)
		if err != nil {
			return nil, err
		}
		usuario.FechaNacimiento = fecha
	}

	// 3. El CRUD reemplaza el registro: se manda el usuario completo
	if err := helpers.Actualizar(fmt.Sprintf("%s/usuario/%d", helpers.UrlCrudAuth, idUsuario), usuario); err != nil {
		return nil, err
	}

	return ObtenerPerfil(idUsuario)
}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
// Registrar crea la cuenta (usuario + clave + rol) y deja la sesion iniciada.
// Si algo falla a la mitad, borra lo creado.
func Registrar(datos models.DatosRegistro) (map[string]interface{}, error) {

<<<<<<< HEAD
=======
=======
// Registrar: POST /v1/registro.
//   - Con CODIGOS_POR_CORREO prendido NO crea la cuenta: guarda un registro
//     pendiente y envia el codigo (ver registro.go). La cuenta se crea cuando
//     la persona confirma su correo.
//   - Con los codigos apagados (PC sin Gmail) no hay como confirmar el correo:
//     crea la cuenta de una vez y deja la sesion iniciada.
func Registrar(datos models.DatosRegistro) (map[string]interface{}, error) {

>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	if !datos.AceptaTerminos {
		return nil, helpers.NuevoError(http.StatusBadRequest, "Debes aceptar los terminos y condiciones")
	}
	if strings.TrimSpace(datos.VersionPolitica) != versionPoliticaVigente() {
		return nil, helpers.NuevoError(http.StatusBadRequest, "La politica de datos cambio: recarga la pagina y vuelve a aceptarla")
	}
	if datos.FechaNacimiento == "" {
		return nil, helpers.NuevoError(http.StatusBadRequest, "La fecha de nacimiento es obligatoria")
	}

	// Con los codigos prendidos: primero se confirma el correo, despues se crea la cuenta
	if codigosPorCorreo() {
		return guardarRegistroPendiente(datos)
	}

	nuevoUsuario, err := crearCuenta(datos)
	if err != nil {
		return nil, err
	}

	// Sin codigos la cuenta queda lista ya: la bienvenida sale de una vez
	// (en segundo plano: el registro no espera a que salga el correo)
	go EnviarBienvenida(nuevoUsuario)

	// Dejar la sesion iniciada (la pagina entra directo despues del registro)
	sesion, err := sesionIniciada(nuevoUsuario)
	if err != nil {
		return nil, err
	}
	sesion["mensaje"] = "Usuario registrado"
	return sesion, nil
}

// errCorreoRegistrado: el correo ya es de una cuenta.
var errCorreoRegistrado = helpers.NuevoError(http.StatusConflict, "Ya existe un usuario con ese correo")
<<<<<<< HEAD

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
	// 1. Validar
=======
// validarDatosRegistro revisa y limpia los datos del formulario.
// La usan el registro (cuenta directa o pendiente) y el admin cuando crea una cuenta.
// Devuelve el correo en minuscula y la fecha de nacimiento ya convertida.
func validarDatosRegistro(datos *models.DatosRegistro) (string, time.Time, error) {

=======

// validarDatosRegistro revisa y limpia los datos del formulario.
// La usan el registro (cuenta directa o pendiente) y el admin cuando crea una cuenta.
// Devuelve el correo en minuscula y la fecha de nacimiento ya convertida.
func validarDatosRegistro(datos *models.DatosRegistro) (string, time.Time, error) {

	// 1. Nombre y apellido
>>>>>>> f9ac36d0e99fa81e060ccdf1bef5c72dd704ce02
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	datos.Nombre = strings.TrimSpace(datos.Nombre)
	datos.Apellido = strings.TrimSpace(datos.Apellido)

	if utf8.RuneCountInString(datos.Nombre) < 3 || utf8.RuneCountInString(datos.Apellido) < 3 {
<<<<<<< HEAD
<<<<<<< HEAD
		return nil, helpers.NuevoError(http.StatusBadRequest, "El nombre y el apellido deben tener minimo 3 letras")
=======
		return models.Usuario{}, helpers.NuevoError(http.StatusBadRequest, "El nombre y el apellido deben tener minimo 3 letras")
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
		return "", time.Time{}, helpers.NuevoError(http.StatusBadRequest, "El nombre y el apellido deben tener minimo 3 letras")
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	}

	// 2. Correo
	email, err := normalizarEmail(datos.Email)
	if err != nil {
<<<<<<< HEAD
<<<<<<< HEAD
		return nil, err
	}

	if err := validarContrasena(datos.Contrasena); err != nil {
		return nil, err
	}

	if !datos.AceptaTerminos {
		return nil, helpers.NuevoError(http.StatusBadRequest, "Debes aceptar los terminos y condiciones")
=======
		return models.Usuario{}, err
	}

	if err := validarContrasena(datos.Contrasena); err != nil {
		return models.Usuario{}, err
=======
		return "", time.Time{}, err
<<<<<<< HEAD
	}

	if err := validarContrasena(datos.Contrasena); err != nil {
		return "", time.Time{}, err
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	}

	// La fecha de nacimiento es opcional cuando el admin crea la cuenta
	var fechaNacimiento time.Time
	if datos.FechaNacimiento != "" {
		if fechaNacimiento, err = validarFechaNacimiento(datos.FechaNacimiento); err != nil {
			return "", time.Time{}, err
		}
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
	}

	// 2. El correo no debe estar registrado
	if _, existe, err := buscarUsuarioPorEmail(email); err != nil {
<<<<<<< HEAD
		return nil, err
	} else if existe {
		return nil, helpers.NuevoError(http.StatusConflict, "Ya existe un usuario con ese correo")
=======
		return models.Usuario{}, err
	} else if existe {
		return models.Usuario{}, helpers.NuevoError(http.StatusConflict, "Ya existe un usuario con ese correo")
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
	}

	return email, fechaNacimiento, nil
}

// correoLibre devuelve error 409 si el correo ya es de una cuenta.
func correoLibre(email string) error {

	_, existe, err := buscarUsuarioPorEmail(email)
	if err != nil {
		return err
	}
	if existe {
		return errCorreoRegistrado
	}

	return nil
}

// crearCuenta valida los datos, crea el usuario, guarda su clave y le da el rol Usuario.
// La usan el registro sin codigos por correo y el admin cuando crea una cuenta.
// La cuenta queda con el correo confirmado.
func crearCuenta(datos models.DatosRegistro) (models.Usuario, error) {

	// 1. Validar
	email, fechaNacimiento, err := validarDatosRegistro(&datos)
	if err != nil {
		return models.Usuario{}, err
	}

	// 2. El correo no debe estar registrado
	if err := correoLibre(email); err != nil {
		return models.Usuario{}, err
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	}

=======
	}

	// 3. Contrasena
	if err := validarContrasena(datos.Contrasena); err != nil {
		return "", time.Time{}, err
	}

	// 4. Datos de contacto (opcionales): sin espacios de mas y con el largo de la base
	datos.Telefono = strings.TrimSpace(datos.Telefono)
	datos.Ciudad = strings.TrimSpace(datos.Ciudad)
	datos.Direccion = strings.TrimSpace(datos.Direccion)

	if utf8.RuneCountInString(datos.Telefono) > 20 {
		return "", time.Time{}, helpers.NuevoError(http.StatusBadRequest, "El telefono puede tener maximo 20 caracteres")
	}
	if utf8.RuneCountInString(datos.Ciudad) > 100 || utf8.RuneCountInString(datos.Direccion) > 200 {
		return "", time.Time{}, helpers.NuevoError(http.StatusBadRequest, "La ciudad o la direccion son demasiado largas")
	}

	// 5. La fecha de nacimiento es opcional cuando el admin crea la cuenta
	var fechaNacimiento time.Time
	if datos.FechaNacimiento != "" {
		if fechaNacimiento, err = validarFechaNacimiento(datos.FechaNacimiento); err != nil {
			return "", time.Time{}, err
		}
	}

	return email, fechaNacimiento, nil
}

// correoLibre devuelve error 409 si el correo ya es de una cuenta.
func correoLibre(email string) error {
	_, existe, err := buscarUsuarioPorEmail(email)
	if err != nil {
		return err
	}
	if existe {
		return errCorreoRegistrado
	}

	return nil
}

// crearCuenta valida los datos, crea el usuario, guarda su clave y le da el rol Usuario.
// La usan el registro sin codigos por correo y el admin cuando crea una cuenta.
// La cuenta queda con el correo confirmado.
func crearCuenta(datos models.DatosRegistro) (models.Usuario, error) {

	// 1. Validar
	email, fechaNacimiento, err := validarDatosRegistro(&datos)
	if err != nil {
		return models.Usuario{}, err
	}

	// 2. El correo no debe estar registrado
	if err := correoLibre(email); err != nil {
		return models.Usuario{}, err
	}

>>>>>>> f9ac36d0e99fa81e060ccdf1bef5c72dd704ce02
	// 3. Armar el usuario (la cedula es opcional: vacia se guarda NULL)
	nuevoUsuario := models.Usuario{
<<<<<<< HEAD
<<<<<<< HEAD
		Nombre:                  datos.Nombre,
		Apellido:                datos.Apellido,
		Email:                   email,
		Telefono:                strings.TrimSpace(datos.Telefono),
		Ciudad:                  strings.TrimSpace(datos.Ciudad),
		Direccion:               strings.TrimSpace(datos.Direccion),
		AceptaTerminos:          true,
		FechaAceptacionTerminos: time.Now().UTC(),
		Estado:                  "activo",
		Activo:                  true,
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
		Nombre:          datos.Nombre,
		Apellido:        datos.Apellido,
		Email:           email,
		Telefono:        strings.TrimSpace(datos.Telefono),
		Ciudad:          strings.TrimSpace(datos.Ciudad),
		Direccion:       strings.TrimSpace(datos.Direccion),
		FechaNacimiento: fechaNacimiento,
		AceptaTerminos:  datos.AceptaTerminos,
		EmailVerificado: true,
		Estado:          "activo",
		Activo:          true,
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	}

	if cedula := strings.TrimSpace(datos.Cedula); cedula != "" {
		nuevoUsuario.Cedula = &cedula
	}

	if datos.IdTipoDocumento > 0 {
		nuevoUsuario.TipoDocumento = &models.Ref{Id: datos.IdTipoDocumento}
	}

<<<<<<< HEAD
<<<<<<< HEAD
	if err := helpers.Crear(helpers.UrlCrudAuth+"/usuario", nuevoUsuario, &nuevoUsuario); err != nil {
		return nil, err
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	// Prueba de la autorizacion. Si la cuenta la crea el admin, la persona acepta en su primer ingreso
	if datos.AceptaTerminos {
		nuevoUsuario.FechaAceptacionTerminos = time.Now().UTC()
		nuevoUsuario.VersionPolitica = strings.TrimSpace(datos.VersionPolitica)
	}

<<<<<<< HEAD
	if err := helpers.Crear(helpers.UrlCrudAuth+"/usuario", nuevoUsuario, &nuevoUsuario); err != nil {
		return models.Usuario{}, err
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
	}

	// 4. Clave y rol (si falla, se deshace todo)
	if guardarContrasena(nuevoUsuario.Id, datos.Contrasena) != nil || asignarRolUsuario(nuevoUsuario.Id) != nil {
		borrarUsuario(nuevoUsuario.Id)
<<<<<<< HEAD
		return nil, helpers.NuevoError(http.StatusBadGateway, "No se pudo completar el registro, intenta de nuevo")
	}

	// 5. Dejar la sesion iniciada (la pagina entra directo despues del registro)
	sesion, err := sesionIniciada(nuevoUsuario)
=======
	// 4. Cifrar la clave y guardar todo
	hash, err := helpers.Cifrar(datos.Contrasena)
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	if err != nil {
		return models.Usuario{}, err
	}

	return crearUsuarioConClave(nuevoUsuario, hash)
}

<<<<<<< HEAD
// IniciarSesion (paso 1): valida correo y clave y envia el codigo al correo.
// Bloquea 15 minutos tras 5 intentos fallidos.
=======
=======
// crearUsuarioConClave guarda el usuario, su clave (YA cifrada) y el rol Usuario.
// La usan crearCuenta y VerificarRegistro. Si algo falla a la mitad, borra lo creado.
func crearUsuarioConClave(nuevoUsuario models.Usuario, hash string) (models.Usuario, error) {

	// 1. El usuario
	if err := helpers.Crear(helpers.UrlCrudAuth+"/usuario", nuevoUsuario, &nuevoUsuario); err != nil {
		// Dos registros con el mismo correo al mismo tiempo: la base (email UNIQUE)
		// deja pasar solo uno; al otro se le dice el motivo real
		if correoLibre(nuevoUsuario.Email) == errCorreoRegistrado {
			return models.Usuario{}, errCorreoRegistrado
		}
		return models.Usuario{}, err
	}

	// 2. Clave y rol (si falla, se deshace todo)
	if guardarClaveCifrada(nuevoUsuario.Id, hash) != nil || asignarRolUsuario(nuevoUsuario.Id) != nil {
		borrarUsuario(nuevoUsuario.Id)
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
		return models.Usuario{}, helpers.NuevoError(http.StatusBadGateway, "No se pudo completar el registro, intenta de nuevo")
	}

	return nuevoUsuario, nil
}

// IniciarSesion (paso 1): valida correo y clave y envia el codigo al correo.
// Todos los roles, incluido el administrador, reciben el codigo.
// Con CODIGOS_POR_CORREO apagado, nadie lo necesita.
// Si la cuenta no ha confirmado el correo, el codigo sirve para confirmarlo.
// Bloquea 15 minutos tras 5 intentos fallidos (tambien al admin).
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
func IniciarSesion(datos models.DatosLogin) (map[string]interface{}, error) {

	// Mismo mensaje si el correo no existe o la clave esta mal
	errorLogin := helpers.NuevoError(http.StatusUnauthorized, "Correo o contrasena incorrectos")

	email, err := normalizarEmail(datos.Email)
	if err != nil {
		return nil, errorLogin
	}

	usuario, existe, err := buscarUsuarioPorEmail(email)
	if err != nil {
		return nil, err
	}
	if !existe {
		return nil, errorLogin
	}

	credencial, tiene, err := buscarCredencial(usuario.Id)
	if err != nil {
		return nil, err
	}
	if !tiene {
		return nil, errorLogin // por ejemplo, una cuenta creada con Google
	}

	// Bloqueada: no se revisa la clave
	if credencial.BloqueadoHasta.After(time.Now().UTC()) {
		auditar(usuario.Id, "acceso_denegado", false, datos.Ip, datos.Navegador)
		return nil, helpers.NuevoError(http.StatusLocked, "Cuenta bloqueada por intentos fallidos. Intenta de nuevo en 15 minutos.")
	}

	claveCorrecta := helpers.CoincideCifrado(credencial.ContrasenaHash, datos.Contrasena)

	if claveCorrecta {
		credencial.IntentosFallidos = 0
	} else {
		sumarIntentoFallido(&credencial)
	}

	helpers.Actualizar(fmt.Sprintf("%s/credencial/%d", helpers.UrlCrudAuth, credencial.Id), credencial)
	auditar(usuario.Id, "login", claveCorrecta, datos.Ip, datos.Navegador)

	if !claveCorrecta {
		return nil, errorLogin
	}

	// Solo con la clave correcta se dice si la cuenta tiene problemas
	if err := revisarEstado(usuario); err != nil {
		return nil, err
	}

<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	// Todos los roles (usuario y admin) entran con codigo: el admin es la cuenta
	// con mas poder, por eso tambien necesita el segundo paso de seguridad.
	// Solo si los codigos estan apagados (CODIGOS_POR_CORREO) se entra directo.
	if !codigosPorCorreo() {
		sesion, err := sesionIniciada(usuario)
		if err != nil {
			return nil, err
		}
		sesion["requiere_codigo"] = false
		return sesion, nil
	}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	respuesta := map[string]interface{}{
		"mensaje":         "Te enviamos un codigo de verificacion a tu correo",
		"requiere_codigo": true,
		"id_usuario":      usuario.Id,
	}

<<<<<<< HEAD
<<<<<<< HEAD
	if err := crearCodigo(usuario, "login_2fa", minutosCodigoLogin); err != nil {
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	if !usuario.EmailVerificado {
		respuesta["mensaje"] = "Confirma tu correo: te enviamos un codigo de verificacion"
	}

	if err := crearCodigo(usuario, propositoDelLogin(usuario), minutosCodigoLogin); err != nil {
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
		// Si se envio uno hace menos de un minuto, ese sigue sirviendo
		if errorApi, ok := err.(*helpers.ErrorApi); ok && errorApi.Codigo == http.StatusTooManyRequests {
			respuesta["mensaje"] = "Ya te enviamos un codigo hace un momento, revisa tu correo"
			return respuesta, nil
		}
		return nil, err
	}

	return respuesta, nil
}

// VerificarCodigo (paso 2): valida el codigo y entrega el token.
func VerificarCodigo(datos models.DatosCodigo) (map[string]interface{}, error) {

	if datos.IdUsuario <= 0 {
		return nil, helpers.NuevoError(http.StatusBadRequest, "El id del usuario es obligatorio")
	}

<<<<<<< HEAD
<<<<<<< HEAD
	if err := validarCodigo(datos.IdUsuario, "login_2fa", datos.Codigo); err != nil {
		return nil, err
	}

=======
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	usuario, err := BuscarUsuario(datos.IdUsuario)
	if err != nil {
		return nil, err
	}

<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	if err := validarCodigo(datos.IdUsuario, propositoDelLogin(usuario), datos.Codigo); err != nil {
		return nil, err
	}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	if err := revisarEstado(usuario); err != nil {
		return nil, err
	}

<<<<<<< HEAD
<<<<<<< HEAD
=======
	// Primer codigo de una cuenta nueva: el correo queda confirmado
=======
	// Cuenta antigua sin confirmar: con este codigo el correo queda confirmado
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	if !usuario.EmailVerificado {
		usuario.EmailVerificado = true
		if err := helpers.Actualizar(fmt.Sprintf("%s/usuario/%d", helpers.UrlCrudAuth, usuario.Id), usuario); err != nil {
			return nil, err
		}

		// Ya confirmo su correo: ahora si le llega la bienvenida (en segundo plano)
		go EnviarBienvenida(usuario)
	}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	return sesionIniciada(usuario)
}

// ReenviarCodigo: boton "Reenviar codigo". Solo si ya paso el paso 1 hace poco.
func ReenviarCodigo(datos models.DatosReenviar) (map[string]interface{}, error) {

	if datos.IdUsuario <= 0 {
		return nil, helpers.NuevoError(http.StatusBadRequest, "El id del usuario es obligatorio")
	}

	iniciaSesion := helpers.NuevoError(http.StatusUnauthorized, "Inicia sesion de nuevo para recibir un codigo")

<<<<<<< HEAD
<<<<<<< HEAD
	pendiente, existe, err := ultimoCodigo(datos.IdUsuario, "login_2fa", true)
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	usuario, err := BuscarUsuario(datos.IdUsuario)
	if err != nil {
		return nil, iniciaSesion
	}

	proposito := propositoDelLogin(usuario)

	pendiente, existe, err := ultimoCodigo(datos.IdUsuario, proposito, true)
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	if err != nil {
		return nil, err
	}
	if !existe || pendiente.FechaExpiracion.Before(time.Now().UTC()) {
		return nil, iniciaSesion
	}

<<<<<<< HEAD
<<<<<<< HEAD
	usuario, err := BuscarUsuario(datos.IdUsuario)
	if err != nil {
		return nil, iniciaSesion
	}

=======
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	if err := revisarEstado(usuario); err != nil {
		return nil, err
	}

	// El codigo anterior deja de servir: siempre se valida el mas nuevo
<<<<<<< HEAD
<<<<<<< HEAD
	if err := crearCodigo(usuario, "login_2fa", minutosCodigoLogin); err != nil {
=======
	if err := crearCodigo(usuario, proposito, minutosCodigoLogin); err != nil {
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
	if err := crearCodigo(usuario, proposito, minutosCodigoLogin); err != nil {
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
		return nil, err
	}

	return map[string]interface{}{"mensaje": "Te enviamos un codigo nuevo a tu correo", "id_usuario": usuario.Id}, nil
}

// IniciarSesionSocial: entrar con Google (verificando el token con Google).
func IniciarSesionSocial(datos models.DatosLoginSocial) (map[string]interface{}, error) {

	proveedor := strings.ToLower(strings.TrimSpace(datos.Proveedor))

	if proveedor == "apple" || proveedor == "facebook" {
		return nil, helpers.NuevoError(http.StatusNotImplemented, "El inicio de sesion con "+proveedor+" todavia no esta disponible")
	}
	if proveedor != "google" {
		return nil, helpers.NuevoError(http.StatusBadRequest, "El proveedor debe ser google")
	}

	google, err := helpers.VerificarTokenGoogle(datos.IdToken)
	if err != nil {
		return nil, err
	}

	email := strings.ToLower(strings.TrimSpace(google.Email))

	// 1. Cuenta de Google ya vinculada
	var cuentas []models.CuentaSocial
	if err := helpers.ConsultarLista(helpers.UrlCrudAuth+"/cuenta_social?query=proveedor:google,id_externo:"+url.QueryEscape(google.IdExterno)+",activo:true", &cuentas); err != nil {
		return nil, err
	}

	var usuario models.Usuario

	if len(cuentas) > 0 && cuentas[0].IdUsuario != nil {

		if usuario, err = BuscarUsuario(cuentas[0].IdUsuario.Id); err != nil {
			return nil, err
		}

	} else {

		// 2. Si no, buscar por el correo que confirmo Google; si no existe, crearlo
		existente, existe, err := buscarUsuarioPorEmail(email)
		if err != nil {
			return nil, err
		}

		creado := false

		if existe {
			usuario = existente

			var vinculadas []models.CuentaSocial
			helpers.ConsultarLista(fmt.Sprintf("%s/cuenta_social?query=id_usuario:%d,proveedor:google", helpers.UrlCrudAuth, usuario.Id), &vinculadas)

			if len(vinculadas) > 0 {
				return nil, helpers.NuevoError(http.StatusConflict, "Esta cuenta ya esta vinculada a otra cuenta de Google")
			}
		} else {
<<<<<<< HEAD
<<<<<<< HEAD
			usuario = models.Usuario{Nombre: google.Nombre, Apellido: google.Apellido, Email: email, Estado: "activo", Activo: true}
=======
			usuario = models.Usuario{Nombre: google.Nombre, Apellido: google.Apellido, Email: email, EmailVerificado: true, Estado: "activo", Activo: true}
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
			usuario = models.Usuario{Nombre: google.Nombre, Apellido: google.Apellido, Email: email, EmailVerificado: true, Estado: "activo", Activo: true}
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

			if err := helpers.Crear(helpers.UrlCrudAuth+"/usuario", usuario, &usuario); err != nil {
				return nil, err
			}
			creado = true

			if err := asignarRolUsuario(usuario.Id); err != nil {
				borrarUsuario(usuario.Id)
				return nil, helpers.NuevoError(http.StatusBadGateway, "No se pudo completar el registro con Google, intenta de nuevo")
			}
		}

		// 3. Vincular la cuenta de Google
		cuenta := models.CuentaSocial{IdUsuario: &models.Ref{Id: usuario.Id}, Proveedor: "google", IdExterno: google.IdExterno, EmailProveedor: email, Activo: true}

		if err := helpers.Crear(helpers.UrlCrudAuth+"/cuenta_social", cuenta, nil); err != nil {
			if creado {
				borrarUsuario(usuario.Id)
			}
			return nil, err
		}
	}

	if err := revisarEstado(usuario); err != nil {
		auditar(usuario.Id, "acceso_denegado", false, datos.Ip, datos.Navegador)
		return nil, err
	}

	auditar(usuario.Id, "login", true, datos.Ip, datos.Navegador)

	sesion, err := sesionIniciada(usuario)
	if err != nil {
		return nil, err
	}

	sesion["proveedor"] = "google"

	return sesion, nil
}

// PedirCodigoRecuperacion envia un codigo para cambiar la clave olvidada.
// Siempre responde lo mismo, para no revelar que correos existen.
func PedirCodigoRecuperacion(email string) (map[string]interface{}, error) {

	respuesta := map[string]interface{}{"mensaje": "Si el correo esta registrado, te enviamos un codigo"}

	email, err := normalizarEmail(email)
	if err != nil {
		return nil, err
	}

	usuario, existe, err := buscarUsuarioPorEmail(email)
	if err != nil {
		return nil, err
	}

	if existe && revisarEstado(usuario) == nil {
		if err := crearCodigo(usuario, "recuperar_contrasena", minutosCodigoRecuperar); err != nil {
			fmt.Println("[RECUPERAR CONTRASENA] No se envio el codigo:", err.Error())
		}
	}

	return respuesta, nil
}

// RestablecerContrasena valida el codigo y guarda la clave nueva (quita el bloqueo).
func RestablecerContrasena(datos models.DatosContrasena) (map[string]interface{}, error) {

	if err := validarContrasena(datos.ContrasenaNueva); err != nil {
		return nil, err
	}

	codigoIncorrecto := helpers.NuevoError(http.StatusUnauthorized, "El codigo no es correcto")

	email, err := normalizarEmail(datos.Email)
	if err != nil {
		return nil, codigoIncorrecto
	}

	usuario, existe, err := buscarUsuarioPorEmail(email)
	if err != nil {
		return nil, err
	}
	if !existe {
		return nil, codigoIncorrecto
	}

	// 1. El codigo debe ser correcto (todavia no se gasta)
	codigo, err := revisarCodigo(usuario.Id, "recuperar_contrasena", datos.Codigo)
	if err != nil {
		return nil, err
	}

	// 2. La clave nueva no puede ser la misma de antes. Se revisa DESPUES del
	//    codigo para que nadie sin el codigo pueda adivinar la clave actual.
	//    Si es igual, el codigo sigue sirviendo y el usuario solo cambia la clave.
	if err := noEsLaMismaContrasena(usuario.Id, datos.ContrasenaNueva); err != nil {
		return nil, err
	}

	// 3. Ahora si se gasta el codigo y se guarda la clave
	anularCodigo(codigo)

	if err := guardarContrasena(usuario.Id, datos.ContrasenaNueva); err != nil {
		return nil, err
	}

	auditar(usuario.Id, "cambio_contrasena", true, datos.Ip, datos.Navegador)

	return map[string]interface{}{"mensaje": "Contrasena actualizada"}, nil
}

// errMismaContrasena: la clave nueva es igual a la que ya tiene.
var errMismaContrasena = helpers.NuevoError(http.StatusBadRequest, "La nueva contrasena no puede ser igual a la anterior")

// noEsLaMismaContrasena compara la clave nueva con la guardada (cifrada).
// Si el usuario no tiene clave (entro con Google), no hay con que comparar.
func noEsLaMismaContrasena(idUsuario int, nueva string) error {

	credencial, tiene, err := buscarCredencial(idUsuario)
	if err != nil {
		return err
	}

	if tiene && helpers.CoincideCifrado(credencial.ContrasenaHash, nueva) {
		return errMismaContrasena
	}

	return nil
}

// CambiarContrasena desde el perfil (pide la clave actual; bloquea tras 5 intentos).
<<<<<<< HEAD
<<<<<<< HEAD
=======
// Con CODIGOS_POR_CORREO prendido va en 2 pasos: sin "codigo" revisa la clave
// actual y envia el codigo al correo; con "codigo" guarda la clave nueva.
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
// Con CODIGOS_POR_CORREO prendido va en 2 pasos: sin "codigo" revisa la clave
// actual y envia el codigo al correo; con "codigo" guarda la clave nueva.
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
func CambiarContrasena(idUsuario int, datos models.DatosContrasena) (map[string]interface{}, error) {

	if err := validarContrasena(datos.ContrasenaNueva); err != nil {
		return nil, err
	}

	credencial, tiene, err := buscarCredencial(idUsuario)
	if err != nil {
		return nil, err
	}
	if !tiene {
		return nil, helpers.NuevoError(http.StatusNotFound, "Tu cuenta no tiene contrasena (entraste con Google). Usa \"Olvide mi contrasena\" para crear una.")
	}

	if credencial.BloqueadoHasta.After(time.Now().UTC()) {
		return nil, helpers.NuevoError(http.StatusLocked, "Demasiados intentos. Intenta de nuevo en 15 minutos.")
	}

	if !helpers.CoincideCifrado(credencial.ContrasenaHash, datos.ContrasenaActual) {
		sumarIntentoFallido(&credencial)
		helpers.Actualizar(fmt.Sprintf("%s/credencial/%d", helpers.UrlCrudAuth, credencial.Id), credencial)
		auditar(idUsuario, "cambio_contrasena", false, datos.Ip, datos.Navegador)
<<<<<<< HEAD
<<<<<<< HEAD
		return nil, helpers.NuevoError(http.StatusUnauthorized, "La contrasena actual no es correcta")
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
		return nil, helpers.NuevoError(http.StatusBadRequest, "La contrasena actual no es correcta")
	}

	// La clave nueva no puede ser la misma de antes (se revisa antes de mandar el codigo)
	if helpers.CoincideCifrado(credencial.ContrasenaHash, datos.ContrasenaNueva) {
		return nil, errMismaContrasena
	}

	if codigosPorCorreo() {
		if strings.TrimSpace(datos.Codigo) == "" {
			return enviarCodigoCambioContrasena(idUsuario)
		}
		if err := validarCodigo(idUsuario, "cambiar_contrasena", datos.Codigo); err != nil {
			return nil, err
		}
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	}

	if err := guardarContrasena(idUsuario, datos.ContrasenaNueva); err != nil {
		return nil, err
	}

	auditar(idUsuario, "cambio_contrasena", true, datos.Ip, datos.Navegador)

	return map[string]interface{}{"mensaje": "Contrasena actualizada"}, nil
}

<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// enviarCodigoCambioContrasena: paso 1 del cambio de clave con codigo.
func enviarCodigoCambioContrasena(idUsuario int) (map[string]interface{}, error) {

	usuario, err := BuscarUsuario(idUsuario)
	if err != nil {
		return nil, err
	}

	respuesta := map[string]interface{}{
		"mensaje":         "Te enviamos un codigo a tu correo para confirmar el cambio",
		"requiere_codigo": true,
	}

	if err := crearCodigo(usuario, "cambiar_contrasena", minutosCodigoLogin); err != nil {
		// Si se envio uno hace menos de un minuto, ese sigue sirviendo
		if errorApi, ok := err.(*helpers.ErrorApi); ok && errorApi.Codigo == http.StatusTooManyRequests {
			respuesta["mensaje"] = "Ya te enviamos un codigo hace un momento, revisa tu correo"
			return respuesta, nil
		}
		return nil, err
	}

	return respuesta, nil
}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// CerrarSesion anula el token y lo anota en la auditoria.
func CerrarSesion(token helpers.DatosToken, ip string, navegador string) map[string]interface{} {

	helpers.RevocarToken(token)
	auditar(token.IdUsuario, "logout", true, ip, navegador)

	return map[string]interface{}{"mensaje": "Sesion cerrada"}
}
<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

// CerrarTodasLasSesiones anula todos los tokens del usuario, tambien el de esta pagina.
func CerrarTodasLasSesiones(token helpers.DatosToken, ip string, navegador string) map[string]interface{} {

	helpers.CerrarSesionesDeUsuario(token.IdUsuario)
	auditar(token.IdUsuario, "logout", true, ip, navegador)

	return map[string]interface{}{"mensaje": "Se cerraron todas las sesiones"}
}

// La version vigente de la politica ya no es una constante: se lee de la tabla
// auth.version_politica con versionPoliticaVigente() (ver services/politica.go).
// Si cambia, cada usuario normal la vuelve a aceptar en su siguiente ingreso.

// EdadMinima es la edad para tener cuenta en FinanceUp.
const EdadMinima = 18

// validarFechaNacimiento revisa el formato "2006-01-02" y que la persona sea mayor de edad.
func validarFechaNacimiento(texto string) (time.Time, error) {
	fecha, err := time.Parse("2006-01-02", texto)
	if err != nil || fecha.After(time.Now()) {
		return time.Time{}, helpers.NuevoError(http.StatusBadRequest, "La fecha de nacimiento no es valida")
	}
	if fecha.AddDate(EdadMinima, 0, 0).After(time.Now()) {
		return time.Time{}, helpers.NuevoError(http.StatusBadRequest, "Debes ser mayor de 18 anos para tener una cuenta")
	}
	return fecha, nil
}

// fechaAceptacion devuelve cuando acepto la politica, o vacio si no hay registro.
func fechaAceptacion(usuario models.Usuario) string {
	if !usuario.AceptaTerminos || usuario.FechaAceptacionTerminos.IsZero() {
		return ""
	}
	return usuario.FechaAceptacionTerminos.Format(time.RFC3339)
}

// AceptarPolitica guarda que el usuario acepto la version vigente de la politica de datos
// (cuentas creadas por el admin o cuando la politica cambia). Devuelve el perfil.
func AceptarPolitica(idUsuario int, datos models.DatosPolitica) (map[string]interface{}, error) {

	if !datos.AceptaTerminos {
		return nil, helpers.NuevoError(http.StatusBadRequest, "Debes aceptar la politica de datos para usar FinanceUp")
	}
	// La version que acepto en pantalla debe ser la que rige hoy en la tabla
	vigente := versionPoliticaVigente()
	if strings.TrimSpace(datos.VersionPolitica) != vigente {
		return nil, helpers.NuevoError(http.StatusBadRequest, "La politica de datos cambio: recarga la pagina y vuelve a aceptarla")
	}

	usuario, err := BuscarUsuario(idUsuario)
	if err != nil {
		return nil, err
	}

	usuario.AceptaTerminos = true
	usuario.FechaAceptacionTerminos = time.Now().UTC()
	usuario.VersionPolitica = vigente

	if err := helpers.Actualizar(fmt.Sprintf("%s/usuario/%d", helpers.UrlCrudAuth, idUsuario), usuario); err != nil {
		return nil, err
	}

	RegistrarActividad(idUsuario, "ACEPTA_POLITICA", "Acepto la politica de datos version "+vigente, "auth.usuario")

	return ObtenerPerfil(idUsuario)
}
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
