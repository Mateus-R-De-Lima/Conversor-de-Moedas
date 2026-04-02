package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
)

type ExchangeRates struct {
	Base  string             `json:"base"`
	Date  string             `json:"date"`
	Rates map[string]float64 `json:"rates"`
}

func main() {
	// Ler o arquivo JSON
	data, err := os.Open("TaxaCambio.json")

	if err != nil {
		fmt.Println("Erro ao ler o arquivo:", err)
		return
	}

	// Parse do JSON
	var rates ExchangeRates
	err = json.NewDecoder(data).Decode(&rates)
	if err != nil {
		fmt.Println("Erro ao fazer parse do JSON:", err)
		return
	}

	// Perguntar valor em reais
	fmt.Print("Digite o valor em Reais (R$): ")
	var valorInput string
	fmt.Scanln(&valorInput)

	valor, err := strconv.ParseFloat(valorInput, 64)
	if err != nil {
		fmt.Println("Valor inválido!")
		return
	}

	// Mostrar opções de moedas
	fmt.Println("\nMoedas disponíveis para conversão:")
	moedas := make([]string, 0, len(rates.Rates))
	for moeda := range rates.Rates {
		moedas = append(moedas, moeda)
	}
	sort.Strings(moedas)

	for i, moeda := range moedas {
		fmt.Printf("%d) %s\n", i+1, moeda)
	}

	// Perguntar qual moeda converter
	fmt.Print("\nEscolha uma moeda (número): ")
	var escolhaInput string
	fmt.Scanln(&escolhaInput)

	escolha, err := strconv.Atoi(escolhaInput)
	if err != nil || escolha < 1 || escolha > len(moedas) {
		fmt.Println("Escolha inválida!")
		return
	}

	moedaSelecionada := moedas[escolha-1]
	taxa := rates.Rates[moedaSelecionada]
	resultado := valor * taxa

	// Mostrar resultado
	fmt.Printf("\nR$ %.2f = %.2f %s\n", valor, resultado, moedaSelecionada)
}
