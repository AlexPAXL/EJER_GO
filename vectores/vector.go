package main

import "fmt"

func main() {
	// Crear un vector de enteros 
	var numeros []int
	fmt.Println(numeros);

	//iniciar el vector con valores
	exDeRodrigo := []string{"Yun",
								"Lisbeth",
								"Crisley",
								"Alejandra",
								"Stephanie"}
	fmt.Println(exDeRodrigo)

	// agregar elementos con append
	nu1 := append(numeros, 10,50,75,100)
	fmt.Println(nu1)


	// recorres valores
	for i, valor := range exDeRodrigo {
		fmt.Printf("indice %d: %s \n",i, valor)
	}

	
}