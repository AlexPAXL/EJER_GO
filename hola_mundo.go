package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main(){
	//reader := os.Stdin
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Ingrese un número: ")
	nombre, _ := reader.ReadString('\n')
	nombre = strings.TrimSpace(nombre)


	//version 2: manejo de errores
	fmt.Print("Edad: ")
	edad, err := reader.ReadString('\n');
	
	if err != nil{
		fmt.Println("Error al leer la edad:", err)
		return
	}
	edad = strings.TrimSpace(edad);
	fmt.Println("Edad:", edad);
}