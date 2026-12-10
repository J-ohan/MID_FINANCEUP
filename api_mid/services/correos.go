package services

import (
	"fmt"
	"html"
	"strings"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

// ============================================================
// CORREOS DE AVISO
// Correos que FinanceUp manda cuando pasa algo:
//   - AvisarCursoNuevo: el admin publico un curso (a todos los usuarios activos)
//   - EnviarBienvenida: alguien se registro
//   - AvisarRespuestaPqr: el asesor respondio una PQR
//
// Se llaman con "go" (en segundo plano) para que quien hizo la accion
// no espere a que salgan los correos. Si un correo falla, la accion
// (crear el curso, registrarse, responder) ya quedo guardada igual:
// el error solo se escribe en la consola del MID.
//
// Todo texto que escribe una persona (titulo, mensaje...) pasa por
// html.EscapeString para que nadie pueda meter codigo HTML en el correo.
// ============================================================

// AvisarCursoNuevo le cuenta a todos los usuarios activos que hay un curso nuevo.
func AvisarCursoNuevo(curso models.ModuloEducativo) {

	// 1. Usuarios activos (no se avisa a cuentas inactivas o suspendidas)
	var usuarios []models.Usuario
	if err := helpers.ConsultarLista(helpers.UrlCrudAuth+"/usuario?query=activo:true,estado:activo&limit=10000", &usuarios); err != nil {
		fmt.Println("[CORREO] No se pudo traer la lista de usuarios para avisar del curso:", err)
		return
	}

	// 2. Armar el correo (es el mismo para todos, solo cambia el nombre)
	asunto := "Nuevo curso en FinanceUp: " + curso.Titulo
	enlace := fmt.Sprintf("%s/educacion/curso/%d", helpers.UrlCliente, curso.Id)

	detalle := html.EscapeString(curso.Descripcion)
	if curso.Duracion != "" {
		detalle += "<br><br><strong>Nivel:</strong> " + html.EscapeString(curso.Nivel) +
			" &middot; <strong>Duracion:</strong> " + html.EscapeString(curso.Duracion)
	}

	// 3. Enviar a quien ya acepto la politica de datos vigente y confirmo su correo
	// (a un correo sin confirmar no se le manda nada: puede estar mal escrito)
	enviados, total := 0, 0
	vigente := versionPoliticaVigente() // se lee una sola vez, no una por usuario

	for _, usuario := range usuarios {
		if usuario.Email == "" || !usuario.EmailVerificado || usuario.VersionPolitica != vigente {
			continue
		}
		total++

		cuerpo := plantillaCorreo(
			"CURSO NUEVO",
			"Hola "+html.EscapeString(usuario.Nombre),
			"Publicamos el curso <strong>"+html.EscapeString(curso.Titulo)+"</strong>.<br><br>"+detalle,
			"Ver el curso",
			enlace,
		)

		if helpers.EnviarCorreo(usuario.Email, asunto, cuerpo) == nil {
			enviados++
		}
	}

	// 4. Resumen en la consola para saber si todo salio
	fmt.Printf("[CORREO] Curso \"%s\": avisados %d de %d usuarios\n", curso.Titulo, enviados, total)
}

// EnviarBienvenida le da la bienvenida a quien se acaba de registrar.
func EnviarBienvenida(usuario models.Usuario) {

	cuerpo := plantillaCorreo(
		"BIENVENIDA",
		"Hola "+html.EscapeString(usuario.Nombre)+", te damos la bienvenida a FinanceUp",
		"Tu cuenta ya esta lista. Desde ahora puedes registrar tus movimientos, "+
			"crear metas de ahorro, aprender con nuestros cursos y conocer las ofertas de nuestros aliados.<br><br>"+
			"Recuerda: cada vez que inicies sesion te enviaremos un codigo a este correo.",
		"Entrar a FinanceUp",
		helpers.UrlCliente+"/login",
	)

	if err := helpers.EnviarCorreo(usuario.Email, "Bienvenido a FinanceUp", cuerpo); err != nil {
		fmt.Println("[CORREO] No se envio la bienvenida a", usuario.Email, "->", err)
	}
}

// AvisarRespuestaPqr le avisa al dueno de la PQR que el asesor le respondio.
func AvisarRespuestaPqr(pqr models.Pqr, mensaje string) {

	// 1. El dueno de la PQR
	usuario, err := BuscarUsuario(pqr.IdUsuario)
	if err != nil || usuario.Email == "" {
		fmt.Println("[CORREO] No se encontro el correo del dueno de la PQR", pqr.Radicado)
		return
	}

	// 2. El mensaje del asesor (los saltos de linea se ven en el correo)
	mensajeHtml := strings.ReplaceAll(html.EscapeString(mensaje), "\n", "<br>")

	cuerpo := plantillaCorreo(
		"RESPUESTA A TU PQR",
		"Hola "+html.EscapeString(usuario.Nombre),
		"Tu solicitud <strong>"+html.EscapeString(pqr.Radicado)+"</strong> ("+html.EscapeString(pqr.Titulo)+") tiene una respuesta:"+
			"<br><br><em>"+mensajeHtml+"</em>",
		"Ver mi PQR",
		helpers.UrlCliente+"/ver-pqr/"+pqr.Radicado,
	)

	// 3. Enviar
	if err := helpers.EnviarCorreo(usuario.Email, "Respondimos tu PQR "+pqr.Radicado, cuerpo); err != nil {
		fmt.Println("[CORREO] No se envio el aviso de la PQR", pqr.Radicado, "->", err)
	}
}

// plantillaCorreo arma el HTML de los avisos con el mismo diseno verde
// del correo del codigo de verificacion.
//   - etiqueta: texto pequeno de arriba ("CURSO NUEVO")
//   - titulo y parrafo: deben llegar ya escapados (pueden traer <strong> o <br>)
//   - textoBoton y enlace: el boton que lleva a la pagina
func plantillaCorreo(etiqueta string, titulo string, parrafo string, textoBoton string, enlace string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="es">
<body style="margin:0;padding:0;background:#f4f7f6;font-family:Arial,Helvetica,sans-serif">
  <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" border="0" style="background:#f4f7f6;padding:32px 12px">
    <tr><td align="center">
      <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" border="0" style="max-width:520px;background:#ffffff;border-radius:16px;overflow:hidden">
        <tr><td style="padding:22px 32px;background:#145c4b;color:#ffffff;font-size:20px;font-weight:bold">FinanceUp</td></tr>
        <tr><td style="padding:32px">
          <div style="display:inline-block;padding:7px 11px;border-radius:20px;background:#e9f6f0;color:#176b52;font-size:12px;font-weight:bold">%s</div>
          <h1 style="margin:20px 0 12px;font-size:23px;line-height:1.3;color:#18332f">%s</h1>
          <p style="margin:0 0 24px;font-size:15px;line-height:1.6;color:#52645f">%s</p>
          <a href="%s" style="display:inline-block;padding:12px 22px;border-radius:10px;background:#145c4b;color:#ffffff;font-size:15px;font-weight:bold;text-decoration:none">%s</a>
        </td></tr>
        <tr><td style="padding:18px 32px;background:#f8faf9;border-top:1px solid #edf1ef;font-size:12px;line-height:1.5;color:#778681">Este es un mensaje automatico de FinanceUp. Por favor, no respondas a este correo.</td></tr>
      </table>
    </td></tr>
  </table>
</body>
</html>`, etiqueta, titulo, parrafo, html.EscapeString(enlace), textoBoton)
}
