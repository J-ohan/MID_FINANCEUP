package services

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

const maxAdjuntoPqr = 5 * 1024 * 1024

// GuardarAdjuntoPqr valida el contenido real y guarda el archivo fuera del directorio público.
func GuardarAdjuntoPqr(origen io.Reader, nombre string) (models.ArchivoAdjunto, error) {
	ext := strings.ToLower(filepath.Ext(nombre))
	contenido, err := io.ReadAll(io.LimitReader(origen, maxAdjuntoPqr+1))
	if err != nil {
		return models.ArchivoAdjunto{}, helpers.NuevoError(http.StatusBadRequest, "No se pudo leer el archivo adjunto")
	}
	if len(contenido) == 0 || len(contenido) > maxAdjuntoPqr {
		return models.ArchivoAdjunto{}, helpers.NuevoError(http.StatusBadRequest, "El archivo debe pesar entre 1 byte y 5 MB")
	}
	tipo := http.DetectContentType(contenido)
	permitido := (ext == ".pdf" && tipo == "application/pdf") ||
		((ext == ".jpg" || ext == ".jpeg") && tipo == "image/jpeg") ||
		(ext == ".png" && tipo == "image/png")
	if !permitido {
		return models.ArchivoAdjunto{}, helpers.NuevoError(http.StatusBadRequest, "Solo se permiten archivos PDF, JPG o PNG válidos")
	}

	var aleatorio [16]byte
	if _, err := rand.Read(aleatorio[:]); err != nil {
		return models.ArchivoAdjunto{}, helpers.NuevoError(http.StatusInternalServerError, "No se pudo guardar el archivo adjunto")
	}
	ruta := hex.EncodeToString(aleatorio[:]) + ext
	directorio := directorioAdjuntosPqr()
	if err := os.MkdirAll(directorio, 0700); err != nil {
		return models.ArchivoAdjunto{}, helpers.NuevoError(http.StatusInternalServerError, "No se pudo preparar el almacenamiento de archivos")
	}
	if err := os.WriteFile(filepath.Join(directorio, ruta), contenido, 0600); err != nil {
		return models.ArchivoAdjunto{}, helpers.NuevoError(http.StatusInternalServerError, "No se pudo guardar el archivo adjunto")
	}
	nombreSeguro := filepath.Base(strings.ReplaceAll(nombre, "\\", "/"))
	return models.ArchivoAdjunto{NombreArchivo: nombreSeguro, RutaArchivo: ruta, TipoMime: tipo, TamanoBytes: len(contenido)}, nil
}

func directorioAdjuntosPqr() string {
	if directorio := os.Getenv("PQR_ADJUNTOS_DIR"); directorio != "" {
		return directorio
	}
	return filepath.Join("storage", "pqr_adjuntos")
}

func BorrarAdjuntoPqr(nombre string) {
	if nombre == "" || filepath.Base(nombre) != nombre {
		return
	}
	_ = os.Remove(filepath.Join(directorioAdjuntosPqr(), nombre))
}

func RutaCompletaAdjuntoPqr(nombre string) (string, error) {
	if nombre == "" || filepath.Base(nombre) != nombre {
		return "", helpers.NuevoError(http.StatusNotFound, "No se encontró el archivo adjunto")
	}
	return filepath.Abs(filepath.Join(directorioAdjuntosPqr(), nombre))
}

// ObtenerAdjuntoPqr comprueba la propiedad de la PQR antes de revelar el archivo.
func ObtenerAdjuntoPqr(idAdjunto, idUsuario int) (models.Adjunto, error) {
	var adjunto models.Adjunto
	if idAdjunto <= 0 {
		return adjunto, helpers.NuevoError(http.StatusNotFound, "No se encontró el archivo adjunto")
	}
	if err := helpers.ConsultarUno(helpers.UrlCrudSoporte+"/adjunto/"+strconv.Itoa(idAdjunto), &adjunto, "No se encontró el archivo adjunto"); err != nil {
		return adjunto, err
	}
	if !adjunto.Activo || adjunto.IdPqr == nil || adjunto.IdPqr.Id <= 0 {
		return adjunto, helpers.NuevoError(http.StatusNotFound, "No se encontró el archivo adjunto")
	}
	var pqr models.Pqr
	if err := helpers.ConsultarUno(helpers.UrlCrudSoporte+"/pqr/"+strconv.Itoa(adjunto.IdPqr.Id), &pqr, "No se encontró la PQR"); err != nil {
		return adjunto, err
	}
	if !pqr.Activo || (idUsuario > 0 && pqr.IdUsuario != idUsuario) {
		return adjunto, helpers.NuevoError(http.StatusNotFound, "No se encontró el archivo adjunto")
	}
	return adjunto, nil
}
