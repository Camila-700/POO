
package main

import "net/http"

// Función para la ruta raíz
func inicio(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/plain; charset=utf-8")
    w.Write([]byte("Hola, mundo desde Go!"))
}

// Función para la ruta de despedida
func despedida(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/plain; charset=utf-8")
    w.Write([]byte("Cierre de sesión exitoso. ¡Hasta pronto!"))
}

func main() {
    // Registro de las rutas
    http.HandleFunc("/", inicio)
    http.HandleFunc("/bye", despedida)

    // Iniciar el servidor en el puerto 8080
    http.ListenAndServe(":8080", nil)
}
    