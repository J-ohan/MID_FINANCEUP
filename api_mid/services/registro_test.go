// GUÍA: PRUEBAS del registro con confirmacion de correo (registro.go).
// Simulan el CRUD de auth en memoria: no necesitan la base de datos encendida.

package services

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"

	beego "github.com/beego/beego/v2/server/web"
)

// ============================================================
// CRUD de auth falso (en memoria)
// ============================================================

type crudAuthFalso struct {
	usuarios     map[int]models.Usuario
	pendientes   map[int]models.RegistroPendiente
	credenciales []models.Credencial
	roles        []models.UsuarioRol
	siguienteId  int

	// llamadas guarda lo que pidio el MID ("POST /usuario", "DELETE /registro_pendiente/3"...)
	llamadas []string
}

// valorDelQuery saca un campo de "?query=email:x,activo:true".
func valorDelQuery(r *http.Request, campo string) string {
	for _, parte := range strings.Split(r.URL.Query().Get("query"), ",") {
		if clave, valor, ok := strings.Cut(parte, ":"); ok && clave == campo {
			return valor
		}
	}
	return ""
}

func responderJson(w http.ResponseWriter, codigo int, datos interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	json.NewEncoder(w).Encode(datos)
}

func (c *crudAuthFalso) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	partes := strings.Split(strings.TrimPrefix(r.URL.Path, "/v1/"), "/")
	tabla := partes[0]
	id := 0
	if len(partes) > 1 {
		id, _ = strconv.Atoi(partes[1])
	}
	c.llamadas = append(c.llamadas, strings.TrimSuffix(r.Method+" /"+strings.Join(partes, "/"), "/"))

	idUsuario, _ := strconv.Atoi(valorDelQuery(r, "id_usuario"))

	switch {

	// ---------- usuario ----------
	case r.Method == http.MethodGet && tabla == "usuario":
		lista := []models.Usuario{}
		for _, u := range c.usuarios {
			if u.Email == valorDelQuery(r, "email") {
				lista = append(lista, u)
			}
		}
		responderJson(w, 200, lista)

	case r.Method == http.MethodPost && tabla == "usuario":
		var u models.Usuario
		json.NewDecoder(r.Body).Decode(&u)
		c.siguienteId++
		u.Id = c.siguienteId
		c.usuarios[u.Id] = u
		responderJson(w, 201, u)

	// ---------- registro_pendiente ----------
	case r.Method == http.MethodGet && tabla == "registro_pendiente" && id > 0:
		pendiente, existe := c.pendientes[id]
		if !existe {
			responderJson(w, 200, "<QuerySeter> no row found") // asi responde el CRUD real
			return
		}
		responderJson(w, 200, pendiente)

	case r.Method == http.MethodGet && tabla == "registro_pendiente":
		lista := []models.RegistroPendiente{}
		for _, p := range c.pendientes {
			if p.Email == valorDelQuery(r, "email") {
				lista = append(lista, p)
			}
		}
		responderJson(w, 200, lista)

	case r.Method == http.MethodPost && tabla == "registro_pendiente":
		var p models.RegistroPendiente
		json.NewDecoder(r.Body).Decode(&p)
		c.siguienteId++
		p.Id = c.siguienteId
		p.FechaCreacion = time.Now().UTC() // como el auto_now_add del CRUD
		c.pendientes[p.Id] = p
		responderJson(w, 201, p)

	case r.Method == http.MethodPut && tabla == "registro_pendiente":
		var p models.RegistroPendiente
		json.NewDecoder(r.Body).Decode(&p)
		p.FechaCreacion = c.pendientes[id].FechaCreacion
		c.pendientes[id] = p
		responderJson(w, 200, "OK")

	case r.Method == http.MethodDelete && tabla == "registro_pendiente":
		delete(c.pendientes, id)
		responderJson(w, 200, "OK")

	// ---------- clave y rol ----------
	case r.Method == http.MethodGet && tabla == "credencial":
		lista := []models.Credencial{}
		for _, credencial := range c.credenciales {
			if credencial.IdUsuario.Id == idUsuario {
				lista = append(lista, credencial)
			}
		}
		responderJson(w, 200, lista)

	case r.Method == http.MethodPost && tabla == "credencial":
		var credencial models.Credencial
		json.NewDecoder(r.Body).Decode(&credencial)
		c.credenciales = append(c.credenciales, credencial)
		responderJson(w, 201, credencial)

	case r.Method == http.MethodGet && tabla == "usuario_rol":
		lista := []models.UsuarioRol{}
		for _, asignacion := range c.roles {
			if asignacion.IdUsuario.Id == idUsuario {
				lista = append(lista, asignacion)
			}
		}
		responderJson(w, 200, lista)

	case r.Method == http.MethodPost && tabla == "usuario_rol":
		var asignacion models.UsuarioRol
		json.NewDecoder(r.Body).Decode(&asignacion)
		c.roles = append(c.roles, asignacion)
		responderJson(w, 201, asignacion)

	case r.Method == http.MethodGet && tabla == "rol":
		rol := models.Rol{Id: 2, NombreRol: "Usuario", Activo: true}
		if id > 0 {
			responderJson(w, 200, rol)
		} else {
			responderJson(w, 200, []models.Rol{rol})
		}

	// Lo demas (permisos, auditoria, PUT del usuario...) solo responde OK
	default:
		responderJson(w, 200, "OK")
	}
}

// contarLlamadas cuenta cuantas veces el MID hizo exactamente esa llamada.
func (c *crudAuthFalso) contarLlamadas(llamadaBuscada string) int {
	total := 0
	for _, llamada := range c.llamadas {
		if llamada == llamadaBuscada {
			total++
		}
	}
	return total
}

// prepararCrud prende o apaga los codigos por correo y apunta el MID al CRUD falso.
func prepararCrud(t *testing.T, codigosPorCorreo bool) *crudAuthFalso {
	t.Setenv("CODIGOS_POR_CORREO", strconv.FormatBool(codigosPorCorreo))
	t.Setenv("LOGIN_CON_CODIGO", "")

	// Modo dev: sin Gmail, el correo se imprime en la consola en vez de enviarse
	modoOriginal := beego.BConfig.RunMode
	beego.BConfig.RunMode = "dev"
	t.Cleanup(func() { beego.BConfig.RunMode = modoOriginal })

	crud := &crudAuthFalso{
		usuarios:   map[int]models.Usuario{},
		pendientes: map[int]models.RegistroPendiente{},
	}
	servidor := httptest.NewServer(crud)
	t.Cleanup(servidor.Close)

	urlOriginal := helpers.UrlCrudAuth
	helpers.UrlCrudAuth = servidor.URL + "/v1"
	t.Cleanup(func() { helpers.UrlCrudAuth = urlOriginal })

	return crud
}

func formularioDeRegistro(email string) models.DatosRegistro {
	return models.DatosRegistro{
		Nombre:          "Laura",
		Apellido:        "Gomez",
		Email:           email,
		Contrasena:      "ClaveNueva123",
		AceptaTerminos:  true,
<<<<<<< HEAD
		VersionPolitica: VersionPoliticaVigente,
=======
		VersionPolitica: versionPoliticaVigente(),
>>>>>>> f9ac36d0e99fa81e060ccdf1bef5c72dd704ce02
		FechaNacimiento: "1998-04-12",
	}
}

// pendienteConCodigo guarda un registro pendiente con un codigo conocido.
// enviadoHace: hace cuanto se envio el codigo; venceEn: minutos para que venza (negativo = vencido).
func (c *crudAuthFalso) pendienteConCodigo(email string, codigo string, enviadoHace time.Duration, venceEn int) models.RegistroPendiente {
	hashCodigo, _ := helpers.Cifrar(codigo)
	hashClave, _ := helpers.Cifrar("ClaveNueva123")
	ahora := time.Now().UTC()

	c.siguienteId++
	pendiente := models.RegistroPendiente{
		Id:              c.siguienteId,
		Email:           email,
		Nombre:          "Laura",
		Apellido:        "Gomez",
<<<<<<< HEAD
		VersionPolitica: VersionPoliticaVigente,
=======
		VersionPolitica: versionPoliticaVigente(),
>>>>>>> f9ac36d0e99fa81e060ccdf1bef5c72dd704ce02
		ContrasenaHash:  hashClave,
		CodigoHash:      hashCodigo,
		FechaExpiracion: ahora.Add(time.Duration(venceEn) * time.Minute),
		FechaEnvio:      ahora.Add(-enviadoHace),
		FechaCreacion:   ahora.Add(-enviadoHace),
	}
	c.pendientes[pendiente.Id] = pendiente
	return pendiente
}

func codigoHttp(err error) int {
	if errorApi, ok := err.(*helpers.ErrorApi); ok {
		return errorApi.Codigo
	}
	return 0
}

// ============================================================
// 1. Registrarse (con codigos por correo)
// ============================================================

func TestRegistroNoCreaElUsuarioHastaConfirmar(t *testing.T) {
	crud := prepararCrud(t, true)

	resultado, err := Registrar(formularioDeRegistro("Laura@Correo.com "))

	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if resultado["requiere_codigo"] != true || resultado["id_registro_pendiente"] == nil {
		t.Errorf("debia pedir el codigo y devolver el id del pendiente; llego: %v", resultado)
	}
	// Lo mas importante: la tabla usuario no se toca
	if crud.contarLlamadas("POST /usuario") != 0 || len(crud.usuarios) != 0 {
		t.Error("NO debia crear el usuario antes de confirmar el correo")
	}
	if len(crud.pendientes) != 1 {
		t.Fatalf("debia guardar 1 registro pendiente; hay %d", len(crud.pendientes))
	}
	for _, p := range crud.pendientes {
		if p.Email != "laura@correo.com" {
			t.Errorf("el correo debia quedar en minuscula y sin espacios; quedo %q", p.Email)
		}
		if p.ContrasenaHash == "ClaveNueva123" || !helpers.CoincideCifrado(p.ContrasenaHash, "ClaveNueva123") {
			t.Error("la contrasena debia guardarse cifrada")
		}
	}
}

func TestRegistroConCorreoDeUnaCuentaExistente(t *testing.T) {
	crud := prepararCrud(t, true)
	crud.usuarios[1] = models.Usuario{Id: 1, Email: "ana@correo.com", EmailVerificado: true}

	_, err := Registrar(formularioDeRegistro("ana@correo.com"))

	if codigoHttp(err) != http.StatusConflict {
		t.Fatalf("esperaba 409, llego: %v", err)
	}
	if len(crud.pendientes) != 0 {
		t.Error("no debia guardar un pendiente para un correo que ya tiene cuenta")
	}
}

func TestRegistroReemplazaElPendienteAnterior(t *testing.T) {
	crud := prepararCrud(t, true)
	viejo := crud.pendienteConCodigo("sofi@correo.com", "111111", 5*time.Minute, 5)

	formulario := formularioDeRegistro("sofi@correo.com")
	formulario.Nombre = "Sofia"
	if _, err := Registrar(formulario); err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}

	if _, sigue := crud.pendientes[viejo.Id]; sigue {
		t.Error("el pendiente anterior debia reemplazarse")
	}
	if len(crud.pendientes) != 1 {
		t.Fatalf("debia quedar un solo pendiente por correo; hay %d", len(crud.pendientes))
	}
	for _, p := range crud.pendientes {
		if p.Nombre != "Sofia" {
			t.Errorf("debian quedar los datos nuevos; quedo %q", p.Nombre)
		}
	}
}

func TestRegistroMaximoUnCodigoPorMinuto(t *testing.T) {
	crud := prepararCrud(t, true)
	crud.pendienteConCodigo("luis@correo.com", "111111", 10*time.Second, 9)

	_, err := Registrar(formularioDeRegistro("luis@correo.com"))

	if codigoHttp(err) != http.StatusTooManyRequests {
		t.Fatalf("esperaba 429, llego: %v", err)
	}
}

// ============================================================
// 2. Confirmar el codigo
// ============================================================

func TestCodigoCorrectoCreaLaCuentaConfirmada(t *testing.T) {
	crud := prepararCrud(t, true)
	pendiente := crud.pendienteConCodigo("laura@correo.com", "123456", 2*time.Minute, 8)

	sesion, err := VerificarRegistro(models.DatosCodigoRegistro{IdRegistroPendiente: pendiente.Id, Codigo: " 123456 "})

	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if sesion["token"] == nil || sesion["token"] == "" {
		t.Error("debia entregar la sesion iniciada (token)")
	}
	// 1. Se creo UN usuario, ya confirmado
	if crud.contarLlamadas("POST /usuario") != 1 {
		t.Fatalf("debia crear el usuario una vez; llamadas: %v", crud.llamadas)
	}
	for _, u := range crud.usuarios {
		if !u.EmailVerificado || u.Email != "laura@correo.com" || !u.AceptaTerminos {
			t.Errorf("el usuario debia quedar confirmado y con la politica aceptada; quedo %+v", u)
		}
	}
	// 2. La clave que escribio en el formulario sirve para entrar
	if len(crud.credenciales) != 1 || !helpers.CoincideCifrado(crud.credenciales[0].ContrasenaHash, "ClaveNueva123") {
		t.Error("debia guardar la clave cifrada del registro pendiente")
	}
	// 3. Rol Usuario y el pendiente borrado
	if len(crud.roles) != 1 {
		t.Error("debia asignar el rol Usuario")
	}
	if len(crud.pendientes) != 0 {
		t.Error("el registro pendiente debia borrarse")
	}
}

func TestElCodigoNoSirveDosVeces(t *testing.T) {
	crud := prepararCrud(t, true)
	pendiente := crud.pendienteConCodigo("laura@correo.com", "123456", time.Minute, 9)
	datos := models.DatosCodigoRegistro{IdRegistroPendiente: pendiente.Id, Codigo: "123456"}

	if _, err := VerificarRegistro(datos); err != nil {
		t.Fatalf("la primera vez debia funcionar: %v", err)
	}
	_, err := VerificarRegistro(datos)

	if codigoHttp(err) != http.StatusUnauthorized {
		t.Fatalf("la segunda vez esperaba 401, llego: %v", err)
	}
	if len(crud.usuarios) != 1 {
		t.Errorf("debia existir un solo usuario; hay %d", len(crud.usuarios))
	}
}

func TestCodigoIncorrectoSumaUnIntento(t *testing.T) {
	crud := prepararCrud(t, true)
	pendiente := crud.pendienteConCodigo("laura@correo.com", "123456", time.Minute, 9)

	_, err := VerificarRegistro(models.DatosCodigoRegistro{IdRegistroPendiente: pendiente.Id, Codigo: "999999"})

	if codigoHttp(err) != http.StatusUnauthorized {
		t.Fatalf("esperaba 401, llego: %v", err)
	}
	if crud.pendientes[pendiente.Id].Intentos != 1 {
		t.Errorf("debia sumar 1 intento; quedo en %d", crud.pendientes[pendiente.Id].Intentos)
	}
	if len(crud.usuarios) != 0 {
		t.Error("con el codigo mal no debia crear el usuario")
	}
}

func TestCodigoVencidoOConCincoIntentos(t *testing.T) {
	crud := prepararCrud(t, true)
	vencido := crud.pendienteConCodigo("uno@correo.com", "123456", 15*time.Minute, -5)
	bloqueado := crud.pendienteConCodigo("dos@correo.com", "123456", time.Minute, 9)
	bloqueado.Intentos = intentosAntesDeBloquear
	crud.pendientes[bloqueado.Id] = bloqueado

	for _, pendiente := range []models.RegistroPendiente{vencido, bloqueado} {
		// Aunque el codigo sea el correcto, ya no sirve
		_, err := VerificarRegistro(models.DatosCodigoRegistro{IdRegistroPendiente: pendiente.Id, Codigo: "123456"})
		if codigoHttp(err) != http.StatusUnauthorized {
			t.Errorf("%s: esperaba 401, llego: %v", pendiente.Email, err)
		}
	}
	if len(crud.usuarios) != 0 {
		t.Error("no debia crear ningun usuario")
	}
}

// ============================================================
// 3. Reenviar el codigo
// ============================================================

func TestReenviarCambiaElCodigoYReiniciaIntentos(t *testing.T) {
	crud := prepararCrud(t, true)
	pendiente := crud.pendienteConCodigo("laura@correo.com", "123456", 2*time.Minute, 8)
	pendiente.Intentos = 3
	crud.pendientes[pendiente.Id] = pendiente

	if _, err := ReenviarCodigoRegistro(models.DatosCodigoRegistro{IdRegistroPendiente: pendiente.Id}); err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}

	nuevo := crud.pendientes[pendiente.Id]
	if helpers.CoincideCifrado(nuevo.CodigoHash, "123456") {
		t.Error("el codigo anterior debia dejar de servir")
	}
	if nuevo.Intentos != 0 {
		t.Errorf("los intentos debian volver a 0; quedaron %d", nuevo.Intentos)
	}
}

func TestReenviarMaximoUnoPorMinuto(t *testing.T) {
	crud := prepararCrud(t, true)
	pendiente := crud.pendienteConCodigo("laura@correo.com", "123456", 20*time.Second, 9)

	_, err := ReenviarCodigoRegistro(models.DatosCodigoRegistro{IdRegistroPendiente: pendiente.Id})

	if codigoHttp(err) != http.StatusTooManyRequests {
		t.Fatalf("esperaba 429, llego: %v", err)
	}
}

// ============================================================
// 4. Sin codigos por correo (PC sin Gmail)
// ============================================================

func TestSinCodigosLaCuentaSeCreaDeUnaVez(t *testing.T) {
	crud := prepararCrud(t, false)

	sesion, err := Registrar(formularioDeRegistro("laura@correo.com"))

	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if sesion["token"] == nil || len(crud.usuarios) != 1 || len(crud.pendientes) != 0 {
		t.Errorf("sin codigos debia crear la cuenta directo y entregar la sesion; usuarios=%d pendientes=%d",
			len(crud.usuarios), len(crud.pendientes))
	}
}

// ============================================================
// 5. El token temporal del registro no sirve para otra cosa
// ============================================================

func TestTokenDelRegistroNoSirveEnElLogin(t *testing.T) {
	token, err := helpers.CrearTokenRegistro(5)
	if err != nil {
		t.Fatal(err)
	}

	if id, err := helpers.LeerTokenRegistro(token); err != nil || id != 5 {
		t.Errorf("el token del registro debia leerse con LeerTokenRegistro; id=%d err=%v", id, err)
	}
	if _, err := helpers.LeerTokenVerificacion(token); err == nil {
		t.Error("el token del registro NO debia servir para el codigo del login")
	}

	tokenLogin, _ := helpers.CrearTokenVerificacion(5)
	if _, err := helpers.LeerTokenRegistro(tokenLogin); err == nil {
		t.Error("el token del login NO debia servir para confirmar un registro")
	}
}
