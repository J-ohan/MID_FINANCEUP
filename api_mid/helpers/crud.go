// GUÍA: HELPER: llama a los CRUD por HTTP (ConsultarUno, ConsultarLista, Crear, Actualizar, Borrar).

package helpers

import (
	"bytes"
	"encoding/json"
	"io"
<<<<<<< HEAD
<<<<<<< HEAD
=======
	"log"
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
	"log"
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	"net/http"
)

// Funciones para hablar con los CRUD.
// Todas hacen lo mismo que el ejemplo: llamar por HTTP,
// leer la respuesta y convertir el JSON a una estructura.

// ConsultarUno trae UN registro (GET /v1/tabla/5).
// Si el CRUD no responde: error 502.
// Si el registro no existe (el CRUD responde un texto): error 404 con mensajeNoExiste.
func ConsultarUno(url string, destino interface{}, mensajeNoExiste string) error {

	response, err := http.Get(url)

	if err != nil {
		return NuevoError(http.StatusBadGateway, "No fue posible comunicarse con un CRUD: "+url)
	}

	defer response.Body.Close()

	body, _ := io.ReadAll(response.Body)

	if err := json.Unmarshal(body, destino); err != nil {
		return NuevoError(http.StatusNotFound, mensajeNoExiste)
	}

	return nil
}

// ConsultarLista trae una LISTA (GET /v1/tabla?query=...).
// Si el CRUD no responde: error 502.
// Si no hay datos, la lista queda vacia (no es error)

func ConsultarLista(url string, destino interface{}) error {

	response, err := http.Get(url)

	if err != nil {
		return NuevoError(http.StatusBadGateway, "No fue posible comunicarse con un CRUD: "+url)
	}

	defer response.Body.Close()

	body, _ := io.ReadAll(response.Body)

	// Si el CRUD manda null o un texto de error, la lista queda vacia
	json.Unmarshal(body, destino)

	return nil
}

// Crear guarda un registro nuevo (POST /v1/tabla).
// El CRUD responde 201 y el registro creado (con su Id), que
// se guarda en "respuesta". Si no se necesita, se pasa nil

func Crear(url string, datos interface{}, respuesta interface{}) error {

	jsonDatos, _ := json.Marshal(datos)

	response, err := http.Post(url, "application/json", bytes.NewBuffer(jsonDatos))

	if err != nil {
		return NuevoError(http.StatusBadGateway, "No fue posible comunicarse con un CRUD: "+url)
	}

	defer response.Body.Close()

	body, _ := io.ReadAll(response.Body)

	if response.StatusCode != http.StatusCreated {
<<<<<<< HEAD
<<<<<<< HEAD
		return NuevoError(http.StatusBadRequest, "No se pudo guardar: "+string(body))
=======
		// El detalle del CRUD queda en la consola del MID, no se le muestra al usuario
		log.Println("CRUD no guardo", url, string(body))
		return NuevoError(http.StatusBadRequest, "No se pudo guardar el registro")
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
		// El detalle del CRUD queda en la consola del MID, no se le muestra al usuario
		log.Println("CRUD no guardo", url, string(body))
		return NuevoError(http.StatusBadRequest, "No se pudo guardar el registro")
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	}

	if respuesta != nil {
		json.Unmarshal(body, respuesta)
	}

	return nil
}

// Actualizar reemplaza un registro (PUT /v1/tabla/5).
// OJO: el PUT del CRUD reemplaza TODO el registro, por eso
// siempre se manda el registro completo.
<<<<<<< HEAD
<<<<<<< HEAD
=======
// El CRUD siempre responde 200: si guardo manda "OK" y si no, el texto del error.
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
// El CRUD siempre responde 200: si guardo manda "OK" y si no, el texto del error.
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
func Actualizar(url string, datos interface{}) error {

	jsonDatos, _ := json.Marshal(datos)

	// Go no tiene http.Put, se arma la peticion a mano
	peticion, _ := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(jsonDatos))
	peticion.Header.Set("Content-Type", "application/json")

	response, err := http.DefaultClient.Do(peticion)

	if err != nil {
		return NuevoError(http.StatusBadGateway, "No fue posible comunicarse con un CRUD: "+url)
	}

<<<<<<< HEAD
<<<<<<< HEAD
	response.Body.Close()
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	defer response.Body.Close()

	body, _ := io.ReadAll(response.Body)

	var texto string
	json.Unmarshal(body, &texto)

	if texto != "OK" {
		log.Println("CRUD no actualizo", url, string(body))
		return NuevoError(http.StatusBadRequest, "No se pudo actualizar el registro")
	}
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

	return nil
}

// Borrar elimina un registro de verdad (DELETE /v1/tabla/5).
// Solo se usa para deshacer algo que quedo a medias (por ejemplo,
// un registro de usuario que fallo al guardar la contrasena).
func Borrar(url string) error {

	peticion, _ := http.NewRequest(http.MethodDelete, url, nil)

	response, err := http.DefaultClient.Do(peticion)

	if err != nil {
		return NuevoError(http.StatusBadGateway, "No fue posible comunicarse con un CRUD: "+url)
	}

	response.Body.Close()

	return nil
}
<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

// El CRUD educativo devuelve null si la consulta no tiene filas y un texto si falla.
func ConsultarListaEducacion(url string, destino interface{}) error {
	respuesta, err := http.Get(url)
	if err != nil {
		return NuevoError(http.StatusBadGateway, "El CRUD de educación no responde")
	}
	defer respuesta.Body.Close()
	if respuesta.StatusCode != 200 || json.NewDecoder(respuesta.Body).Decode(destino) != nil {
		return NuevoError(http.StatusBadGateway, "No se pudo consultar el CRUD de educación")
	}
	return nil
}
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
