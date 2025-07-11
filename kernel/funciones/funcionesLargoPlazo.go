package funciones

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
	"log"
	"net/http"
)

func PlanificadorLargoPlazo() {
	for ColaSuspReady.Len() > 0 {
		if !IntentarInicializarDesdeColaSuspReady() {
			break
		}
	}
	for {
		if ColaNew.Len() == 0 {
			break
		}
		if !IntentarInicializarDesdeColaNew() {
			break
		}
	}
}

func AgregarAColaNew(proceso structs.Proceso) {
	log.Printf("!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!")
	log.Printf("[Kernel] Agregando proceso con PID: %d a la cola NEW, Tamaño: %d", proceso.PCB.PID, proceso.Size)
	log.Printf("!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!")
	SetNew(proceso)
	if len(ColaNew.Items) == 0 && len(ColaSuspReady.Items) == 0 {
		if SolicitarMemoria(proceso.Path, proceso.Size, proceso.PCB.PID) {
			log.Printf("()()()((())())()()()()())()()(()()()()()))()(")
			log.Printf("## (%d) Pasa del estado NEW al estado READY", proceso.PCB.PID)
			log.Printf("()()()((())())()()()()())()()(()()()()()))()(")
			SetReady(proceso.PCB)
			return
		}
		log.Printf("?¡?¡?¡?¡??¡?¡¡?¡?¡??¡¡??¡?¡?¡¡?¡??¡?¡¡??¡?¡?¡")
		log.Printf("No hay espacio en memoria, se mantiene en NEW")
		log.Printf("?¡?¡?¡?¡??¡?¡¡?¡?¡??¡¡??¡?¡?¡¡?¡??¡?¡¡??¡?¡?¡")
	}
	InsertarPorAlgoritmoLP(&proceso)
}

func FinalizarProceso(pid uint) {
	log.Printf("[Kernel] Iniciando finalización del proceso con PID: %d", pid)

	variables.MetricasMutex.Lock()
	pcb := variables.PCBAsociados[pid]
	ActualizarTiempoEstado(pcb)
	pcb.ME.TimesExit++
	variables.MetricasMutex.Unlock()

	if !FinalizarEnMemoria(pid) {
		log.Printf("[ERROR] Memoria no confirmó la finalización del proceso con PID: %d", pid)
		return
	}
	log.Println("[OK] Memoria confirmó la finalización del proceso.")

	LoggearMetricasDeEstado(pid)

	variables.PCBmutex.Lock()
	if _, exists := variables.PCBAsociados[pid]; exists {
		delete(variables.PCBAsociados, pid)
		variables.ProcAsociadosMutex.Lock()
		delete(variables.ProcesoAsociados, pid)
		variables.ProcAsociadosMutex.Unlock()
		log.Printf("PCB del proceso con PID: %d liberado correctamente.", pid)
	} else {
		log.Printf("[WARNING] No se encontró el PCB para el PID: %d, probablemente ya estaba liberado.", pid)
	}
	variables.PCBmutex.Unlock()
	log.Printf("Finalización del proceso con PID %d completada.", pid)

	go PlanificadorLargoPlazo()
}

func IntentarInicializarDesdeColaNew() bool {
	algoritmo := variables.KernelConfig.ReadyIngressAlgorithm

	switch algoritmo {
	case "FIFO":
		if len(ColaNew.Items) == 0 {
			return false
		}
		proceso, ok := ColaNew.Dequeue()
		if !ok {
			return false
		}
		if SolicitarMemoria(proceso.Path, proceso.Size, proceso.PCB.PID) {
			SetReady(proceso.PCB)
			log.Printf("## (%d) Pasa del estado NEW al estado READY", proceso.PCB.PID)
			return true
		}
		ColaNew.Enqueue(proceso)
		variables.MetricasMutex.Lock()
		proceso.PCB.ME.TimesNew++
		variables.MetricasMutex.Unlock()
		log.Printf("## (%d) No hay espacio en memoria, se mantiene en NEW", proceso.PCB.PID)
		return false

	case "PMCP":
		cola := ColaNew
		for {
			cola.Mu.Lock()
			if len(cola.Items) == 0 {
				cola.Mu.Unlock()
				return false
			}
			proceso := cola.Items[0]
			cola.Mu.Unlock()

			if SolicitarMemoria(proceso.Path, proceso.Size, proceso.PCB.PID) {
				cola.Mu.Lock()
				cola.Items = cola.Items[1:]
				cola.Mu.Unlock()

				SetReady(proceso.PCB)
				log.Printf("## (%d) Pasa del estado NEW al estado READY", proceso.PCB.PID)
				return true
			} else {
				log.Printf("## (%d) No hay espacio para el proceso más chico, se mantiene en NEW", proceso.PCB.PID)
				return false
			}
		}
	default:
		log.Fatalf("Algoritmo de ingreso no válido: %s", algoritmo)
		return false
	}
}

func IntentarInicializarDesdeColaSuspReady() bool {
	if ColaSuspReady.Len() > 0 {
		proceso, ok := ColaSuspReady.Dequeue()
		if !ok {
			return false
		}
		confirmacion := SolicitarDesSuspension(proceso.PID)
		if !confirmacion {
			log.Printf("Error: Memoria no confirmó la dessuspención del proceso con PID: %d", proceso.PID)
			return false
		}
		SetReady(proceso)
		log.Printf("Proceso con PID %d movido de SUSP. READY a READY.", proceso.PID)
		return true
	}
	return false
}

func SolicitarDesSuspension(pid uint) bool {
	url := fmt.Sprintf("http://%s:%d/des-suspender?PID=%d", variables.KernelConfig.IpMemory, variables.KernelConfig.PortMemory, pid)
	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		log.Printf("Error al solicitar desuspensión a memoria: %v", err)
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func InsertarOrdenadoPorTamanio(cola *ProcesoQueue, proceso *structs.Proceso) {
	cola.Mu.Lock()
	defer cola.Mu.Unlock()
	idx := 0
	for idx < len(cola.Items) && cola.Items[idx].Size <= proceso.Size {
		idx++
	}
	cola.Items = append(cola.Items, nil)
	copy(cola.Items[idx+1:], cola.Items[idx:])
	cola.Items[idx] = proceso
}

func InsertarPorAlgoritmoLP(proceso *structs.Proceso) {
	switch variables.KernelConfig.ReadyIngressAlgorithm {
	case "FIFO":
		ColaNew.Enqueue(proceso)
	case "PMCP":
		InsertarOrdenadoPorTamanio(ColaNew, proceso)
	default:
		log.Fatalf("Algoritmo de ingreso a NEW no válido: %s", variables.KernelConfig.ReadyIngressAlgorithm)
	}
}
