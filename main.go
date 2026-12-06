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

type dayConsumption struct {
	Date string
	Kwh float64
}

func Parse(data []byte) ([]dayConsumption, error) {

	var r consoResponse
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("Error while open data: %w", err)
	}

	var result []dayConsumption // TODO alocate capacity based on len(points) => result := make([]dayConsumption, 0, len(points)
	for _, g := range r.Grandeur {
		if g.GrandeurMetier != "CONS" {
			continue
		}
		for _, p := range g.Points {
			v, err := strconv.ParseFloat(p.V, 64)
			if err != nil {
				return nil, fmt.Errorf("Error while parsing data: %w", err)
			}
			result = append(result, dayConsumption{ Date: p.D, Kwh: v / 1000 })
		}
	}

	return result, nil
}

func main() {
	data, err := os.ReadFile("samples/consommation_quotidienne.json")
	if err != nil {
		panic(err)
	}

	result, err := Parse(data)
	if err != nil {
		panic(err)
	}

	for _, r := range result {
		fmt.Printf("%s %.3f Kwh\n", r.Date, r.Kwh)
	}
}
