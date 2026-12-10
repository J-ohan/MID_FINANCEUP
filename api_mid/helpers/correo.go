// GUÍA: HELPER: envía correos por Gmail (SMTP).

package helpers

import (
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
		if beego.BConfig.RunMode == "dev" {
			fmt.Printf("[CORREO - SOLO DESARROLLO] Para: %s | %s\n%s\n", para, asunto, cuerpo)
			return nil
		}
		return NuevoError(http.StatusServiceUnavailable, "El servicio de correo no esta configurado")
	}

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
	}

	return nil
}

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
}
