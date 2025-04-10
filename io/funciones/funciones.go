package funciones

// import (
// 	"bufio"
// 	"bytes"
// 	"encoding/json"
// 	"fmt"
// 	"log"
// 	"net/http"
// 	"os"

// 	"github.com/sisoputnfrba/tp-golang/utils/globals"
// )

// /*============Leer el nombre para la Interfaz desde consola============*/
// func LeerNombreInterfaz() string {
// 	reader := bufio.NewReader(os.Stdin)
// 	for {
// 		fmt.Print("Esperando nombre de Interfaz ")
// 		nombre, _ := reader.ReadString('\n')
// 		nombre = nombre[:len(nombre)-1] // Elimina el salto de línea

// 		// Valida [nombre]
// 		// len(nombre) > 2 porque [] no es válido
// 		if len(nombre) > 2 && nombre[0] == '[' && nombre[len(nombre)-1] == ']' {
// 			// Devuelve el nombre desde el segundo hasta el anteúltimo carácter
// 			return nombre[1 : len(nombre)-1]
// 		}
// 		log.Println("El nombre debe estar en el formato [nombre_interfaz]") // Log?
// 	}
// }

// /*============Enviar la información de IO a Kernel============*/
// func EnviarInfoIO(io_info globals.IO) {
// 	body, err := json.Marshal(io_info) // Convierte io_info a formato JSON
// 	if err != nil {
// 		log.Printf("Error codificando información de IO: %s", err.Error())
// 		return
// 	}

// 	url := fmt.Sprintf("http://%s:%d/io", io_info.IpKernel, io_info.PortKernel) // creación de url
// 	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))      // solicitud POST a Kernel
// 	if err != nil {
// 		log.Printf("Error enviando información de IO a Kernel. Ip: %s, Puerto: %d", io_info.IpKernel, io_info.PortKernel)
// 		return
// 	}

// 	log.Printf("Respuesta de Kernel: %s", resp.Status)

// }

// /*============Generar y enviar la información de IO a Kernel============*/
// func GenerarYEnviarInfoIO() {
// 	// Leer el nombre de la Interfaz
// 	nombre_interfaz := LeerNombreInterfaz()

// 	io_info := globals.IO{
// 		IpKernel:   "127.0.0.1",
// 		PortKernel: 8001,
// 		PortIO:     8003,
// 		LogLevel:   "INFO",
// 		NombreIO:   nombre_interfaz,
// 	} // Creo que va otra estructura con nombre, puerto, ip y no toda junta

// 	EnviarInfoIO(io_info)
// }

// /*Manejar errores en ingreso de nombre de interfaz*/
