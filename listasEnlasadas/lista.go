package main

import "fmt"

// listas enlanzadas simples
type Listas struct {
	Cabeza *Nodo //puntero al primer nodo
}

//insertar inicio
func(Lis *Listas) InsertarInicio(valor int){
	nuevo := &Nodo{Valor: valor}
	nuevo.Siguiente = Lis.Cabeza
	Lis.Cabeza = nuevo;
};

//insertar finalS
func(Lis *Listas) InsertarFinal(valor int){
	nuevo := &Nodo{Valor: valor}
	if Lis.Cabeza == nil{
		Lis.Cabeza = nuevo;
		return
	}
	actualizar := Lis.Cabeza
	for actualizar.Siguiente != nil{
		actualizar = actualizar.Siguiente
	}
	actualizar.Siguiente = nuevo;
}

//imprimir lista
func(Lis *Listas) Imprimir(){
	ListaCompleta := Lis.Cabeza
	for ListaCompleta != nil{
		fmt.Printf("%d = ", ListaCompleta.Valor);
		ListaCompleta = ListaCompleta.Siguiente
	}

	fmt.Println("null");
}

//BUSCAR, VERIFICAR, ANALIZAR SI VALOR EXISTE EN LA LISTA
func(Lis *Listas) Buscar(valor int) bool{
	ListaCompleta := Lis.Cabeza; 
	for ListaCompleta != nil{
		ListaCompleta = ListaCompleta.Siguiente
	}
}