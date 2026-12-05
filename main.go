package main

import "fmt"
import "encoding/json"
import "os"
import "strconv"

type consoResponse struct {
	Periode periode `json:"periode"`
	Grandeur []grandeur `json:"grandeur"`
}

type periode struct {
	DateDebut string `json:"dateDebut"`
	DateFin string `json:"DateFin"`
}

type grandeur struct {
	GrandeurMetier string `json:"grandeurMetier"`
	Unite string `json:"unite"`
	Points []point `json:"points"`
}

type point struct {
	V string `json:"v"`
	D string `json:"d"`
}

func main() {
	data, err := os.ReadFile("samples/consommation_quotidienne.json")
	if err != nil {
		panic(err)
	}

	var r consoResponse
	if err := json.Unmarshal(data, &r); err != nil {
		panic(err)
	}

	for _, g := range r.Grandeur {
		if g.GrandeurMetier != "CONS" {
			continue
		}
		for _, p := range g.Points {
			v, err := strconv.ParseFloat(p.V, 64)
			if err != nil {
				panic(err)
			}
			fmt.Printf("%s %.3f kWh\n", p.D, v/1000)
		}
	}
}
