package globals

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
)

type Kernel struct {
	IpMemory           string `json:"ip_memory"`
	PortMemory         int    `json:"port_memory"`
	PortKernel         int    `json:"port_kernel"`
	SchedulerAlgorithm string `json:"scheduler_algorithm"`
	SuspensionTime     int    `json:"suspension_time"`
	LogLevel           string `json:"log_level"`
}

type IO struct {
	IpKernel   string `json:"ip_kernel"`
	PortKernel int    `json:"port_kernel"`
	PortIO     int    `json:"port_io"`
	LogLevel   string `json:"log_level"`
	NombreIO   string `json:"nombre_io"` // Agrego NombreIO
}

type CPU struct {
	Port_CPU         int    `json:"port_cpu"`
	IpMemory         string `json:"ip_memory"`
	PortMemory       int    `json:"port_memory"`
	IpKernel         string `json:"ip_kernel"`
	PortKernel       int    `json:"port_kernel"`
	TlbEntries       int    `json:"tlb_entries"`
	TlbReplacement   string `json:"tlb_replacement"`
	CacheEntries     int    `json:"cache_entries"`
	CacheReplacement string `json:"cache_replacement"`
	CacheDelay       int    `json:"cache_delay"`
	LogLevel         string `json:"log_level"`
}

type Memory struct {
	PortMemory     int    `json:"port_memory"`
	MemorySize     int    `json:"memory_size"`
	PageSize       int    `json:"page_size"`
	EntriesPerPage int    `json:"entries_per_page"`
	NumberOfLevels int    `json:"number_of_levels"`
	MemoryDelay    int    `json:"memory_delay"`
	SwapfilePath   string `json:"swapfile_path"`
	SwapDelay      int    `json:"swap_delay"`
	LogLevel       string `json:"log_level"`
	DumpPath       string `json:"dump_path"`
}

type Message struct {
	Mensaje string `json:"mensaje"`
}

/*============Configs.json============*/
func DecoderConfig(filePath string, configJson interface{}) error {
	configFile, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer configFile.Close()

	jsonParser := json.NewDecoder(configFile)

	err = jsonParser.Decode(&configJson)

	if err != nil {
		return err
	}

	return nil
}

func IniciarConfig(filePath string, configJson interface{}) {
	err := DecoderConfig(filePath, configJson)

	if err != nil {
		fmt.Println("Error al decodificar el archivo de configuración:", err)
	}
}

/*============Levantar servidor============*/
//Pasamos puerto y mux -> Se debe crear el mux cuando se llame a la funcion
// mux es el enrutador que maneja las solicitudes HTTP
// mux := http.NewServeMux() // Crear un nuevo ServeMux
func IniciarServidor(puerto int, mux *http.ServeMux) error {
	port := ":" + strconv.Itoa(puerto)

	err := http.ListenAndServe(port, mux)
	if err != nil {
		return err
	}

	return nil
}

/*============Enviar mensaje al servidor============*/
func EnviarMensaje(ip string, puerto int, mensajeTxt string) {
	mensaje := Message{Mensaje: mensajeTxt}
	body, err := json.Marshal(mensaje) //Convertir una estructura de Go en una secuencia de bytes JSON
	if err != nil {
		log.Printf("error codificando mensaje: %s", err.Error())
	}

	url := fmt.Sprintf("http://%s:%d/message", ip, puerto)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("error enviando mensaje a ip:%s puerto:%d", ip, puerto)
	}

	log.Printf("respuesta del servidor: %s", resp.Status)
}

/*============Recibir mensaje de cliente============*/
func RecibirMensaje(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)

	var mensaje Message

	err := decoder.Decode(&mensaje)
	if err != nil {
		log.Printf("Error al decodificar mensaje: %s\n", err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar mensaje"))
		return
	}

	log.Println("Me llego un mensaje de un cliente")
	log.Printf("%+v\n", mensaje)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

/*============Leer nombre de Interfaz============*/
func LeerNombreInterfaz() string {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("Esperando nombre de Interfaz ")
		nombre, _ := reader.ReadString('\n')
		nombre = nombre[:len(nombre)-1] // Elimina el salto de línea

		// Valida [nombre]
		// len(nombre) > 2 porque [] no es válido
		if len(nombre) > 2 && nombre[0] == '[' && nombre[len(nombre)-1] == ']' {
			// Devuelve el nombre desde el segundo hasta el anteúltimo carácter
			return nombre[1 : len(nombre)-1]
		}
		log.Println("El nombre debe estar en el formato [nombre_interfaz]") // Log?
	}
}

/*============Enviar la información de IO a Kernel============*/
func EnviarInfoIO(io_info IO) {
	body, err := json.Marshal(io_info) // Convierte io_info a formato JSON
	if err != nil {
		log.Printf("Error codificando información de IO: %s", err.Error())
		return
	}

	url := fmt.Sprintf("http://%s:%d/io", io_info.IpKernel, io_info.PortKernel) // creación de url
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))      // solicitud POST a Kernel
	if err != nil {
		log.Printf("Error enviando información de IO a Kernel. Ip: %s, Puerto: %d", io_info.IpKernel, io_info.PortKernel)
		return
	}

	log.Printf("Respuesta de Kernel: %s", resp.Status)

}

/*============Generar y enviar la información de IO a Kernel============*/
func GenerarYEnviarInfoIO() {
	// Leer el nombre de la Interfaz
	nombre_interfaz := LeerNombreInterfaz()

	io_info := IO{
		IpKernel:   "127.0.0.1",
		PortKernel: 8001,
		PortIO:     8003,
		LogLevel:   "INFO",
		NombreIO:   nombre_interfaz,
	} // Creo que va otra estructura con nombre, puerto, ip y no toda junta

	EnviarInfoIO(io_info)
}

/*============Recibir información de IO============*/
func RecibirInfoIO(w http.ResponseWriter, r *http.Request) {
	// Se verifica que el método sea POST (datos en el body)
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed) // Error 405
		return
	}

	var infoIO IO
	err := json.NewDecoder(r.Body).Decode(&infoIO) // Convierte el JSON en una estructura de Go
	if err != nil {
		http.Error(w, "Error al decodificar la información de IO", http.StatusBadRequest)
		log.Printf("Error al decodificar información de IO: %s", err.Error())
		return
	}
	// Se loguea la información recibida
	log.Printf("Información desde IO recibida: %+v", infoIO)

	// Responde con OK
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Nombre, puerto y ip de IO recibidos"))
}

// Pongo las demás funciones por las dudas
/* func LeerConsola() {
	// Leer de la consola
	reader := bufio.NewReader(os.Stdin)
	log.Println("Ingrese los mensajes")
	text, _ := reader.ReadString('\n')
	log.Print(text)
}

func GenerarYEnviarPaquete() {
	paquete := Paquete{}
	// Leemos y cargamos el paquete
	log.Println("Ingrese el mensaje a enviar y presione ENTER:")
	var mensaje string
	fmt.Scanln(&mensaje)

	// Agregamos el mensaje al paquete
	paquete.Valores = append(paquete.Valores, mensaje)

	// Log para verificar el contenido del paquete
	log.Printf("paquete a enviar: %+v", paquete)

	// Enviamos el paquete
	EnviarPaquete(globals.ClientConfig.Ip, globals.ClientConfig.Puerto, paquete)
	log.Printf("paquete enviado!")

}

func EnviarPaquete(ip string, puerto int, paquete Paquete) {
	body, err := json.Marshal(paquete)
	if err != nil {
		log.Printf("error codificando mensajes: %s", err.Error())
	}

	url := fmt.Sprintf("http://%s:%d/paquetes", ip, puerto)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("error enviando mensajes a ip:%s puerto:%d", ip, puerto)
	}

	log.Printf("respuesta del servidor: %s", resp.Status)
} */
