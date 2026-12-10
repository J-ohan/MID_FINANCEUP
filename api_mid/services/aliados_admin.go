package services

import (
	"fmt"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"unicode/utf8"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

// ============================================================
// ADMINISTRAR ALIADOS Y SUS ASESORES (solo admin: el filtro ya lo revisa)
// Aliado = banco del CRUD de negocio. Retirar no borra: deja activo = false
// para que las ofertas y solicitudes viejas sigan apuntando a el.
// ============================================================

// Tipos que acepta la tabla negocio.banco
var tiposAliado = map[string]bool{"banco": true, "fintech": true, "comercio": true}

// AliadosAdmin devuelve todos los aliados (activos y retirados) para el panel.
// El selector del formulario de ofertas usa solo los activos.
func AliadosAdmin() ([]map[string]interface{}, error) {

	var bancos []models.Banco
	if err := helpers.ConsultarLista(helpers.UrlCrudNegocio+"/banco?sortby=NombreBanco&order=asc&limit=1000", &bancos); err != nil {
		return nil, err
	}

	lista := []map[string]interface{}{}
	for _, banco := range bancos {
		lista = append(lista, datosAliado(banco))
	}

	return lista, nil
}

// CrearAliado guarda un banco nuevo (queda activo).
func CrearAliado(datos models.DatosAliadoAdmin) (map[string]interface{}, error) {

	if err := validarAliado(&datos, 0); err != nil {
		return nil, err
	}

	banco := models.Banco{Estado: "activo", Activo: true}
	pasarDatosAliado(&banco, datos)

	var creado models.Banco
	if err := helpers.Crear(helpers.UrlCrudNegocio+"/banco", banco, &creado); err != nil {
		return nil, err
	}

	return map[string]interface{}{"mensaje": "Aliado creado", "id": creado.Id}, nil
}

// EditarAliado cambia los datos del banco. Con activo = true tambien lo reactiva.
func EditarAliado(id int, datos models.DatosAliadoAdmin) (map[string]interface{}, error) {

	banco, err := buscarAliado(id)
	if err != nil {
		return nil, err
	}

	if err := validarAliado(&datos, id); err != nil {
		return nil, err
	}

	pasarDatosAliado(&banco, datos)
	banco.Activo = datos.Activo
	banco.Estado = estadoAliado(datos.Activo)

	// El CRUD reemplaza el registro: se manda el banco completo
	if err := helpers.Actualizar(fmt.Sprintf("%s/banco/%d", helpers.UrlCrudNegocio, id), banco); err != nil {
		return nil, err
	}

	return map[string]interface{}{"mensaje": "Aliado actualizado", "id": id}, nil
}

// RetirarAliado deja el banco inactivo: sus ofertas salen de la vitrina.
func RetirarAliado(id int) (map[string]interface{}, error) {

	banco, err := buscarAliado(id)
	if err != nil {
		return nil, err
	}

	banco.Activo = false
	banco.Estado = estadoAliado(false)

	if err := helpers.Actualizar(fmt.Sprintf("%s/banco/%d", helpers.UrlCrudNegocio, id), banco); err != nil {
		return nil, err
	}

	return map[string]interface{}{"mensaje": "Aliado retirado", "id": id}, nil
}

// AsesoresAliado lista los asesores del banco (activos y retirados).
func AsesoresAliado(idBanco int) ([]map[string]interface{}, error) {

	if _, err := buscarAliado(idBanco); err != nil {
		return nil, err
	}

	var asesores []models.AsesorBancario
	if err := helpers.ConsultarLista(fmt.Sprintf("%s/asesor_bancario?query=id_banco:%d&sortby=Nombre&order=asc&limit=1000", helpers.UrlCrudNegocio, idBanco), &asesores); err != nil {
		return nil, err
	}

	lista := []map[string]interface{}{}
	for _, asesor := range asesores {
		lista = append(lista, map[string]interface{}{
			"id":           asesor.Id,
			"nombre":       asesor.Nombre,
			"apellido":     asesor.Apellido,
			"email":        asesor.Email,
			"telefono":     asesor.Telefono,
			"especialidad": asesor.Especialidad,
			"activo":       asesor.Activo,
		})
	}

	return lista, nil
}

// GuardarAsesor crea (idAsesor = 0) o edita un asesor del banco.
func GuardarAsesor(idBanco int, idAsesor int, datos models.DatosAsesorAdmin) (map[string]interface{}, error) {

	if _, err := buscarAliado(idBanco); err != nil {
		return nil, err
	}

	if err := validarAsesor(&datos); err != nil {
		return nil, err
	}

	if idAsesor == 0 {
		asesor := models.AsesorBancario{IdBanco: &models.Ref{Id: idBanco}, Activo: true}
		pasarDatosAsesor(&asesor, datos)

		var creado models.AsesorBancario
		if err := helpers.Crear(helpers.UrlCrudNegocio+"/asesor_bancario", asesor, &creado); err != nil {
			return nil, err
		}

		return map[string]interface{}{"mensaje": "Asesor creado", "id": creado.Id}, nil
	}

	asesor, err := buscarAsesor(idBanco, idAsesor)
	if err != nil {
		return nil, err
	}

	pasarDatosAsesor(&asesor, datos)
	asesor.Activo = datos.Activo

	if err := helpers.Actualizar(fmt.Sprintf("%s/asesor_bancario/%d", helpers.UrlCrudNegocio, idAsesor), asesor); err != nil {
		return nil, err
	}

	return map[string]interface{}{"mensaje": "Asesor actualizado", "id": idAsesor}, nil
}

// RetirarAsesor deja el asesor inactivo (ya no recibe solicitudes nuevas).
func RetirarAsesor(idBanco int, idAsesor int) (map[string]interface{}, error) {

	asesor, err := buscarAsesor(idBanco, idAsesor)
	if err != nil {
		return nil, err
	}

	asesor.Activo = false

	if err := helpers.Actualizar(fmt.Sprintf("%s/asesor_bancario/%d", helpers.UrlCrudNegocio, idAsesor), asesor); err != nil {
		return nil, err
	}

	return map[string]interface{}{"mensaje": "Asesor retirado", "id": idAsesor}, nil
}

// datosAliado es como el panel muestra un banco.
func datosAliado(banco models.Banco) map[string]interface{} {
	return map[string]interface{}{
		"id":          banco.Id,
		"nombre":      banco.NombreBanco,
		"tipo":        banco.TipoAliado,
		"siglas":      banco.LogoTexto,
		"color":       banco.LogoFondo,
		"descripcion": banco.Descripcion,
		"url_logo":    banco.UrlLogo,
		"activo":      banco.Activo,
		"ciudad":      banco.Ciudad,
		"contacto":    banco.Contacto,
		"telefono":    banco.Telefono,
		"email":       banco.Email,
		"comision":    banco.ComisionPorcentaje,
		"sitio_web":   banco.SitioWeb,
	}
}

// buscarAliado trae el banco (activo o retirado) o responde 404.
func buscarAliado(id int) (models.Banco, error) {

	var banco models.Banco
	if err := helpers.ConsultarUno(fmt.Sprintf("%s/banco/%d", helpers.UrlCrudNegocio, id), &banco, "El aliado no existe"); err != nil {
		return banco, err
	}

	if banco.Id == 0 {
		return banco, helpers.NuevoError(http.StatusNotFound, "El aliado no existe")
	}

	return banco, nil
}

// buscarAsesor trae el asesor y revisa que sea de ese banco.
func buscarAsesor(idBanco int, idAsesor int) (models.AsesorBancario, error) {

	var asesor models.AsesorBancario
	if err := helpers.ConsultarUno(fmt.Sprintf("%s/asesor_bancario/%d", helpers.UrlCrudNegocio, idAsesor), &asesor, "El asesor no existe"); err != nil {
		return asesor, err
	}

	if asesor.Id == 0 || asesor.IdBanco == nil || asesor.IdBanco.Id != idBanco {
		return asesor, helpers.NuevoError(http.StatusNotFound, "El asesor no existe en este aliado")
	}

	return asesor, nil
}

// validarAliado limpia los textos y revisa nombre, tipo, siglas y que el nombre no se repita.
func validarAliado(datos *models.DatosAliadoAdmin, id int) error {

	datos.Nombre = strings.TrimSpace(datos.Nombre)
	datos.Tipo = strings.ToLower(strings.TrimSpace(datos.Tipo))
	datos.Siglas = strings.ToUpper(strings.TrimSpace(datos.Siglas))
	datos.Color = strings.TrimSpace(datos.Color)
	datos.Descripcion = strings.TrimSpace(datos.Descripcion)
	datos.UrlLogo = strings.TrimSpace(datos.UrlLogo)
	datos.Ciudad = strings.TrimSpace(datos.Ciudad)
	datos.Contacto = strings.TrimSpace(datos.Contacto)
	datos.Telefono = strings.TrimSpace(datos.Telefono)
	datos.Email = strings.ToLower(strings.TrimSpace(datos.Email))
	datos.SitioWeb = strings.TrimSpace(datos.SitioWeb)

	largo := utf8.RuneCountInString(datos.Nombre)
	if largo < 2 || largo > 100 {
		return helpers.NuevoError(http.StatusBadRequest, "El nombre del aliado debe tener entre 2 y 100 letras")
	}

	if !tiposAliado[datos.Tipo] {
		return helpers.NuevoError(http.StatusBadRequest, "El tipo debe ser banco, fintech o comercio")
	}

	if datos.Siglas == "" {
		datos.Siglas = siglasAlianzas(datos.Nombre)
	}

	if utf8.RuneCountInString(datos.Siglas) > 5 {
		return helpers.NuevoError(http.StatusBadRequest, "Las siglas pueden tener maximo 5 letras")
	}

	if utf8.RuneCountInString(datos.Color) > 200 || utf8.RuneCountInString(datos.UrlLogo) > 500 {
		return helpers.NuevoError(http.StatusBadRequest, "El color o la URL del logo son muy largos")
	}

	if datos.Ciudad == "" || datos.Contacto == "" || datos.Telefono == "" || datos.Email == "" || datos.SitioWeb == "" {
		return helpers.NuevoError(400, "Completa la ciudad, el contacto, el teléfono, el correo y el sitio web del aliado")
	}
	if utf8.RuneCountInString(datos.Ciudad) > 100 || utf8.RuneCountInString(datos.Contacto) > 100 {
		return helpers.NuevoError(http.StatusBadRequest, "La ciudad y el contacto pueden tener maximo 100 letras")
	}

	if utf8.RuneCountInString(datos.Telefono) > 20 {
		return helpers.NuevoError(http.StatusBadRequest, "El telefono puede tener maximo 20 caracteres")
	}

	if correo, err := mail.ParseAddress(datos.Email); err != nil || correo.Address != datos.Email || utf8.RuneCountInString(datos.Email) > 150 {
		return helpers.NuevoError(http.StatusBadRequest, "El correo del aliado no es valido")
	}

	if datos.Comision == nil || *datos.Comision < 0 || *datos.Comision > 100 {
		return helpers.NuevoError(http.StatusBadRequest, "La comision debe estar entre 0 y 100")
	}

	sitio, err := url.Parse(datos.SitioWeb)
	if err != nil || (sitio.Scheme != "http" && sitio.Scheme != "https") || sitio.Hostname() == "" || utf8.RuneCountInString(datos.SitioWeb) > 300 {
		return helpers.NuevoError(http.StatusBadRequest, "El sitio web debe empezar por http:// o https://")
	}

	// El nombre es unico en la tabla
	var bancos []models.Banco
	helpers.ConsultarLista(helpers.UrlCrudNegocio+"/banco?limit=1000", &bancos)

	for _, banco := range bancos {
		if banco.Id != id && strings.EqualFold(banco.NombreBanco, datos.Nombre) {
			return helpers.NuevoError(http.StatusConflict, "Ya existe un aliado con ese nombre")
		}
	}

	return nil
}

// validarAsesor limpia los textos y revisa nombre, apellido y correo.
func validarAsesor(datos *models.DatosAsesorAdmin) error {

	datos.Nombre = strings.TrimSpace(datos.Nombre)
	datos.Apellido = strings.TrimSpace(datos.Apellido)
	datos.Email = strings.ToLower(strings.TrimSpace(datos.Email))
	datos.Telefono = strings.TrimSpace(datos.Telefono)
	datos.Especialidad = strings.TrimSpace(datos.Especialidad)

	if datos.Nombre == "" || datos.Apellido == "" {
		return helpers.NuevoError(http.StatusBadRequest, "El nombre y el apellido del asesor son obligatorios")
	}

	if utf8.RuneCountInString(datos.Nombre) > 100 || utf8.RuneCountInString(datos.Apellido) > 100 {
		return helpers.NuevoError(http.StatusBadRequest, "El nombre y el apellido pueden tener maximo 100 letras")
	}

	if !strings.Contains(datos.Email, "@") || utf8.RuneCountInString(datos.Email) > 150 {
		return helpers.NuevoError(http.StatusBadRequest, "El correo del asesor no es valido")
	}

	if utf8.RuneCountInString(datos.Telefono) > 20 || utf8.RuneCountInString(datos.Especialidad) > 100 {
		return helpers.NuevoError(http.StatusBadRequest, "El telefono o la especialidad son muy largos")
	}

	return nil
}

// pasarDatosAliado copia lo que llena el admin en el banco.
func pasarDatosAliado(banco *models.Banco, datos models.DatosAliadoAdmin) {
	banco.NombreBanco = datos.Nombre
	banco.TipoAliado = datos.Tipo
	banco.LogoTexto = datos.Siglas
	banco.LogoFondo = datos.Color
	banco.Descripcion = datos.Descripcion
	banco.UrlLogo = datos.UrlLogo
	banco.Ciudad = &datos.Ciudad
	banco.Contacto = &datos.Contacto
	banco.Telefono = &datos.Telefono
	banco.Email = &datos.Email
	banco.ComisionPorcentaje = datos.Comision
	banco.SitioWeb = &datos.SitioWeb
}

// pasarDatosAsesor copia lo que llena el admin en el asesor.
func pasarDatosAsesor(asesor *models.AsesorBancario, datos models.DatosAsesorAdmin) {
	asesor.Nombre = datos.Nombre
	asesor.Apellido = datos.Apellido
	asesor.Email = datos.Email
	asesor.Telefono = datos.Telefono
	asesor.Especialidad = datos.Especialidad
}

// estadoAliado: la tabla guarda tambien el estado en texto.
func estadoAliado(activo bool) string {
	if activo {
		return "activo"
	}
	return "inactivo"
}

// siglasAlianzas arma las siglas con la primera letra de las dos primeras palabras ("Banco Andino" -> "BA").
func siglasAlianzas(nombre string) string {
	siglas := ""
	for _, palabra := range strings.Fields(nombre) {
		letra, _ := utf8.DecodeRuneInString(palabra)
		siglas += strings.ToUpper(string(letra))
		if utf8.RuneCountInString(siglas) == 2 {
			break
		}
	}
	return siglas
}
