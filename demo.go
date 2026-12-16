package main

// DemoMostra é a exposição fictícia fixa da demonstração (offline, determinística).
func DemoMostra() Mostra {
	return Mostra{
		Titulo: "Maré de Papel", Curadoria: "Equipe ARA (fictícia)",
		DataReferencia: "2026-12-16", VisitantesHora: 110,
		Salas: []Sala{
			{Numero: 1, Nome: "Origens", AreaM2: 80, ParedeUtilM: 26},
			{Numero: 2, Nome: "Travessia", AreaM2: 65, ParedeUtilM: 22},
			{Numero: 3, Nome: "Horizonte", AreaM2: 90, ParedeUtilM: 30},
		},
		Obras: []Obra{
			{ID: "o01", Titulo: "Primeira Maré", Artista: "Lia Prado", Ano: 2019, Sala: 1, Parede: "A", Posicao: 1, LarguraM: 1.8, Tema: "origem"},
			{ID: "o02", Titulo: "Mapa de Sal", Artista: "Rui Tavares", Ano: 2020, Sala: 1, Parede: "A", Posicao: 2, LarguraM: 1.2, Tema: "origem"},
			{ID: "o03", Titulo: "Rede de Papel", Artista: "Ana Serra", Ano: 2021, Sala: 1, Parede: "B", Posicao: 1, LarguraM: 2.4, Tema: "trabalho"},
			{ID: "o04", Titulo: "Cais Vazio", Artista: "João Maré", Ano: 2018, Sala: 1, Parede: "B", Posicao: 2, LarguraM: 1.5, Tema: "trabalho"},
			{ID: "o05", Titulo: "Travessia I", Artista: "Lia Prado", Ano: 2022, Sala: 2, Parede: "A", Posicao: 1, LarguraM: 2.0, Tema: "viagem"},
			{ID: "o06", Titulo: "Vento de Proa", Artista: "Marta Luz", Ano: 2022, Sala: 2, Parede: "A", Posicao: 2, LarguraM: 1.4, Tema: "viagem"},
			{ID: "o07", Titulo: "Diário de Bordo", Artista: "Rui Tavares", Ano: 2023, Sala: 2, Parede: "B", Posicao: 1, LarguraM: 0.9, Tema: "memória",
				TextoParede: "Caderno aberto em fac-símile: cada página mistura rota, receita e saudade, mostrando que navegar também é escrever para quem ficou em terra firme."},
			{ID: "o08", Titulo: "Farol Apagado", Artista: "Ana Serra", Ano: 2023, Sala: 2, Parede: "B", Posicao: 2, LarguraM: 1.6, Tema: "memória"},
			{ID: "o09", Titulo: "Horizonte Partido", Artista: "João Maré", Ano: 2024, Sala: 3, Parede: "A", Posicao: 1, LarguraM: 3.0, Tema: "horizonte"},
			{ID: "o10", Titulo: "Maré Cheia", Artista: "Marta Luz", Ano: 2024, Sala: 3, Parede: "A", Posicao: 2, LarguraM: 2.2, Tema: "horizonte"},
			{ID: "o11", Titulo: "Carta ao Futuro", Artista: "Lia Prado", Ano: 2025, Sala: 3, Parede: "B", Posicao: 1, LarguraM: 1.1, Tema: "retorno"},
			{ID: "o12", Titulo: "Porto de Papel", Artista: "Equipe ARA", Ano: 2025, Sala: 3, Parede: "B", Posicao: 2, LarguraM: 2.6, Tema: "retorno"},
		},
	}
}

// DemoTexto roda a análise da mostra de demonstração.
func DemoTexto() string {
	a, err := Analisar(DemoMostra())
	if err != nil {
		return "erro na demo: " + err.Error() + "\n"
	}
	return ResumoTexto(a)
}
