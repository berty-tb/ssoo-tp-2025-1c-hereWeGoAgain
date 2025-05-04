package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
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

	instruccionDecodificada, interfazProceso, err := Decode(instruccion)
	if err != nil {
		http.Error(w, "Error al decodificar la instrucción", http.StatusInternalServerError)
		return
	}

	err = Execute(instruccionDecodificada, interfazProceso)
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

	log.Printf("## PID: <%d> - FETCH - Program Counter: <%d>", instruccion.InterfazProceso.PID, instruccion.InterfazProceso.PC)

	return instruccion, nil
}

func Decode(respuestaInstruccion globals.RespuestaInstruccion) (globals.Instruccion, globals.InterfazProceso, error) {
	interfazInstruccion := strings.Fields(respuestaInstruccion.Instruccion)

	codigo := interfazInstruccion[0]
	argumentos := interfazInstruccion[1:]

	instr, existe := SetDeInstrucciones[codigo]
	if !existe {
		return globals.Instruccion{}, respuestaInstruccion.InterfazProceso, fmt.Errorf("instrucción '%s' no reconocida", codigo)
	}

	if len(argumentos) < len(instr.Argumentos) {
		return globals.Instruccion{}, respuestaInstruccion.InterfazProceso, fmt.Errorf("cantidad de parámetros incorrecta")
	}

	instruccion := globals.Instruccion{
		Codigo:     codigo,
		Argumentos: argumentos,
		Handler:    instr.Handler,
	}

	log.Printf("## PID: <%d> - DECODE - Instrucción: %s - Parámetros: %v", respuestaInstruccion.InterfazProceso.PID, codigo, argumentos)

	return instruccion, respuestaInstruccion.InterfazProceso, nil
}

func Execute(instruccionDecodificada globals.Instruccion, interfazProceso globals.InterfazProceso) error {
	cpu := &variables.CPUConfig

	// log obligatiorio
	log.Printf("## PID: %d - Ejecutando: %s - %s", interfazProceso.PID, instruccionDecodificada.Codigo, instruccionDecodificada.Argumentos)

	instruccionDecodificada.Handler(cpu, interfazProceso, instruccionDecodificada.Argumentos)

	if instruccionDecodificada.Codigo == "" {
		log.Printf("Error: Instrucción vacía")
		return fmt.Errorf("instrucción vacía")
	}

	return nil
}

func SolicitarDireccionFisica(pid uint, direccionLogica uint) (uint, error) {
	url := fmt.Sprintf("http://%s:%d/resolverDireccionFisica?PID=%d&direccionLogica=%d",
		variables.CPUConfig.IpMemory,
		variables.CPUConfig.PortMemory,
		pid,
		direccionLogica)

	resp, err := http.Get(url)
	if err != nil {
		log.Printf("Error al solicitar resolución de dirección física: %v", err)
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("memoria respondió error: %s", string(body))
	}

	var direccionFisica uint
	if err := json.NewDecoder(resp.Body).Decode(&direccionFisica); err != nil {
		return 0, fmt.Errorf("error al decodificar respuesta: %v", err)
	}

	return direccionFisica, nil
}

//A
//A
//A
//A
//A
//A

func NoopHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	log.Printf("Ejecutando NOOP...")
	interfazProceso.PC++
	return nil
}

func WriteHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {

	direccionLogica := Argumentos[0]
	datos := Argumentos[1]

	fmt.Printf("1")

	direccionLog, err := strconv.ParseUint(direccionLogica, 10, 32)

	if err != nil {
		return fmt.Errorf("error parsing dirección lógica: %v", err)
	}

	fmt.Printf("2")

	direccionFisica, err := SolicitarDireccionFisica(interfazProceso.PID, uint(direccionLog))

	if err != nil {
		return fmt.Errorf("error traduciendo dirección lógica: %v", err)
	}

	fmt.Printf("3")

	fmt.Printf("HASTA ACA LLEGO\n")

	err = enviarSolicitudDeEscritura(interfazProceso.PID, direccionFisica, []byte(datos))
	if err != nil {
		return fmt.Errorf("error enviando solicitud de escritura: %v", err)
	}

	log.Printf("PID: <%d> - Acción: ESCRIBIR - Dirección Física: <%s> - Valor: <%s>", interfazProceso.PID, strconv.FormatUint(uint64(direccionFisica), 10), datos)

	return nil
}

func enviarSolicitudDeEscritura(PID uint, direccionFisica uint, valor []byte) error {
	url := fmt.Sprintf("http://%s:%d/escritura?PID=%d&direccionFisica=%s", variables.CPUConfig.IpMemory, variables.CPUConfig.PortMemory, PID, strconv.FormatUint(uint64(direccionFisica), 10))

	_, err := http.Post(url, "application/octet-stream", bytes.NewBuffer(valor))
	if err != nil {
		log.Printf("Error enviando solicitud de escritura: %v", err)
		return err
	}

	return nil
}

func ReadHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	direccionLogica := Argumentos[0]
	tamaniostr := Argumentos[1]

	direccionLog, err := strconv.ParseUint(direccionLogica, 10, 32)

	if err != nil {
		return fmt.Errorf("error parsing dirección lógica: %v", err)
	}

	tamanio, err := strconv.ParseUint(tamaniostr, 10, 32)

	if err != nil {
		return fmt.Errorf("error parsing tamaño: %v", err)
	}

	direccionFisica, err := SolicitarDireccionFisica(interfazProceso.PID, uint(direccionLog))
	if err != nil {
		return fmt.Errorf("error traduciendo dirección lógica: %v", err)
	}

	valorLeido, err := enviarSolicitudDeLectura(interfazProceso.PID, direccionFisica, uint(tamanio))
	if err != nil {
		return fmt.Errorf("error escribiendo en memoria: %v", err)
	}

	// log obligatorio
	log.Printf("PID: <%d> - Acción: LEER - Dirección Física: <%d> - Valor: <%s>", interfazProceso.PID, direccionFisica, string(valorLeido))
	return nil
}

func enviarSolicitudDeLectura(PID uint, direccionFisica uint, tamanio uint) ([]byte, error) {
	url := fmt.Sprintf("http://%s:%d/lectura?PID=%d&direccionFisica=%d&tamanio=%d", variables.CPUConfig.IpMemory, variables.CPUConfig.PortMemory, PID, direccionFisica, tamanio)

	resp, err := http.Get(url)
	if err != nil {
		log.Printf("Error enviando solicitud de lectura: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Error en la respuesta de lectura: %s", resp.Status)
		return nil, fmt.Errorf("error en la respuesta de lectura: %s", resp.Status)
	}

	var respuesta struct {
		Valor string `json:"valor"`
	}
	err_decodificacion := json.NewDecoder(resp.Body).Decode(&respuesta)
	if err_decodificacion != nil {
		log.Printf("Error decodificando la respuesta JSON: %v", err)
		return nil, err
	}

	return []byte(respuesta.Valor), nil
}

func GotoHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	parsedValue, err := strconv.ParseUint(Argumentos[0], 10, 32)
	if err != nil {
		return fmt.Errorf("error parsing Argumentos[0] to uint: %v", err)
	}
	interfazProceso.PC = uint(parsedValue)
	log.Printf("Ejecutando GOTO a la dirección %d", interfazProceso.PC)
	return nil
}

func IOHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {

	dispositivo := Argumentos[0]
	tiempo, err := strconv.ParseUint(Argumentos[1], 10, 32)
	if err != nil {
		return fmt.Errorf("error parsing tiempo: %v", err)
	}

	err = enviarSyscallIO(dispositivo, uint(tiempo), interfazProceso)
	if err != nil {
		return fmt.Errorf("error enviando syscall IO: %v", err)
	}

	return nil
}

func enviarSyscallIO(dispositivo string, tiempo uint, interfazProceso globals.InterfazProceso) error {
	url := fmt.Sprintf("http://%s:%d/syscall/IO?dispositivo=%s&tiempo=%d&PID=%d&PC=%d", variables.CPUConfig.IpKernel, variables.CPUConfig.PortKernel, dispositivo, tiempo, interfazProceso.PID, interfazProceso.PC)

	resp, err := http.Post(url, "application/octet-stream", nil)
	if err != nil {
		log.Printf("Error enviando solicitud de IO: %v", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Error en la respuesta de IO: %s", resp.Status)
		return fmt.Errorf("error en la respuesta de IO: %s", resp.Status)
	}

	return nil
}

func INIT_PROC_Handler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	archivo := Argumentos[0]
	tamanio, err := strconv.ParseUint(Argumentos[1], 10, 32)
	if err != nil {
		return fmt.Errorf("error parsing tamaño: %v", err)
	}
	// Enviar la syscall INIT_PROC a Kernel
	err = enviarSyscallINIT_PROC(archivo, uint(tamanio))
	if err != nil {
		return fmt.Errorf("error enviando syscall INIT_PROC: %v", err)
	}

	return nil
}

func enviarSyscallINIT_PROC(archivo string, tamanio uint) error {
	url := fmt.Sprintf("http://%s:%d/syscall/INIT_PROC?archivo=%s&tamanio=%d", variables.CPUConfig.IpKernel, variables.CPUConfig.PortKernel, archivo, tamanio)

	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		log.Printf("Error enviando syscall INIT_PROC: %v", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Error en la respuesta de INIT_PROC: %s", resp.Status)
		return fmt.Errorf("error en la respuesta de INIT_PROC: %s", resp.Status)
	}

	return nil
}
