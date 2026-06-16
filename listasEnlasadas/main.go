package main

func main() {
	lista := Listas{}

	lista.InsertarFinal(10)
	lista.InsertarFinal(20)
	lista.InsertarFinal(5)
	lista.InsertarInicio(50)
	lista.Imprimir() //10 -> 20 -> 5 -> nil

	//fmt.Println("BUSCAR EL DATO 100",lista.Buscar(100))
	lista.Eliminar(10)
	lista.Imprimir()
}