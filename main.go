package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	rates := map[string]float64{
		"USD": 0.1895,
		"EUR": 0.1628,
		"JPY": 29.809,
		"GBP": 0.142, 
		"AUD": 0.2691,
		"CHF": 0.146, 
	}
	
	if len(os.Args) < 3 {
		fmt.Println("Uso: ./convert [valor] [moeda]")
		return
	}

	valorFloat, err := strconv.ParseFloat(os.Args[1], 64)
	if err != nil{
		fmt.Println("Valor inválido:", os.Args[1])
		return
	}
	moeda := strings.ToUpper(os.Args[2])

	taxa, existe := rates[moeda]

	if !existe {
		fmt.Println("Moeda não suportada:", moeda)
		return
	}

	resultado := valorFloat * taxa
	fmt.Printf("%.2f\n", resultado)
}