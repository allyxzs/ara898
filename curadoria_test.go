package main

import (
	"strings"
	"testing"
)

func TestDemoAnalise(t *testing.T) {
	a, err := Analisar(DemoMostra())
	if err != nil {
		t.Fatal(err)
	}
	if a.TotalObras != 12 || a.TotalSalas != 3 {
		t.Fatalf("totais: %d obras, %d salas", a.TotalObras, a.TotalSalas)
	}
	if a.Percurso[0].Titulo != "Primeira Maré" || a.Percurso[11].Titulo != "Porto de Papel" {
		t.Fatalf("percurso inesperado: %s … %s", a.Percurso[0].Titulo, a.Percurso[11].Titulo)
	}
	if a.SalaGargalo != "Travessia" || a.CapacidadeHora != 130 {
		t.Fatalf("gargalo: %s %d", a.SalaGargalo, a.CapacidadeHora)
	}
	if a.FluxoPct < 84 || a.FluxoPct > 85 {
		t.Fatalf("fluxo: %v", a.FluxoPct)
	}
	esperado := []string{"origem", "trabalho", "viagem", "memória", "horizonte", "retorno"}
	if strings.Join(a.Narrativa, ",") != strings.Join(esperado, ",") {
		t.Fatalf("narrativa: %v", a.Narrativa)
	}
}

func TestTextosDeParede(t *testing.T) {
	a, _ := Analisar(DemoMostra())
	for _, o := range a.Percurso {
		if o.TextoParede == "" || o.Palavras < 18 {
			t.Fatalf("obra %d sem texto útil: %d palavras", o.Numero, o.Palavras)
		}
	}
	// texto próprio curto vira alerta
	m := DemoMostra()
	m.Obras[0].TextoParede = "Bonito."
	a2, _ := Analisar(m)
	achou := false
	for _, alerta := range a2.Alertas {
		if strings.Contains(alerta, "texto de parede curto") {
			achou = true
		}
	}
	if !achou {
		t.Fatalf("esperava alerta de texto curto: %v", a2.Alertas)
	}
}

func TestFluxoAltoAlerta(t *testing.T) {
	m := DemoMostra()
	m.VisitantesHora = 200
	a, _ := Analisar(m)
	achou := false
	for _, alerta := range a.Alertas {
		if strings.Contains(alerta, "entrada escalonada") {
			achou = true
		}
	}
	if !achou || a.FluxoPct <= 100 {
		t.Fatalf("fluxo alto sem alerta: %v %v", a.FluxoPct, a.Alertas)
	}
}

func TestValidacao(t *testing.T) {
	if _, err := Analisar(Mostra{Titulo: "x"}); err == nil {
		t.Fatal("mostra sem obras devia falhar")
	}
	m := DemoMostra()
	m.Obras[1].ID = m.Obras[0].ID
	if _, err := Analisar(m); err == nil {
		t.Fatal("id repetido devia falhar")
	}
	m = DemoMostra()
	m.Obras[0].Sala = 99
	if _, err := Analisar(m); err == nil {
		t.Fatal("sala inexistente devia falhar")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	m := DemoMostra()
	a, _ := Analisar(m)
	s1, s2 := PlantaSVG(m, a), PlantaSVG(m, a)
	if s1 != s2 {
		t.Fatal("planta não determinística")
	}
	for _, trecho := range []string{"Maré de Papel", "Origens", "Travessia", "Horizonte", "ENTRADA", "SAÍDA", ">12<"} {
		if !strings.Contains(s1, trecho) {
			t.Fatalf("planta sem %q", trecho)
		}
	}
}

func TestDemoDeterministica(t *testing.T) {
	if DemoTexto() != DemoTexto() {
		t.Fatal("demo não determinística")
	}
	if !strings.Contains(DemoTexto(), "Maré de Papel") {
		t.Fatal("demo sem título")
	}
}
