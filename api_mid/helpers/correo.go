// GUÍA: HELPER: envía correos por Gmail (SMTP).

package helpers

import (
<<<<<<< HEAD
<<<<<<< HEAD
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"os"
	"strings"

	beego "github.com/beego/beego/v2/server/web"
	"golang.org/x/oauth2"
)

// ============================================================
// CORREO CON GMAIL
// Archivos (dentro de api_mid, NO se suben a git):
//   credentials/credentials.json -> se descarga de Google Cloud Console
//   token/token.json             -> se crea solo la primera vez que se autoriza
// ============================================================

const (
	archivoCredenciales = "credentials/credentials.json"
	archivoToken        = "token/token.json"
	urlEnviarGmail      = "https://gmail.googleapis.com/gmail/v1/users/me/messages/send"
	permisoEnviarGmail  = "https://www.googleapis.com/auth/gmail.send"
)

// clienteGmail se crea una sola vez al arrancar (CargarCorreo) y se reusa.
var clienteGmail *http.Client

// CargarCorreo prepara Gmail al arrancar el MID (se llama en main.go).
// Si todavia no existe token.json, pide la autorizacion en la consola.
func CargarCorreo() {

	configuracion, err := leerCredenciales()
	if err != nil {
		fmt.Println("[AVISO] Gmail no configurado:", err)
		return
	}

	token, err := leerToken()
	if err != nil {
		if token, err = autorizarEnConsola(configuracion); err != nil {
			fmt.Println("[AVISO] Gmail no autorizado:", err)
			return
		}
	}

	// El cliente renueva el permiso solo cuando vence
	clienteGmail = configuracion.Client(context.Background(), token)
}

// EnviarCorreo manda un correo de texto con Gmail.
// Sin Gmail configurado: en modo dev lo muestra en la consola; si no, error 503.
func EnviarCorreo(para string, asunto string, cuerpo string) error {

	if clienteGmail == nil {
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"mime"
	"net"
	"net/http"
	"net/smtp"
	"os"
	"strings"
	"time"

	beego "github.com/beego/beego/v2/server/web"
)

// ============================================================
// CORREO CON GMAIL (SMTP)
// El MID entra a la cuenta de Gmail de FinanceUp con una "contrasena de
// aplicacion" (no la clave normal) y envia los codigos por SMTP.
// Variables del .env:
//   SMTP_HOST     servidor (por defecto smtp.gmail.com)
//   SMTP_PORT     465 = conexion cifrada desde el inicio (por defecto); 587 = STARTTLS
//   SMTP_USUARIO  correo de FinanceUp que envia
//   SMTP_CLAVE    contrasena de aplicacion de 16 letras (los espacios se quitan)
// ============================================================

type configuracionCorreo struct {
	host    string
	puerto  string
	usuario string
	clave   string
}

// correo queda vacio si falta el usuario o la clave
var correo configuracionCorreo

// CargarCorreo lee los datos de Gmail al arrancar el MID (se llama en main.go).
func CargarCorreo() {

	correo = configuracionCorreo{
		host:    valorOPorDefecto("SMTP_HOST", "smtp.gmail.com"),
		puerto:  valorOPorDefecto("SMTP_PORT", "465"),
		usuario: strings.TrimSpace(os.Getenv("SMTP_USUARIO")),
		// Gmail muestra la clave de aplicacion en grupos de 4 con espacios
		clave: strings.ReplaceAll(os.Getenv("SMTP_CLAVE"), " ", ""),
	}

	if !CorreoConfigurado() {
		fmt.Println("[AVISO] Correo sin configurar (SMTP_USUARIO y SMTP_CLAVE): los codigos solo se muestran en la consola en modo dev")
		return
	}

	fmt.Printf("[CORREO] Los codigos salen desde %s (%s:%s)\n", correo.usuario, correo.host, correo.puerto)
}

// CorreoConfigurado dice si hay cuenta de Gmail para enviar.
func CorreoConfigurado() bool {
	return correo.usuario != "" && correo.clave != ""
}

// EnviarCorreo manda un correo en HTML.
// Sin Gmail configurado: en modo dev lo muestra en la consola; si no, error 503.
func EnviarCorreo(para string, asunto string, cuerpo string) error {

	if !CorreoConfigurado() {
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
		if beego.BConfig.RunMode == "dev" {
			fmt.Printf("[CORREO - SOLO DESARROLLO] Para: %s | %s\n%s\n", para, asunto, cuerpo)
			return nil
		}
		return NuevoError(http.StatusServiceUnavailable, "El servicio de correo no esta configurado")
	}

<<<<<<< HEAD
<<<<<<< HEAD
	// Mensaje en formato MIME (el asunto se codifica para que salgan las tildes)
	mensaje := strings.Join([]string{
		"To: " + para,
		"Subject: " + mime.QEncoding.Encode("utf-8", asunto),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=\"UTF-8\"",
		"",
		cuerpo,
	}, "\r\n")

	cuerpoPeticion, _ := json.Marshal(map[string]string{
		"raw": base64.RawURLEncoding.EncodeToString([]byte(mensaje)),
	})

	respuesta, err := clienteGmail.Post(urlEnviarGmail, "application/json", bytes.NewReader(cuerpoPeticion))
	if err != nil {
		return NuevoError(http.StatusBadGateway, "No fue posible comunicarse con Gmail")
	}
	defer respuesta.Body.Close()

	if respuesta.StatusCode != http.StatusOK {
		return NuevoError(http.StatusBadGateway, "Gmail no pudo enviar el correo")
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	// Mensaje en formato MIME: el asunto se codifica para las tildes y
	// el cuerpo va en base64 para que Gmail no corte lineas largas
	mensaje := strings.Join([]string{
		"From: " + mime.QEncoding.Encode("utf-8", "FinanceUp") + " <" + correo.usuario + ">",
		"To: " + para,
		"Subject: " + mime.QEncoding.Encode("utf-8", asunto),
		"Date: " + time.Now().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=\"UTF-8\"",
		"Content-Transfer-Encoding: base64",
		"",
		enLineas(base64.StdEncoding.EncodeToString([]byte(cuerpo))),
	}, "\r\n")

	if err := enviarPorSmtp(para, []byte(mensaje)); err != nil {
		fmt.Println("[CORREO] No se pudo enviar:", err)
		return NuevoError(http.StatusBadGateway, "No fue posible enviar el correo, intenta de nuevo")
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	}

	return nil
}

<<<<<<< HEAD
<<<<<<< HEAD
// leerCredenciales arma la configuracion OAuth con credentials.json
// (sirve tanto para credenciales de "Aplicacion de escritorio" como "Web").
func leerCredenciales() (*oauth2.Config, error) {

	contenido, err := os.ReadFile(archivoCredenciales)
	if err != nil {
		return nil, fmt.Errorf("no se encontro %s", archivoCredenciales)
	}

	type datosCliente struct {
		ClientID     string   `json:"client_id"`
		ClientSecret string   `json:"client_secret"`
		AuthURI      string   `json:"auth_uri"`
		TokenURI     string   `json:"token_uri"`
		RedirectURIs []string `json:"redirect_uris"`
	}

	var archivo struct {
		Installed *datosCliente `json:"installed"`
		Web       *datosCliente `json:"web"`
	}

	if err := json.Unmarshal(contenido, &archivo); err != nil {
		return nil, fmt.Errorf("%s no es valido", archivoCredenciales)
	}

	datos := archivo.Installed
	if datos == nil {
		datos = archivo.Web
	}

	if datos == nil || datos.ClientID == "" || len(datos.RedirectURIs) == 0 {
		return nil, fmt.Errorf("%s no tiene los datos del cliente", archivoCredenciales)
	}

	return &oauth2.Config{
		ClientID:     datos.ClientID,
		ClientSecret: datos.ClientSecret,
		RedirectURL:  "http://localhost:8085/oauth2callback",
		Scopes:       []string{permisoEnviarGmail},
		Endpoint:     oauth2.Endpoint{AuthURL: datos.AuthURI, TokenURL: datos.TokenURI},
	}, nil
}

// leerToken lee el permiso guardado en token.json.
func leerToken() (*oauth2.Token, error) {

	contenido, err := os.ReadFile(archivoToken)
	if err != nil {
		return nil, err
	}

	token := &oauth2.Token{}
	if err := json.Unmarshal(contenido, token); err != nil {
		return nil, err
	}

	return token, nil
}

// autorizarEnConsola pide el permiso de Gmail UNA vez y lo guarda en token.json:
// muestra un enlace, la persona lo abre, acepta y pega el codigo en la consola.
func autorizarEnConsola(configuracion *oauth2.Config) (*oauth2.Token, error) {

	fmt.Println("==================== AUTORIZAR GMAIL ====================")
	fmt.Println("1. Abre este enlace en el navegador y acepta los permisos:")
	fmt.Println(configuracion.AuthCodeURL("financeup", oauth2.AccessTypeOffline, oauth2.ApprovalForce))
	fmt.Println("2. Google te lleva a una pagina que no carga (es normal).")
	fmt.Println("   Copia la direccion completa del navegador y pegala aqui:")

	var codigo string
	if _, err := fmt.Scan(&codigo); err != nil {
		return nil, fmt.Errorf("no se pudo leer el codigo")
	}

	// Sirve pegar solo el codigo o toda la direccion del navegador
	codigo = strings.TrimSpace(codigo)
	if direccion, err := url.Parse(codigo); err == nil && direccion.Query().Get("code") != "" {
		codigo = direccion.Query().Get("code")
	} else if limpio, err := url.QueryUnescape(codigo); err == nil {
		codigo = limpio
	}

	token, err := configuracion.Exchange(context.Background(), codigo)
	if err != nil {
		return nil, fmt.Errorf("Google no acepto el codigo")
	}

	// Guardar el permiso para no pedirlo otra vez
	if err := os.MkdirAll("token", 0700); err != nil {
		return nil, err
	}

	contenido, _ := json.Marshal(token)
	if err := os.WriteFile(archivoToken, contenido, 0600); err != nil {
		return nil, err
	}

	fmt.Println("Gmail autorizado. Permiso guardado en", archivoToken)

	return token, nil
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// enviarPorSmtp abre la conexion con Gmail, inicia sesion y entrega el mensaje.
func enviarPorSmtp(para string, mensaje []byte) error {

	direccion := net.JoinHostPort(correo.host, correo.puerto)
	acceso := smtp.PlainAuth("", correo.usuario, correo.clave, correo.host)

	// 587: Go pasa a conexion cifrada (STARTTLS) solo
	if correo.puerto != "465" {
		return smtp.SendMail(direccion, acceso, correo.usuario, []string{para}, mensaje)
	}

	// 465: la conexion es cifrada desde el inicio
	conexion, err := tls.DialWithDialer(&net.Dialer{Timeout: 10 * time.Second}, "tcp", direccion, &tls.Config{ServerName: correo.host})
	if err != nil {
		return err
	}
	conexion.SetDeadline(time.Now().Add(20 * time.Second))

	cliente, err := smtp.NewClient(conexion, correo.host)
	if err != nil {
		conexion.Close()
		return err
	}
	defer cliente.Close()

	if err := cliente.Auth(acceso); err != nil {
		return err
	}
	if err := cliente.Mail(correo.usuario); err != nil {
		return err
	}
	if err := cliente.Rcpt(para); err != nil {
		return err
	}

	escritor, err := cliente.Data()
	if err != nil {
		return err
	}
	if _, err := escritor.Write(mensaje); err != nil {
		return err
	}
	if err := escritor.Close(); err != nil {
		return err
	}

	return cliente.Quit()
}

// enLineas parte el base64 en lineas de 76 letras (lo que pide el formato MIME).
func enLineas(texto string) string {

	var lineas []string
	for len(texto) > 76 {
		lineas = append(lineas, texto[:76])
		texto = texto[76:]
	}

	return strings.Join(append(lineas, texto), "\r\n")
}

func valorOPorDefecto(variable string, porDefecto string) string {
	if valor := strings.TrimSpace(os.Getenv(variable)); valor != "" {
		return valor
	}
	return porDefecto
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
}
