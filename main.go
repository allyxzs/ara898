package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const versao = "1.0.0"

func uso() {
	fmt.Println(`ARA 898 — Curadoria de Exposições (local e privado)

Uso:
  ara898 demo                     mostra fictícia analisada (determinística)
  ara898 analisar <mostra.json>   percurso, textos de parede e fluxo
  ara898 percurso <mostra.json>   só a ordem numerada das obras
  ara898 grafico [saida.svg]      planta da galeria em SVG (padrão: stdout)
  ara898 serve                    planta interativa em 127.0.0.1:8980
  ara898 --version                versão`)
}

func carrega(caminho string) (Mostra, Analise, error) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return Mostra{}, Analise{}, err
	}
	m, err := LerMostra(dados)
	if err != nil {
		return Mostra{}, Analise{}, err
	}
	a, err := Analisar(m)
	return m, a, err
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	var err error
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara898 " + versao)
	case "demo":
		fmt.Print(DemoTexto())
	case "analisar":
		if len(args) < 2 {
			err = fmt.Errorf("uso: ara898 analisar <mostra.json>")
			break
		}
		var a Analise
		_, a, err = carrega(args[1])
		if err == nil {
			fmt.Print(ResumoTexto(a))
		}
	case "percurso":
		if len(args) < 2 {
			err = fmt.Errorf("uso: ara898 percurso <mostra.json>")
			break
		}
		var a Analise
		_, a, err = carrega(args[1])
		if err == nil {
			saida, _ := json.MarshalIndent(a.Percurso, "", "  ")
			fmt.Println(string(saida))
		}
	case "grafico":
		m := DemoMostra()
		var a Analise
		a, err = Analisar(m)
		if err == nil {
			svg := PlantaSVG(m, a)
			if len(args) > 1 {
				err = os.WriteFile(args[1], []byte(svg), 0o644)
			} else {
				fmt.Print(svg)
			}
		}
	case "serve":
		err = Servir()
	default:
		uso()
		err = fmt.Errorf("comando desconhecido: %s", args[0])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
