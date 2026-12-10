// GUÍA: todos los mensajes de error de finanzas. Para cambiar un mensaje, cámbialo aquí.

package finanzas

import (
	"net/http"

	"api_mid_financeup/helpers"
)

// ============================================================
// ERRORES DE FINANZAS
// Todos los mensajes de error del modulo estan aqui, en un solo
// lugar. Si un mensaje cambia, se cambia solo en este archivo.
//
// Cada error trae el codigo HTTP que recibe la pagina:
//   400 = la pagina mando algo mal (falta un dato o esta mal escrito)
//   404 = lo que se pide no existe (o fue borrado)
//   502 = un CRUD esta apagado o no respondio
//         (ese lo arma helpers/crud.go, no esta en esta lista)
// ============================================================

// LimiteFilasExcel es el maximo de filas que se aceptan en una importacion.
const LimiteFilasExcel = 1000

// Usuario
var (
	errIdUsuario = helpers.NuevoError(http.StatusBadRequest, "El id del usuario es obligatorio y debe ser mayor a 0")
)

// mensajeUsuarioNoExiste se usa con helpers.ConsultarUno, que arma el 404.
const mensajeUsuarioNoExiste = "El usuario no existe"

// Filtros del libro mayor y de la exportacion
var (
	errTipoFiltro  = helpers.NuevoError(http.StatusBadRequest, "El tipo debe ser todos, ingreso o gasto")
	errFechaFiltro = helpers.NuevoError(http.StatusBadRequest, "Las fechas deben tener el formato AAAA-MM-DD")
	errRangoFechas = helpers.NuevoError(http.StatusBadRequest, "La fecha 'desde' no puede ser mayor que la fecha 'hasta'")
)

// errCategoriaNoExiste: el filtro pide una categoria que no esta en la base.
func errCategoriaNoExiste(nombre string) error {
	return helpers.NuevoError(http.StatusBadRequest, "La categoria \""+nombre+"\" no existe")
}

// Importar Excel (cada fila mala se reporta con uno de estos motivos)
var (
	errModoImportar    = helpers.NuevoError(http.StatusBadRequest, "El modo debe ser validar o confirmar")
	errSinMovimientos  = helpers.NuevoError(http.StatusBadRequest, "No llego ningun movimiento")
	errDemasiadasFilas = helpers.NuevoError(http.StatusBadRequest, "El archivo tiene demasiadas filas (maximo 1000)")
	errFechaFila       = helpers.NuevoError(http.StatusBadRequest, "La fecha debe ser AAAA-MM-DD")
	errConceptoOValor  = helpers.NuevoError(http.StatusBadRequest, "Falta el concepto o el valor")
	errConceptoLargo   = helpers.NuevoError(http.StatusBadRequest, "El concepto no puede tener mas de 120 caracteres")
	errMetodoPagoLargo = helpers.NuevoError(http.StatusBadRequest, "El metodo de pago no puede tener mas de 50 caracteres")
	errTipoMovimiento  = helpers.NuevoError(http.StatusBadRequest, "El tipo debe ser ingreso o gasto")
)

// errNoSeImporto: el CRUD fallo a la mitad y se deshizo la importacion.
func errNoSeImporto(concepto string) error {
	return helpers.NuevoError(http.StatusBadGateway, "No se pudo guardar \""+concepto+"\", no se importo ninguna fila")
}

// Metas
var (
<<<<<<< HEAD
<<<<<<< HEAD
	errIdMeta      = helpers.NuevoError(http.StatusBadRequest, "El id de la meta debe ser mayor a 0")
	errValorAbono  = helpers.NuevoError(http.StatusBadRequest, "El valor del abono debe ser mayor a 0")
	errMetaBorrada = helpers.NuevoError(http.StatusNotFound, mensajeMetaNoExiste)
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	errIdMeta     = helpers.NuevoError(http.StatusBadRequest, "El id de la meta debe ser mayor a 0")
	errValorAbono = helpers.NuevoError(http.StatusBadRequest, "El valor del abono debe ser mayor a 0")
)

// Datos de una meta nueva o editada
var (
	errNombreMeta   = helpers.NuevoError(http.StatusBadRequest, "El nombre de la meta es obligatorio (maximo 120 caracteres)")
	errObjetivoMeta = helpers.NuevoError(http.StatusBadRequest, "El objetivo de la meta debe ser mayor a 0")
	errActualMeta   = helpers.NuevoError(http.StatusBadRequest, "Lo ahorrado no puede ser negativo")
	errIconoOColor  = helpers.NuevoError(http.StatusBadRequest, "El icono (maximo 50 caracteres) o el color (maximo 20) es muy largo")
	errFechaLimite  = helpers.NuevoError(http.StatusBadRequest, "La fecha limite debe ser AAAA-MM-DD")
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
)

// mensajeMetaNoExiste se usa con helpers.ConsultarUno, que arma el 404.
const mensajeMetaNoExiste = "La meta no existe"

<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// Datos de una inversion nueva o editada
var (
	errNombreInversion = helpers.NuevoError(http.StatusBadRequest, "El nombre de la inversion es obligatorio (maximo 120 caracteres)")
	errMontoInversion  = helpers.NuevoError(http.StatusBadRequest, "El monto de la inversion debe ser mayor a 0")
	errDuracionLarga   = helpers.NuevoError(http.StatusBadRequest, "La duracion no puede tener mas de 30 caracteres")
	errRiesgo          = helpers.NuevoError(http.StatusBadRequest, "El riesgo debe ser Bajo, Medio o Alto")
)

// Editar o borrar un registro (movimiento, meta o inversion)
var errIdRegistro = helpers.NuevoError(http.StatusBadRequest, "El id debe ser mayor a 0")

const (
	mensajeMovimientoNoExiste = "El movimiento no existe"
	mensajeInversionNoExiste  = "La inversion no existe"
)

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// Avisos: no detienen la respuesta, solo le cuentan a la pagina que
// una parte no se pudo cargar (por ejemplo, la grafica de inversiones).
const avisoGraficaInversiones = "No se pudo cargar el historial de algunas inversiones; la grafica puede estar incompleta"
