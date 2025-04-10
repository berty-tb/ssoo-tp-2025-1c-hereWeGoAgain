package FIFO

// voy a implementar una cola primero como un slice
// esto es como una primer idea
// quizás lo ideal sería usar una lista o alguna otra estructura
// de datos más compleja que permita mayor funcionalidad
// especialmente cuando lleguemos a SJF y SRT

//import ("github.com/sisoputnfrba/tp-golang/utils/models") importar luego de mergear

type Cola struct {
	items []models.PCB // Esto se arregla al mergear
}

func a() int { return 0 }
