package main

import (
	"fmt"
)

func main(){
	fmt.Println("Bienvenido a la aplicación de de 6TO COMPUTACIÓN")
	nombre, err := leerTexto("ingrese su nombre");
	if err != nil{
		fmt.Println("Error al leer nombre:", err);
		return
	}

	edad, err := leerTexto("Ingrese su edad:");
	if err != nil{
		fmt.Println("Error al leer edad", err);
		return
	}
	fmt.Printf("HOLA %s, tienes %s años de edad \n", nombre, edad);

	//-verificar si es mayor de edad

	if edad >= "18" {
		fmt.Printf("%d, eres mayor de edad ", edad)
	} else {
		fmt.Printf("%d, eres menor de edad ", edad)
	}
	//--- estructura 2

	switch edad {
	case "18":
		fmt.Printf("%d, tu edad es", edad)
	case "19":
		fmt.Printf("%d, tu edad es", edad)
	default:
		fmt.Printf("%d, tu edad es", edad)
	}

	//-- estructura 3 ciclos
	for i := 0; i <= 5; i++ {
		fmt.Printf("Iteración %d \n", i)
	}

	// - estructura 4 ciclo while
	cont  := 0 
	for cont < 5 {
		cont++
		fmt.Printf("contador: %d \n", cont);
	}

	// -- estructura 5 ciclo do while
	cont2 := 0
	for {
		fmt.Println(cont2)
		cont2++

		if cont2 > 5 {
			break
		}// esto es un comentario
	}
}