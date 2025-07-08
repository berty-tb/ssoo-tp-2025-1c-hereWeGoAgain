package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/sisoputnfrba/tp-golang/cpu/interrupcion"
	"github.com/sisoputnfrba/tp-golang/cpu/tlb"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
)

func VerificarEIniciar() {
	if len(os.Args) < 2 {
		fmt.Println("Debe pasar el identificador del CPU para el inicio de este módulo. Uso: ./programa <id_cpu>")
		log.Fatal("Falta pasar el identificador del CPU para iniciar el módulo")
	}
}

func InitTLB() {
	if variables.CPUConfig.TlbEntries <= 0 {
		variables.TLB = tlb.TLB{} // Deshabilitada
		return
	}

	variables.TLB = tlb.TLB{
		Capacidad: variables.CPUConfig.TlbEntries,
		Reemplazo: strings.ToUpper(variables.CPUConfig.TlbReplacement),
		Entradas:  make([]tlb.EntradaTLB, 0),
	}

	if variables.TLB.Reemplazo != "FIFO" && variables.TLB.Reemplazo != "LRU" {
		log.Fatalf("Algoritmo de reemplazo TLB inválido: %s", variables.TLB.Reemplazo)
	}
}

/*
	func InitCache() {
		if variables.CPUConfig.CacheEntries <= 0 {
			cache.CacheCPU = cache.Cache{} // Deshabilitada
			return
		}

		cache.CacheCPU = cache.Cache{
			Capacidad: variables.CPUConfig.CacheEntries,
			Reemplazo: strings.ToUpper(variables.CPUConfig.CacheReplacement),
			Puntero:   0,
			Entradas:  make([]cache.EntradaCache, 0),
		}

		if cache.CacheCPU.Reemplazo != "CLOCK" && cache.CacheCPU.Reemplazo != "CLOCK-M" {
			log.Fatalf("Algoritmo de reemplazo Cache inválido: %s", cache.CacheCPU.Reemplazo)
		}
	}
*/
func InitCache() {
	if variables.CPUConfig.CacheEntries < 0 {
		log.Fatalf("Cantidad de entradas de caché inválida: %d", variables.CPUConfig.CacheEntries)
	}

	reemplazo := strings.ToUpper(variables.CPUConfig.CacheReplacement)
	if reemplazo != "CLOCK" && reemplazo != "CLOCK-M" {
		log.Fatalf("Algoritmo de reemplazo inválido: %s", reemplazo)
	}
}

func ConectarKernel(id string) {
	interfaz := globals.InterfazCPU{
		IP:     variables.CPUConfig.IpCPU,
		Puerto: variables.CPUConfig.PortCPU,
		ID:     id,
	}

	body, err := json.Marshal(interfaz)
	if err != nil {
		log.Printf("Error codificando información de CPU: %s", err.Error())
		return
	}

	err = EnviarInterfaz(body)
	if err != nil {
		log.Printf("Error enviando información de CPU a Kernel. Ip: %s, Puerto: %d",
			variables.CPUConfig.IpKernel, variables.CPUConfig.PortKernel)
		return
	}

}

// EnviarInterfaz Enviar informacion al kernel
func EnviarInterfaz(body []byte) error {
	url := fmt.Sprintf("http://%s:%d/conectarInterfazCPU", variables.CPUConfig.IpKernel, variables.CPUConfig.PortKernel)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("error enviando información de CPU a Kernel: %w", err)
	}

	defer resp.Body.Close()

	log.Printf("Respuesta de Kernel: %s", resp.Status)
	return nil
}

func EnviarRespuestaAKernel(respuesta globals.RespuestaCPU) error {
	jsonData, err := json.Marshal(respuesta)
	if err != nil {
		log.Printf("Error serializando respuesta CPU: %v", err)
		return err
	}

	url := fmt.Sprintf("http://%s:%d/respuestaCPU", variables.CPUConfig.IpKernel, variables.CPUConfig.PortKernel)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	return nil
}

func RecibirInterrupcion(w http.ResponseWriter, r *http.Request) {
	interrupcion.Set(true)
	jsonR.RespondWithJSON(w, 200, "Interrupcion recibida correctamente")
}
