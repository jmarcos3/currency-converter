package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type RatesData struct {
    Base  string             `json:"base"`
    Rates map[string]float64 `json:"rates"`
}

func main() {
	data, err := os.ReadFile("rates.json")
	if err != nil{
		fmt.Println("Erro ao ler o rates.json:", err)
		return
	}

	var ratesData RatesData
	err = json.Unmarshal(data, &ratesData)
	if err != nil{
		fmt.Println("Erro ao parsear JSON:", err)
	}

	if len(os.Args) < 3 {
		fmt.Println("Uso: ./convert.exe [valor] [moeda]")
		return
	}

	valorFloat, err := strconv.ParseFloat(os.Args[1], 64)
	if err != nil{
		fmt.Println("Valor inválido:", os.Args[1])
		return
	}
	moeda := strings.ToUpper(os.Args[2])

	taxa, existe := ratesData.Rates[moeda]

	if !existe {
		fmt.Println("Moeda não suportada:", moeda)
		return
	}

	resultado := valorFloat * taxa
	fmt.Printf("%.2f\n", resultado)
}