package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func VerificarEIniciar() {
	// Verificar si se pasaron argumentos
	if len(os.Args) < 2 {
		fmt.Println("Debe pasar el identificador del CPU para el inicio de este módulo. Uso: ./programa <id_cpu>")
		log.Fatal("Falta pasar el identificador del CPU para iniciar el módulo")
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

// Enviar informacion al kernel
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

func RecibirInstruccionDeKernel(w http.ResponseWriter, r *http.Request) {
	var datos globals.InterfazProceso
	err := json.NewDecoder(r.Body).Decode(&datos)
	if err != nil {
		http.Error(w, "Error decodificando JSON", http.StatusBadRequest)
		return
	}

	fmt.Printf("Recibido PID: %d, PC: %d\n", datos.PID, datos.PC)

	instruccion, err := Fetch(datos)
	if err != nil {
		http.Error(w, "Error al solicitar instrucción a memoria", http.StatusInternalServerError)
		return
	}

	instruccionDecodificada, interfazProceso, err := DecodificarInstruccion(instruccion)
	if err != nil {
		http.Error(w, "Error al decodificar la instrucción", http.StatusInternalServerError)
		return
	}

	err = EjecutarInstruccion(instruccionDecodificada, interfazProceso)
	if err != nil {
		http.Error(w, "Error decodificando JSON", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Proceso recibido"))
}

// Envia una solicitud a memoria para recibir la siguiente instuccion
func Fetch(interfaz_proceso globals.InterfazProceso) (globals.RespuestaInstruccion, error) {
	// Crear la URL
	url := fmt.Sprintf("http://%s:%d/instrucciones?PID=%d&PC=%d",
		variables.CPUConfig.IpMemory,
		variables.CPUConfig.PortMemory,
		interfaz_proceso.PID,
		interfaz_proceso.PC,
	)

	// Creación de la request GET
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatalf("Error al crear la request de instrucción: %s", err.Error())
	}

	req.Header.Set("Content-Type", "application/json")

	// Envío de la request
	resp, err := variables.CPUClient.Do(req)
	if err != nil {
		log.Fatalf("Error al hacer la request a Memoria: %s", err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("Respuesta inválida de Memoria: %v", resp.StatusCode)
	}

	// Decodificación de la respuesta
	var instruccion globals.RespuestaInstruccion
	err = json.NewDecoder(resp.Body).Decode(&instruccion)
	if err != nil {
		log.Fatalf("Error al decodificar la respuesta de Memoria: %s", err.Error())
	}

	log.Printf("## PID: <%d> - Fetch - Program Counter: <%d>", instruccion.InterfazProceso.PID, instruccion.InterfazProceso.PC)

	return instruccion, nil
}

func DecodificarInstruccion(respuestaInstruccion globals.RespuestaInstruccion) (globals.Instruccion, globals.InterfazProceso, error) {
	interfazInstruccion := strings.Fields(respuestaInstruccion.Instruccion)

	codigo := interfazInstruccion[0]
	argumentos := interfazInstruccion[1:]

	instruccion, existe := variables.SetDeInstrucciones[codigo]
	if !existe {
		return globals.Instruccion{}, respuestaInstruccion.InterfazProceso, fmt.Errorf("Instrucción '%s' no reconocida", codigo)
	}

	if len(argumentos) < len(instruccion.Argumentos) {
		return globals.Instruccion{}, respuestaInstruccion.InterfazProceso, fmt.Errorf("Cantidad de parámetros incorrecta")
	}

	log.Printf("## PID: <PID> - DECODE - Instrucción: %s - Parámetros: %v", codigo, argumentos)

	return globals.Instruccion{Codigo: codigo, Argumentos: argumentos}, respuestaInstruccion.InterfazProceso, nil
}

func EjecutarInstruccion(instruccionDecodificada globals.Instruccion, interfazProceso globals.InterfazProceso) error {
	// TODO: Implementar logica para ejecutar instruccion

	instr, param := CortarInstruccion(instruccionDecodificada.Codigo)
	if instr == "" {
		log.Printf("Error: Instrucción vacía")
		return fmt.Errorf("instrucción vacía")
	}

	// log obligatiorio
	log.Printf("## PID: %d - Ejecutando: %s - %s", interfazProceso.PID, instr, param)

	return nil
}

func CortarInstruccion(s string) (string, string) {
	espacio := strings.Index(s, " ")

	if espacio == -1 {
		// No hay espacios, devolvemos todo en la primera posición
		return s, ""
	}

	instruccion := s[:espacio]
	parametros := s[espacio+1:]

	return instruccion, parametros
}
