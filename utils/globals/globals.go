package globals

import (
	"encoding/json"
	"fmt"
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
