// @APIVersion 1.0.0
// @Title FinanceUp - API MID
// @Description Une la informacion de los 5 CRUD de FinanceUp
// @License Apache 2.0
// @LicenseUrl http://www.apache.org/licenses/LICENSE-2.0.html
package routers

import (
	"api_mid_financeup/controllers"
	"api_mid_financeup/controllers/finanzas"

	beego "github.com/beego/beego/v2/server/web"
)

func init() {
	// General (para probar que los CRUD esten encendidos)
	beego.Router("/v1/estado", &controllers.GeneralController{}, "get:Estado")
	beego.Router("/v1/dashboard/:id", &controllers.GeneralController{}, "get:GetDashboard")

	// Usuarios (crud_auth)
	beego.Router("/v1/registro", &controllers.AuthController{}, "post:PostRegistro")
	beego.Router("/v1/registro/verificar", &controllers.AuthController{}, "post:PostVerificarRegistro")
	beego.Router("/v1/registro/reenviar", &controllers.AuthController{}, "post:PostReenviarRegistro")
	beego.Router("/v1/login", &controllers.AuthController{}, "post:PostLogin")
	beego.Router("/v1/login/verificar", &controllers.AuthController{}, "post:PostVerificarCodigo")
	beego.Router("/v1/login/reenviar", &controllers.AuthController{}, "post:PostReenviarCodigo")
	beego.Router("/v1/logout", &controllers.AuthController{}, "post:PostLogout")
<<<<<<< HEAD
<<<<<<< HEAD
	beego.Router("/v1/login/social", &controllers.AuthController{}, "post:PostLoginSocial")
	beego.Router("/v1/recuperar-contrasena", &controllers.AuthController{}, "post:PostRecuperarContrasena;put:PutRestablecerContrasena")
	beego.Router("/v1/perfil/:id", &controllers.AuthController{}, "get:GetPerfil")
	beego.Router("/v1/perfil/:id/contrasena", &controllers.AuthController{}, "put:PutCambiarContrasena")
	beego.Router("/v1/admin/usuarios", &controllers.AuthController{}, "get:GetAdminUsuarios")
	beego.Router("/v1/admin/usuarios/:id/rol", &controllers.AuthController{}, "put:PutRolUsuario")
	beego.Router("/v1/admin/usuarios/:id/estado", &controllers.AuthController{}, "put:PutEstadoUsuario")
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	beego.Router("/v1/logout/todas", &controllers.AuthController{}, "post:PostLogoutTodas")
	beego.Router("/v1/login/social", &controllers.AuthController{}, "post:PostLoginSocial")
	beego.Router("/v1/recuperar-contrasena", &controllers.AuthController{}, "post:PostRecuperarContrasena;put:PutRestablecerContrasena")
	beego.Router("/v1/perfil/:id", &controllers.AuthController{}, "get:GetPerfil;put:PutPerfil")
	beego.Router("/v1/perfil/:id/contrasena", &controllers.AuthController{}, "put:PutCambiarContrasena")
	beego.Router("/v1/perfil/:id/politica", &controllers.AuthController{}, "put:PutAceptarPolitica")
	beego.Router("/v1/politica/vigente", &controllers.AuthController{}, "get:GetPoliticaVigente")
	beego.Router("/v1/admin/usuarios", &controllers.AuthController{}, "get:GetAdminUsuarios;post:PostAdminUsuario")
	beego.Router("/v1/admin/usuarios/:id", &controllers.AuthController{}, "put:PutAdminUsuario")
	beego.Router("/v1/admin/usuarios/:id/rol", &controllers.AuthController{}, "put:PutRolUsuario")
	beego.Router("/v1/admin/usuarios/:id/estado", &controllers.AuthController{}, "put:PutEstadoUsuario")
	beego.Router("/v1/admin/permisos", &controllers.AuthController{}, "get:GetPermisosAdmin")
	beego.Router("/v1/admin/roles", &controllers.AuthController{}, "get:GetRolesAdmin;post:PostRolAdmin")
	beego.Router("/v1/admin/roles/:id", &controllers.AuthController{}, "put:PutRolAdmin;delete:DeleteRolAdmin")
	beego.Router("/v1/admin/roles/:id/permisos", &controllers.AuthController{}, "put:PutPermisosRolAdmin")
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

	// Educacion (crud_educacion)
	beego.Router("/v1/cursos", &controllers.EducacionController{}, "get:GetCursos")
	beego.Router("/v1/cursos/:id", &controllers.EducacionController{}, "get:GetCurso")
	beego.Router("/v1/cursos/:id/reiniciar", &controllers.EducacionController{}, "post:PostReiniciarCurso")
	beego.Router("/v1/clase/:id", &controllers.EducacionController{}, "get:GetClase")
	beego.Router("/v1/clase/:id/completar", &controllers.EducacionController{}, "post:PostCompletarLeccion")
	beego.Router("/v1/progreso-educativo/:id", &controllers.EducacionController{}, "get:GetProgresoEducativo")
	beego.Router("/v1/certificado", &controllers.EducacionController{}, "post:PostCertificado")
<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	beego.Router("/v1/admin/detalles-curso/:id", &controllers.EducacionController{}, "put:PutDetalleAdmin;delete:DeleteDetalleAdmin")
	beego.Router("/v1/admin/lecciones/:id", &controllers.EducacionController{}, "put:PutLeccionAdmin;delete:DeleteLeccionAdmin")
	beego.Router("/v1/admin/cursos/:id/detalles", &controllers.EducacionController{}, "get:GetDetallesAdmin;post:PostDetalleAdmin")
	beego.Router("/v1/admin/cursos/:id/lecciones", &controllers.EducacionController{}, "get:GetLeccionesAdmin;post:PostLeccionAdmin")
	beego.Router("/v1/admin/instructores", &controllers.EducacionController{}, "get:GetInstructoresAdmin;post:PostInstructorAdmin")
	beego.Router("/v1/admin/cursos", &controllers.EducacionController{}, "post:PostCursoAdmin")
	beego.Router("/v1/admin/cursos/retirados", &controllers.EducacionController{}, "get:GetCursosRetirados")
	beego.Router("/v1/admin/cursos/:id/reactivar", &controllers.EducacionController{}, "put:PutCursoReactivar")
	beego.Router("/v1/admin/cursos/:id", &controllers.EducacionController{}, "put:PutCursoAdmin;delete:DeleteCursoAdmin")
	beego.Router("/v1/admin/instructores/:id", &controllers.EducacionController{}, "put:PutInstructorAdmin;delete:DeleteInstructorAdmin")
	beego.Router("/v1/admin/escuelas", &controllers.EducacionController{}, "get:GetEscuelasAdmin;post:PostEscuelaAdmin")
	beego.Router("/v1/admin/escuelas/:id", &controllers.EducacionController{}, "put:PutEscuelaAdmin;delete:DeleteEscuelaAdmin")
	beego.Router("/v1/clase/:id/quiz", &controllers.EducacionController{}, "get:GetQuiz")
	beego.Router("/v1/clase/:id/quiz/responder", &controllers.EducacionController{}, "post:PostResponderQuiz")
	beego.Router("/v1/admin/lecciones/:id/preguntas", &controllers.EducacionController{}, "get:GetPreguntasAdmin;post:PostPreguntaAdmin")
	beego.Router("/v1/admin/preguntas/:id", &controllers.EducacionController{}, "put:PutPreguntaAdmin;delete:DeletePreguntaAdmin")
	beego.Router("/v1/textos/educacion", &controllers.EducacionController{}, "get:GetTextosEducacion")
	beego.Router("/v1/admin/textos/educacion", &controllers.EducacionController{}, "get:GetTextosEducacionAdmin")
	beego.Router("/v1/admin/textos/educacion/:clave", &controllers.EducacionController{}, "get:GetTextoEducacionAdmin;put:PutTextoEducacionAdmin")
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

	// Alianzas (crud_negocio)
	beego.Router("/v1/ofertas", &controllers.NegocioController{}, "get:GetOfertas")
	beego.Router("/v1/ofertas/:id", &controllers.NegocioController{}, "get:GetOferta")
	beego.Router("/v1/solicitud-credito", &controllers.NegocioController{}, "post:PostSolicitudCredito")
	beego.Router("/v1/solicitud-credito/usuario/:id", &controllers.NegocioController{}, "get:GetSolicitudesUsuario")
<<<<<<< HEAD
<<<<<<< HEAD

	// PQR (crud_soporte)
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	beego.Router("/v1/admin/aliados", &controllers.NegocioController{}, "get:GetAliadosAdmin;post:PostAliadoAdmin")
	beego.Router("/v1/admin/aliados/:id", &controllers.NegocioController{}, "put:PutAliadoAdmin;delete:DeleteAliadoAdmin")
	beego.Router("/v1/admin/aliados/:id/asesores", &controllers.NegocioController{}, "get:GetAsesoresAdmin;post:PostAsesorAdmin")
	beego.Router("/v1/admin/aliados/:id/asesores/:fila", &controllers.NegocioController{}, "put:PutAsesorAdmin;delete:DeleteAsesorAdmin")
	beego.Router("/v1/admin/ofertas", &controllers.NegocioController{}, "post:PostOfertaAdmin")
	beego.Router("/v1/admin/ofertas/retirados", &controllers.NegocioController{}, "get:GetOfertasRetiradas")
	beego.Router("/v1/admin/ofertas/:id/reactivar", &controllers.NegocioController{}, "put:PutOfertaReactivar")
	beego.Router("/v1/admin/ofertas/:id", &controllers.NegocioController{}, "put:PutOfertaAdmin;delete:DeleteOfertaAdmin")
	beego.Router("/v1/admin/ofertas/:id/:recurso", &controllers.NegocioController{}, "get:GetFilasFichaAdmin;post:PostFilaFichaAdmin")
	beego.Router("/v1/admin/ofertas/:id/:recurso/:fila", &controllers.NegocioController{}, "put:PutFilaFichaAdmin;delete:DeleteFilaFichaAdmin")
	beego.Router("/v1/textos/alianzas", &controllers.NegocioController{}, "get:GetTextosAlianzas")
	beego.Router("/v1/admin/textos/alianzas", &controllers.NegocioController{}, "get:GetTextosAlianzasAdmin")
	beego.Router("/v1/admin/textos/alianzas/:clave", &controllers.NegocioController{}, "get:GetTextoAlianzasAdmin;put:PutTextoAlianzasAdmin")
	beego.Router("/v1/admin/solicitudes-credito", &controllers.NegocioController{}, "get:GetSolicitudesAdmin")
	beego.Router("/v1/admin/solicitudes-credito/:id", &controllers.NegocioController{}, "put:PutEstadoSolicitud")

	// PQR (crud_soporte)
	beego.Router("/v1/preguntas-frecuentes", &controllers.SoporteController{}, "get:GetPreguntasFrecuentes")
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	beego.Router("/v1/pqr", &controllers.SoporteController{}, "post:PostPqr")
	beego.Router("/v1/pqr/usuario/:id", &controllers.SoporteController{}, "get:GetPqrUsuario")
	beego.Router("/v1/pqr/radicado/:radicado", &controllers.SoporteController{}, "get:GetPqr")
	beego.Router("/v1/pqr/adjunto/:id", &controllers.SoporteController{}, "get:GetAdjuntoPqr")
	beego.Router("/v1/pqr/:id/respuesta", &controllers.SoporteController{}, "post:PostRespuestaPqr")
<<<<<<< HEAD
<<<<<<< HEAD
	beego.Router("/v1/admin/pqr", &controllers.SoporteController{}, "get:GetPqrAdmin")

	// Finanzas (crud_finanzas) - controladores en controllers/finanzas/
	// Crear, editar o borrar movimientos, metas e inversiones, y la lista
	// de categorias, la pagina los hace directo en crud_finanzas (8082).
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	beego.Router("/v1/admin/pqr/:id/respuesta", &controllers.SoporteController{}, "post:PostRespuestaPqrAdmin")
	beego.Router("/v1/admin/pqr", &controllers.SoporteController{}, "get:GetPqrAdmin")
	beego.Router("/v1/admin/actividad", &controllers.SoporteController{}, "get:GetActividadAdmin")
	beego.Router("/v1/admin/pqr/:id", &controllers.SoporteController{}, "delete:DeletePqrAdmin")

	// Finanzas (crud_finanzas) - controladores en controllers/finanzas/
	// Crear, editar y borrar tambien pasa por el MID (la guia decia ir
	// directo al CRUD): asi se validan los datos y el dueno sale del token.
	// La lista de categorias si la pide la pagina directo a crud_finanzas (8082).
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	beego.Router("/v1/resumen-financiero/:id", &finanzas.FinanzasController{}, "get:GetResumenFinanciero")
	beego.Router("/v1/movimientos/usuario/:id", &finanzas.FinanzasController{}, "get:GetMovimientos")
	beego.Router("/v1/movimientos/usuario/:id/exportar", &finanzas.FinanzasController{}, "get:GetExportarMovimientos")
	beego.Router("/v1/movimientos/importar", &finanzas.FinanzasController{}, "post:PostImportarMovimientos")
<<<<<<< HEAD
<<<<<<< HEAD
	beego.Router("/v1/metas/usuario/:id", &finanzas.FinanzasController{}, "get:GetMetas")
	beego.Router("/v1/metas/:id/abono", &finanzas.FinanzasController{}, "put:PutAbonoMeta")
	beego.Router("/v1/inversiones/usuario/:id", &finanzas.FinanzasController{}, "get:GetInversiones")
	beego.Router("/v1/inversiones/usuario/:id/exportar", &finanzas.FinanzasController{}, "get:GetExportarInversiones")
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	beego.Router("/v1/movimientos", &finanzas.FinanzasController{}, "post:PostMovimiento")
	beego.Router("/v1/movimientos/:id", &finanzas.FinanzasController{}, "put:PutMovimiento;delete:DeleteMovimiento")
	beego.Router("/v1/metas/usuario/:id", &finanzas.FinanzasController{}, "get:GetMetas")
	beego.Router("/v1/metas", &finanzas.FinanzasController{}, "post:PostMeta")
	beego.Router("/v1/metas/:id", &finanzas.FinanzasController{}, "put:PutMeta;delete:DeleteMeta")
	beego.Router("/v1/metas/:id/abono", &finanzas.FinanzasController{}, "put:PutAbonoMeta")
	beego.Router("/v1/inversiones/usuario/:id", &finanzas.FinanzasController{}, "get:GetInversiones")
	beego.Router("/v1/inversiones/usuario/:id/exportar", &finanzas.FinanzasController{}, "get:GetExportarInversiones")
	beego.Router("/v1/inversiones", &finanzas.FinanzasController{}, "post:PostInversion")
	beego.Router("/v1/inversiones/:id", &finanzas.FinanzasController{}, "put:PutInversion;delete:DeleteInversion")
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	beego.Router("/v1/admin/finanzas", &finanzas.FinanzasController{}, "get:GetAdminFinanzas")
	beego.Router("/v1/admin/libro-mayor", &finanzas.FinanzasController{}, "get:GetAdminLibroMayor")
}
