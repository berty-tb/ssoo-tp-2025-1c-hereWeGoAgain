package globals

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

type Kernel struct {
	IpMemory              string `json:"ip_memory"`
	PortMemory            int    `json:"port_memory"`
	PortKernel            int    `json:"port_kernel"`
	PortCPU               int    `json:"port_cpu"`
	SchedulerAlgorithm    string `json:"scheduler_algorithm"`
	ReadyIngressAlgorithm string `json:"ready_ingress_algorithm"`
	Alpha                 int    `json:"alpha"`
	SuspensionTime        int    `json:"suspension_time"`
	LogLevel              string `json:"log_level"`
}

type IO struct {
	IpKernel   string `json:"ip_kernel"`
	PortKernel int    `json:"port_kernel"`
	IpIO       string `json:"ip_io"`
	PortIO     int    `json:"port_io"`
	LogLevel   string `json:"log_level"`
}

type CPU struct {
	IpCPU            string `json:"ip_cpu"`
	PortCPU          int    `json:"port_cpu"`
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

type InterfazIO struct {
	Name   string `json:"Name"`
	IP     string `json:"Ip"`
	Puerto int    `json:"Port"`
}

type InterfazCPU struct {
	IP     string `json:"Ip"`
	Puerto int    `json:"Port"`
	ID     string `json:"Id"`
}

type InterfazProceso struct {
	PID uint `json:"pid"`
	PC  uint `json:"pc"`
}

type Instruccion struct {
	Codigo             string
	Argumentos         []string
	Handler            func(Cpu *CPU, interfazProceso InterfazProceso, Argumentos []string) error
	RequiereTraduccion bool
}

type RespuestaInstruccion struct {
	InterfazProceso InterfazProceso `json:"InterfazProceso"`
	Instruccion     string          `json:"Instruccion"`
}

type InstruccionDecodificada struct {
	Instruccion Instruccion
	PID         uint
	PC          uint
}
type PeticionIO struct {
	PID  uint `json:"PID"`
	Time int  `json:"Time"`
}

type InstructionsFIle struct {
	PID  uint   `json:"PID"`
	Path string `json:"Path"`
	Size uint   `json:"Size"`
}

type InitProcess struct {
	PID       uint           `json:"PID"`
	Estado    structs.Estado `json:"Estado"`
	TablaRaiz *TablaPagina   `json:"tablaRaiz"`
}

type Proceso struct {
	PID       uint
	TablaRaiz *TablaPagina
	Metricas  ProcessMetrics
}

type UserMemory struct {
	Memory []byte // Representa el espacio contiguo de memoria de usuario
}

type EntradaSwap struct {
	Offset int
}

type EntradaTablaPagina struct {
	NumeroMarco    int          // Número de marco (frame) si es último nivel
	SiguienteNivel *TablaPagina // Puntero a la tabla de siguiente nivel
	Presente       bool         // ¿Está en memoria?
	Modificado     bool         // ¿Fue modificado?
}

type TablaPagina struct {
	Entradas []*EntradaTablaPagina
}

type Page struct {
	PID          int    // ID del proceso
	swapPosition int    // Número de frame o posición de la página en SWAP
	Data         []byte // Datos de la página (aunque podría ser un puntero a una página de memoria)
}

type ProcessMetrics struct {
	AccessToPageTables int // Número de accesos a las tablas de páginas
	InstructionsSent   int // Número de instrucciones solicitadas
	SwapOperations     int // Número de bajadas/subidas a SWAP
	UserMemoryUploads  int // Número de subidas a memoria de usuario
	MemoryReads        int // Número de lecturas de memoria
	MemoryWrites       int // Número de escrituras en memoria
}

type Frame struct {
	ID      int
	Ocupado bool
	PID     uint
}

type RespuestaCPU struct {
	PID    uint
	PC     uint
	Motivo string
}

/*============Canales para comunicar modulos a través de go routines============*/
var CanalRespuestaCPU chan RespuestaCPU

func InitCanales() {
	CanalRespuestaCPU = make(chan RespuestaCPU)
}

// DecoderConfig /*============Configs.json============*/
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
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		log.Fatalf("Archivo de configuración no encontrado: %s", filePath)
		return
	}
	err := DecoderConfig(filePath, configJson)
	if err != nil {
		fmt.Println("Error al decodificar el archivo de configuración:", err)
	}
}

// IniciarServidor /*============Levantar servidor============*/
// Pasamos puerto y mux -> Se debe crear el mux cuando se llame a la funcion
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

// EnviarMensaje /*============Enviar mensaje al servidor============*/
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

// RecibirMensaje /*============Recibir mensaje de cliente============*/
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

// ArchivoExiste /*============Verificar si un archivo existe en tal ruta============*/
func ArchivoExiste(path string) bool {
	_, err := os.Stat(path)    // verifica si el archivo existe
	return !os.IsNotExist(err) // devuelve true si el archivo existe
}

/*============Demás funciones del tp0============*/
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
