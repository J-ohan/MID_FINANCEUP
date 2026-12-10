// GUÍA: SERVICE del registro con confirmacion de correo (tabla registro_pendiente).

package services

// ============================================================
// REGISTRO CON CONFIRMACION DE CORREO
// La cuenta NO se crea al llenar el formulario. Los datos esperan en
// la tabla registro_pendiente (crud_auth) hasta que la persona escriba
// el codigo que le llego al correo. Recien ahi se crea el usuario.
// Asi en la tabla usuario solo hay cuentas que confirmaron su correo:
// no quedan cuentas basura ni correos "ocupados" por quien no es el dueno.
//
//   1. guardarRegistroPendiente  POST /v1/registro            guarda los datos y envia el codigo
//   2. VerificarRegistro         POST /v1/registro/verificar  codigo correcto -> crea la cuenta
//   3. ReenviarCodigoRegistro    POST /v1/registro/reenviar   envia un codigo nuevo
//
// Reglas (las mismas de los demas codigos): vence en 10 minutos,
// maximo 5 intentos y maximo un codigo por minuto.
// ============================================================

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

// errRegistroVencido: el registro pendiente ya no existe (se confirmo, se reemplazo o se borro).
var errRegistroVencido = helpers.NuevoError(http.StatusUnauthorized, "El registro vencio. Registrate de nuevo.")

// errCodigoMuyPronto: se pidio otro codigo antes de un minuto.
var errCodigoMuyPronto = helpers.NuevoError(http.StatusTooManyRequests, "Ya te enviamos un codigo hace menos de un minuto. Revisa tu correo o espera un momento.")

// guardarRegistroPendiente valida el formulario, guarda los datos (con la clave
// y el codigo cifrados) en registro_pendiente y envia el codigo al correo.
func guardarRegistroPendiente(datos models.DatosRegistro) (map[string]interface{}, error) {

	// 1. Validar igual que una cuenta normal
	email, fechaNacimiento, err := validarDatosRegistro(&datos)
	if err != nil {
		return nil, err
	}

	// 2. El correo no debe ser de una cuenta que ya existe
	if err := correoLibre(email); err != nil {
		return nil, err
	}

	// 3. Si ya habia un registro pendiente con ese correo, se reemplaza por este
	//    (el mas nuevo gana: un pendiente no es una cuenta, no tiene dueno todavia).
	//    Pero maximo un codigo por minuto.
	anterior, existe, err := buscarPendientePorEmail(email)
	if err != nil {
		return nil, err
	}
	if existe {
		if codigoMuyReciente(anterior) {
			return nil, errCodigoMuyPronto
		}
		borrarPendiente(anterior.Id)
	}

	// 4. Cifrar la clave y el codigo (nunca se guardan en texto)
	hashClave, err := helpers.Cifrar(datos.Contrasena)
	if err != nil {
		return nil, err
	}

	codigo := helpers.NumeroAleatorio()
	hashCodigo, err := helpers.Cifrar(codigo)
	if err != nil {
		return nil, err
	}

	// 5. Guardar el registro pendiente
	ahora := time.Now().UTC()

	pendiente := models.RegistroPendiente{
		Email:           email,
		Nombre:          datos.Nombre,
		Apellido:        datos.Apellido,
		FechaNacimiento: fechaNacimiento,
		VersionPolitica: strings.TrimSpace(datos.VersionPolitica),
<<<<<<< HEAD
=======
		Telefono:        datos.Telefono,
		Ciudad:          datos.Ciudad,
		Direccion:       datos.Direccion,
>>>>>>> f9ac36d0e99fa81e060ccdf1bef5c72dd704ce02
		ContrasenaHash:  hashClave,
		CodigoHash:      hashCodigo,
		FechaExpiracion: ahora.Add(minutosCodigoLogin * time.Minute),
		FechaEnvio:      ahora,
	}

	if err := helpers.Crear(helpers.UrlCrudAuth+"/registro_pendiente", pendiente, &pendiente); err != nil {
		return nil, err
	}

	// 6. Enviar el codigo; si el correo no sale, se borra el pendiente
	//    para que pueda intentar de nuevo de una vez
	if err := enviarCodigoPorCorreo(email, pendiente.Nombre, "verificar_registro", codigo, minutosCodigoLogin); err != nil {
		borrarPendiente(pendiente.Id)
		return nil, err
	}

	// El controller convierte el id en un token temporal (token_verificacion)
	return map[string]interface{}{
		"mensaje":               "Te enviamos un codigo a tu correo para confirmar la cuenta",
		"requiere_codigo":       true,
		"id_registro_pendiente": pendiente.Id,
	}, nil
}

// VerificarRegistro revisa el codigo. Si es correcto crea la cuenta (ya con el
// correo confirmado), borra el registro pendiente y deja la sesion iniciada.
func VerificarRegistro(datos models.DatosCodigoRegistro) (map[string]interface{}, error) {

	// 1. Traer el registro pendiente
	pendiente, err := buscarPendiente(datos.IdRegistroPendiente)
	if err != nil {
		return nil, err
	}

	// 2. Vencido o con demasiados intentos
	if pendiente.FechaExpiracion.Before(time.Now().UTC()) || pendiente.Intentos >= intentosAntesDeBloquear {
		return nil, helpers.NuevoError(http.StatusUnauthorized, "El codigo vencio. Pide uno nuevo.")
	}

	// 3. Comparar el codigo; si esta mal, se suma un intento
	if !helpers.CoincideCifrado(pendiente.CodigoHash, strings.TrimSpace(datos.Codigo)) {
		pendiente.Intentos++
		helpers.Actualizar(fmt.Sprintf("%s/registro_pendiente/%d", helpers.UrlCrudAuth, pendiente.Id), pendiente)
		return nil, helpers.NuevoError(http.StatusUnauthorized, "El codigo no es correcto")
	}

	// 4. Codigo correcto: recien ahora se crea la cuenta.
	//    Se revisa otra vez el correo, por si alguien lo registro en estos minutos.
	if err := correoLibre(pendiente.Email); err != nil {
		if err == errCorreoRegistrado {
			borrarPendiente(pendiente.Id)
		}
		return nil, err
	}

	nuevoUsuario := models.Usuario{
		Nombre:          pendiente.Nombre,
		Apellido:        pendiente.Apellido,
		Email:           pendiente.Email,
		FechaNacimiento: pendiente.FechaNacimiento,
<<<<<<< HEAD
=======
		Telefono:        pendiente.Telefono,
		Ciudad:          pendiente.Ciudad,
		Direccion:       pendiente.Direccion,
>>>>>>> f9ac36d0e99fa81e060ccdf1bef5c72dd704ce02
		AceptaTerminos:  true,
		// Prueba de la autorizacion: acepto la politica cuando lleno el formulario
		FechaAceptacionTerminos: pendiente.FechaCreacion,
		VersionPolitica:         pendiente.VersionPolitica,
		EmailVerificado:         true,
		Estado:                  "activo",
		Activo:                  true,
	}

	usuario, err := crearUsuarioConClave(nuevoUsuario, pendiente.ContrasenaHash)
	if err != nil {
		return nil, err
	}

	// 5. El pendiente ya no sirve: asi el codigo no se puede usar dos veces
	borrarPendiente(pendiente.Id)

	// La bienvenida sale en segundo plano (la pagina no espera el correo)
	go EnviarBienvenida(usuario)

	return sesionIniciada(usuario)
}

// ReenviarCodigoRegistro: boton "Reenviar codigo" despues de registrarse.
// Genera un codigo nuevo (el anterior deja de servir) y reinicia los intentos.
func ReenviarCodigoRegistro(datos models.DatosCodigoRegistro) (map[string]interface{}, error) {

	// 1. Traer el registro pendiente
	pendiente, err := buscarPendiente(datos.IdRegistroPendiente)
	if err != nil {
		return nil, err
	}

	// 2. Maximo un codigo por minuto
	if codigoMuyReciente(pendiente) {
		return nil, errCodigoMuyPronto
	}

	// 3. Codigo nuevo, cifrado
	codigo := helpers.NumeroAleatorio()
	hashCodigo, err := helpers.Cifrar(codigo)
	if err != nil {
		return nil, err
	}

	ahora := time.Now().UTC()
	pendiente.CodigoHash = hashCodigo
	pendiente.FechaExpiracion = ahora.Add(minutosCodigoLogin * time.Minute)
	pendiente.FechaEnvio = ahora
	pendiente.Intentos = 0

	if err := helpers.Actualizar(fmt.Sprintf("%s/registro_pendiente/%d", helpers.UrlCrudAuth, pendiente.Id), pendiente); err != nil {
		return nil, err
	}

	// 4. Enviarlo
	if err := enviarCodigoPorCorreo(pendiente.Email, pendiente.Nombre, "verificar_registro", codigo, minutosCodigoLogin); err != nil {
		return nil, err
	}

	return map[string]interface{}{"mensaje": "Te enviamos un codigo nuevo a tu correo"}, nil
}

// ------------------------------------------------------------
// Apoyo
// ------------------------------------------------------------

// buscarPendiente trae un registro pendiente por su id.
// Si ya no existe (se confirmo, se reemplazo o se borro): "Registrate de nuevo".
func buscarPendiente(id int) (models.RegistroPendiente, error) {

	if id <= 0 {
		return models.RegistroPendiente{}, errRegistroVencido
	}

	var pendiente models.RegistroPendiente

	err := helpers.ConsultarUno(fmt.Sprintf("%s/registro_pendiente/%d", helpers.UrlCrudAuth, id), &pendiente, "")
	if errorApi, ok := err.(*helpers.ErrorApi); ok && errorApi.Codigo == http.StatusNotFound {
		return models.RegistroPendiente{}, errRegistroVencido
	}
	if err != nil {
		return models.RegistroPendiente{}, err // el CRUD no responde (502)
	}
	if pendiente.Id == 0 {
		return models.RegistroPendiente{}, errRegistroVencido
	}

	return pendiente, nil
}

// buscarPendientePorEmail dice si ya hay un registro pendiente con ese correo.
func buscarPendientePorEmail(email string) (models.RegistroPendiente, bool, error) {

	var pendientes []models.RegistroPendiente

	if err := helpers.ConsultarLista(helpers.UrlCrudAuth+"/registro_pendiente?query=email:"+url.QueryEscape(email), &pendientes); err != nil {
		return models.RegistroPendiente{}, false, err
	}

	if len(pendientes) == 0 {
		return models.RegistroPendiente{}, false, nil
	}

	return pendientes[0], true, nil
}

// codigoMuyReciente: true si el ultimo codigo se envio hace menos de un minuto.
func codigoMuyReciente(pendiente models.RegistroPendiente) bool {
	return time.Now().UTC().Sub(pendiente.FechaEnvio) < segundosEntreCodigos*time.Second
}

// borrarPendiente elimina el registro pendiente (si falla, no detiene nada).
func borrarPendiente(id int) {
	helpers.Borrar(fmt.Sprintf("%s/registro_pendiente/%d", helpers.UrlCrudAuth, id))
}
