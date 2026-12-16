package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Obra é uma peça da mostra, pendurada numa parede de uma sala.
type Obra struct {
	ID          string  `json:"id"`
	Titulo      string  `json:"titulo"`
	Artista     string  `json:"artista"`
	Ano         int     `json:"ano"`
	Sala        int     `json:"sala"`
	Parede      string  `json:"parede"`
	Posicao     int     `json:"posicao"`
	LarguraM    float64 `json:"largura_m"`
	Tema        string  `json:"tema"`
	TextoParede string  `json:"texto_parede,omitempty"`
}

// Sala é um ambiente da galeria, com área e comprimento de parede útil.
type Sala struct {
	Numero      int     `json:"numero"`
	Nome        string  `json:"nome"`
	AreaM2      float64 `json:"area_m2"`
	ParedeUtilM float64 `json:"parede_util_m"`
}

// Mostra é a exposição inteira: narrativa, salas e obras.
type Mostra struct {
	Titulo         string `json:"titulo"`
	Curadoria      string `json:"curadoria"`
	DataReferencia string `json:"data_referencia"`
	VisitantesHora int    `json:"visitantes_hora"`
	Salas          []Sala `json:"salas"`
	Obras          []Obra `json:"obras"`
}

// ObraNoPercurso é a obra já numerada na ordem de visita.
type ObraNoPercurso struct {
	Numero      int     `json:"numero"`
	ID          string  `json:"id"`
	Titulo      string  `json:"titulo"`
	Artista     string  `json:"artista"`
	Ano         int     `json:"ano"`
	Sala        int     `json:"sala"`
	NomeSala    string  `json:"nome_sala"`
	Parede      string  `json:"parede"`
	Posicao     int     `json:"posicao"`
	LarguraM    float64 `json:"largura_m"`
	Tema        string  `json:"tema"`
	TextoParede string  `json:"texto_parede"`
	Palavras    int     `json:"palavras_texto"`
	StatusTexto string  `json:"status_texto"`
}

// SalaResumo resume ocupação e capacidade de uma sala.
type SalaResumo struct {
	Numero         int     `json:"numero"`
	Nome           string  `json:"nome"`
	Obras          int     `json:"obras"`
	MetragemM      float64 `json:"metragem_m"`
	CapacidadeHora int     `json:"capacidade_hora"`
}

// Analise é o resultado completo da curadoria.
type Analise struct {
	Titulo          string           `json:"titulo"`
	Curadoria       string           `json:"curadoria"`
	DataReferencia  string           `json:"data_referencia"`
	TotalObras      int              `json:"total_obras"`
	TotalSalas      int              `json:"total_salas"`
	MetragemLinearM float64          `json:"metragem_linear_m"`
	TempoVisitaMin  float64          `json:"tempo_visita_min"`
	VisitantesHora  int              `json:"visitantes_hora"`
	CapacidadeHora  int              `json:"capacidade_hora"`
	FluxoPct        float64          `json:"fluxo_pct"`
	SalaGargalo     string           `json:"sala_gargalo"`
	Narrativa       []string         `json:"narrativa"`
	Salas           []SalaResumo     `json:"salas"`
	Percurso        []ObraNoPercurso `json:"percurso"`
	Alertas         []string         `json:"alertas"`
}

const respiroM = 0.6 // respiro mínimo entre obras vizinhas, em metros

func arredonda(v float64) float64 { return math.Round(v*10) / 10 }

func numero(v float64) string {
	return strings.Replace(fmt.Sprintf("%.1f", v), ".", ",", 1)
}

// TextoParedeSugerido escreve o texto de parede quando a obra não traz um.
func TextoParedeSugerido(o Obra, nomeSala string) string {
	return fmt.Sprintf("%s (%d), de %s, ancora o tema %s na sala %s. Repare no gesto inicial da peça e em como ela conversa com a obra seguinte do percurso: a mostra pede leitura lenta, um passo de cada vez, até o horizonte se abrir.",
		o.Titulo, o.Ano, o.Artista, o.Tema, nomeSala)
}

func statusTexto(palavras int) string {
	switch {
	case palavras < 18:
		return "curto"
	case palavras > 55:
		return "longo"
	default:
		return "ok"
	}
}

// Analisar valida a mostra e monta percurso, narrativa, textos e fluxo.
func Analisar(m Mostra) (Analise, error) {
	if strings.TrimSpace(m.Titulo) == "" {
		return Analise{}, fmt.Errorf("mostra sem título")
	}
	if len(m.Obras) == 0 {
		return Analise{}, fmt.Errorf("mostra sem obras")
	}
	if len(m.Salas) == 0 {
		return Analise{}, fmt.Errorf("mostra sem salas")
	}
	salasPorNumero := map[int]Sala{}
	for _, s := range m.Salas {
		if s.AreaM2 <= 0 {
			return Analise{}, fmt.Errorf("sala %d sem área", s.Numero)
		}
		salasPorNumero[s.Numero] = s
	}
	vistos := map[string]bool{}
	for _, o := range m.Obras {
		if o.ID == "" || vistos[o.ID] {
			return Analise{}, fmt.Errorf("obra com id vazio ou repetido: %q", o.ID)
		}
		vistos[o.ID] = true
		if _, ok := salasPorNumero[o.Sala]; !ok {
			return Analise{}, fmt.Errorf("obra %s em sala inexistente %d", o.ID, o.Sala)
		}
		if o.LarguraM <= 0 {
			return Analise{}, fmt.Errorf("obra %s sem largura", o.ID)
		}
	}

	obras := append([]Obra(nil), m.Obras...)
	sort.Slice(obras, func(i, j int) bool {
		if obras[i].Sala != obras[j].Sala {
			return obras[i].Sala < obras[j].Sala
		}
		if obras[i].Parede != obras[j].Parede {
			return obras[i].Parede < obras[j].Parede
		}
		if obras[i].Posicao != obras[j].Posicao {
			return obras[i].Posicao < obras[j].Posicao
		}
		return obras[i].ID < obras[j].ID
	})

	a := Analise{
		Titulo: m.Titulo, Curadoria: m.Curadoria, DataReferencia: m.DataReferencia,
		TotalObras: len(obras), TotalSalas: len(m.Salas), VisitantesHora: m.VisitantesHora,
		Alertas: []string{},
	}
	metragem := 0.0
	porSala := map[int]*SalaResumo{}
	ordemSalas := []int{}
	for _, s := range m.Salas {
		// Capacidade confortável: ~2 visitantes/hora por m² de sala.
		porSala[s.Numero] = &SalaResumo{Numero: s.Numero, Nome: s.Nome,
			CapacidadeHora: int(math.Round(s.AreaM2 * 2))}
		ordemSalas = append(ordemSalas, s.Numero)
	}
	sort.Ints(ordemSalas)
	porParede := map[string]float64{}
	temas := map[string]int{}

	for i, o := range obras {
		nomeSala := salasPorNumero[o.Sala].Nome
		texto := strings.TrimSpace(o.TextoParede)
		if texto == "" {
			texto = TextoParedeSugerido(o, nomeSala)
		}
		palavras := len(strings.Fields(texto))
		status := statusTexto(palavras)
		a.Percurso = append(a.Percurso, ObraNoPercurso{
			Numero: i + 1, ID: o.ID, Titulo: o.Titulo, Artista: o.Artista, Ano: o.Ano,
			Sala: o.Sala, NomeSala: nomeSala, Parede: o.Parede, Posicao: o.Posicao,
			LarguraM: o.LarguraM, Tema: o.Tema, TextoParede: texto,
			Palavras: palavras, StatusTexto: status,
		})
		metragem += o.LarguraM
		resumo := porSala[o.Sala]
		resumo.Obras++
		resumo.MetragemM += o.LarguraM
		porParede[fmt.Sprintf("%d-%s", o.Sala, o.Parede)] += o.LarguraM + respiroM
		temas[o.Tema]++
		if len(a.Narrativa) == 0 || a.Narrativa[len(a.Narrativa)-1] != o.Tema {
			a.Narrativa = append(a.Narrativa, o.Tema)
		}
		if status != "ok" {
			a.Alertas = append(a.Alertas, fmt.Sprintf("texto de parede %s na obra %d (%s): %d palavras (ideal 18–55)",
				status, i+1, o.Titulo, palavras))
		}
	}
	if len(obras) > 1 {
		metragem += respiroM * float64(len(obras)-1)
	}
	a.MetragemLinearM = arredonda(metragem)
	// 2,2 min por obra + 4 min de transição/leitura por sala.
	a.TempoVisitaMin = arredonda(2.2*float64(len(obras)) + 4*float64(len(m.Salas)))

	a.CapacidadeHora = 1 << 30
	for _, n := range ordemSalas {
		r := porSala[n]
		r.MetragemM = arredonda(r.MetragemM + respiroM*float64(maxInt(r.Obras-1, 0)))
		a.Salas = append(a.Salas, *r)
		if r.CapacidadeHora < a.CapacidadeHora {
			a.CapacidadeHora = r.CapacidadeHora
			a.SalaGargalo = r.Nome
		}
		if util := salasPorNumero[n].ParedeUtilM; util > 0 && r.MetragemM > util {
			a.Alertas = append(a.Alertas, fmt.Sprintf("sala %s pede %s m de parede, acima dos %s m úteis",
				r.Nome, numero(r.MetragemM), numero(util)))
		}
	}
	if a.CapacidadeHora > 0 && m.VisitantesHora > 0 {
		a.FluxoPct = arredonda(100 * float64(m.VisitantesHora) / float64(a.CapacidadeHora))
	}
	if a.FluxoPct > 85 {
		a.Alertas = append(a.Alertas, fmt.Sprintf("fluxo de %d visitantes/hora ocupa %s%% da capacidade; gargalo na sala %s — considere entrada escalonada",
			m.VisitantesHora, numero(a.FluxoPct), a.SalaGargalo))
	}
	for tema, n := range temas {
		if n > 4 {
			a.Alertas = append(a.Alertas, fmt.Sprintf("tema %q aparece em %d obras; a narrativa pode cansar", tema, n))
		}
	}
	sort.Strings(a.Alertas)
	return a, nil
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// LerMostra lê uma mostra JSON.
func LerMostra(dados []byte) (Mostra, error) {
	var m Mostra
	if err := json.Unmarshal(dados, &m); err != nil {
		return Mostra{}, fmt.Errorf("JSON inválido: %w", err)
	}
	return m, nil
}

// ResumoTexto é a saída legível da análise (demo e comando analisar).
func ResumoTexto(a Analise) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Mostra: %s (curadoria de %s, referência %s)\n", a.Titulo, a.Curadoria, a.DataReferencia)
	fmt.Fprintf(&b, "Obras: %d em %d salas · parede linear: %s m · visita estimada: %s min\n",
		a.TotalObras, a.TotalSalas, numero(a.MetragemLinearM), numero(a.TempoVisitaMin))
	fmt.Fprintf(&b, "Narrativa: %s\n", strings.Join(a.Narrativa, " → "))
	fmt.Fprintf(&b, "Fluxo: %d visitantes/hora de %d de capacidade (%s%%) · gargalo: %s\n",
		a.VisitantesHora, a.CapacidadeHora, numero(a.FluxoPct), a.SalaGargalo)
	b.WriteString("\nPercurso:\n")
	for _, o := range a.Percurso {
		fmt.Fprintf(&b, " %2d. [%s · parede %s] %s — %s (%d) · %s · texto %s (%d palavras)\n",
			o.Numero, o.NomeSala, o.Parede, o.Titulo, o.Artista, o.Ano, o.Tema, o.StatusTexto, o.Palavras)
	}
	b.WriteString("\nSalas:\n")
	for _, s := range a.Salas {
		fmt.Fprintf(&b, " - %s: %d obras, %s m de parede, capacidade %d/hora\n",
			s.Nome, s.Obras, numero(s.MetragemM), s.CapacidadeHora)
	}
	if len(a.Alertas) > 0 {
		b.WriteString("\nAlertas:\n")
		for _, alerta := range a.Alertas {
			fmt.Fprintf(&b, " ! %s\n", alerta)
		}
	} else {
		b.WriteString("\nSem alertas: percurso, textos e fluxo em equilíbrio.\n")
	}
	return b.String()
}
