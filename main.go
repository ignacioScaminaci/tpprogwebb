package main

import (
	//importa paquete para las impresiones por consola
	"fmt"
	//Importo paquete con el que se manejan los servidores http
	"net/http"
)

func main() {
	//Guardo en una variable la ruta al directorio que tiene los archivos estaticos
	staticDir := "./static"

	//Creo un manejador(handler) de servidor de archivos:

	//http.Dir conbierte la ruta del directorio en un sistema de archivos HTTP
	//http.FileServer crea un manejador que sirve archivos desde ese sistema de archivos HTTP
	//Automaticamente sirve index.html para directorios
	fileServer := http.FileServer(http.Dir(staticDir))
	//Registramos el manejador para que atienda todas las peticiones "/"
	//Usamos http.Handle porque fileServer es un http.Handler
	http.Handle("/", fileServer)

	//Definimos en que puerto escucha el servidor
	port := ":8080"
	fmt.Printf("Servidor escuchando en http://localhost%s\n", port)
	//Agregamos un mensaje de que hay un manejador de archivos
	fmt.Printf("Sirviendo archivos desde: %s\n", staticDir)

	err := http.ListenAndServe(port, nil)
	if err != nil {
		fmt.Printf("Error al iniciar el servidor: %s\n", err)
	}
}
