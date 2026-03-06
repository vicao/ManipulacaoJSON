package main

import (
	"io"
	"encoding/json"
	"fmt"	
	"os"
	"strconv"
)

type usuarios struct {
	Usuarios []Usuario `json:"Usuarios"`
}

type Usuario struct {
	Nome   string `json:"Nome"`
	Tipo   string `json:"Tipo"`
	Idade  int    `json:"Idade"`
	Social Social `json:"Social"`
}

type Social struct {
	Facebook string `json:"Facebook"`
	Twitter  string `json:"Twitter"`
}

func main() {
	jsonfFile, err := os.Open("usuarios.json")
	if err != nil {
		fmt.Println("Erro ao abrir o arquivo JSON:", err)
		return
	} 
	fmt.Println("Arquivo JSON aberto com sucesso!")
	
	defer jsonfFile.Close()

	byteValue, _ := io.ReadAll(jsonfFile)

	var usuarios usuarios

	json.Unmarshal(byteValue, &usuarios)

	for i := 0; i < len(usuarios.Usuarios); i++ {
		fmt.Println("Nome:", usuarios.Usuarios[i].Nome)
		fmt.Println("Tipo:", usuarios.Usuarios[i].Tipo)
		fmt.Println("Idade:" + strconv.Itoa(usuarios.Usuarios[i].Idade))
		fmt.Println("Facebook:", usuarios.Usuarios[i].Social.Facebook)
		fmt.Println("Twitter:", usuarios.Usuarios[i].Social.Twitter)
		fmt.Println()
	}

}
