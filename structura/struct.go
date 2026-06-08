package main

import "fmt"

//CONSTRUIR UN ESTRUCTURA
type Persona struct{
	Nombre string
	Edad int
}

func main(){
	//crear una instancia de la estructura
	p1 := Persona{"Ana",30}
	p2 := Persona{Nombre: "Luis", Edad: 18}

	//mostra los datos
	fmt.Println(p1.Nombre,p1.Edad)
	fmt.Println(p2)

	//modificar los datos
	p1.Edad = 40
	fmt.Println(p1)


	per :=[]Persona{
		{"jose", 18},
		{"Victor",19},
		{"Chiquin", 20},
	}

	//creacion 2
	per2 := append(per, Persona{"Yun",21})

	//correr el slice
	for _, dato := range per2{
		fmt.Printf("DATO PERSONA, NOMBRE: %s, EDAD: %d\n",
		dato.Nombre,dato.Edad)
	}


}

//ejecicio 1: Crear una estructura llamada "Libro" 
// con los campos "Titulo", "Autor" y "Año". 
//Luego, crea una instancia de esta estructura 
// ingresa 10 datos y muestra todos los datos.

//reto mostrar los libros que este de año entre 
// de 2014 a 2015
