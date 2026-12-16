package main

import (
	"fmt"
	"strings"
)

func esc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

// PlantaSVG desenha a planta da galeria: salas como paredes grossas, obras
// numeradas encostadas nas paredes e o percurso em linha tracejada.
// Determinístico byte a byte para a mesma mostra.
func PlantaSVG(m Mostra, a Analise) string {
	const W, H = 980, 640
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", W, H, W, H)
	b.WriteString(`<rect width="980" height="640" fill="#f4efe2"/>` + "\n")
	// grade de papel milimetrado
	for x := 0; x <= W; x += 28 {
		fmt.Fprintf(&b, `<line x1="%d" y1="0" x2="%d" y2="%d" stroke="#e2d9c4" stroke-width="1"/>`+"\n", x, x, H)
	}
	for y := 0; y <= H; y += 28 {
		fmt.Fprintf(&b, `<line x1="0" y1="%d" x2="%d" y2="%d" stroke="#e2d9c4" stroke-width="1"/>`+"\n", y, W, y)
	}
	fmt.Fprintf(&b, `<text x="36" y="52" font-family="Georgia,serif" font-size="30" fill="#26303a">%s</text>`+"\n", esc(a.Titulo))
	fmt.Fprintf(&b, `<text x="36" y="80" font-family="monospace" font-size="14" fill="#6b6250">planta do percurso · %d obras · %s m de parede · visita de %s min · fluxo %s%%</text>`+"\n",
		a.TotalObras, numero(a.MetragemLinearM), numero(a.TempoVisitaMin), numero(a.FluxoPct))

	n := len(a.Salas)
	if n == 0 {
		n = 1
	}
	margem, topo, altura := 36.0, 110.0, 400.0
	larguraSala := (float64(W) - 2*margem - 24*float64(n-1)) / float64(n)
	salaX := map[int]float64{}
	for i, s := range a.Salas {
		x := margem + float64(i)*(larguraSala+24)
		salaX[s.Numero] = x
		fmt.Fprintf(&b, `<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="#fbf8ef" stroke="#26303a" stroke-width="7"/>`+"\n",
			x, topo, larguraSala, altura)
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" text-anchor="middle" font-family="Georgia,serif" font-size="19" fill="#26303a">%s</text>`+"\n",
			x+larguraSala/2, topo+34, esc(s.Nome))
		// vão de porta na parede de baixo
		fmt.Fprintf(&b, `<rect x="%.0f" y="%.0f" width="44" height="9" fill="#f4efe2"/>`+"\n", x+larguraSala/2-22, topo+altura-4)
	}

	// posição de cada obra encostada na sua parede
	type ponto struct{ x, y float64 }
	pontos := map[int]ponto{}
	contagem := map[string]int{}
	totalParede := map[string]int{}
	for _, o := range a.Percurso {
		totalParede[fmt.Sprintf("%d-%s", o.Sala, o.Parede)]++
	}
	for _, o := range a.Percurso {
		chave := fmt.Sprintf("%d-%s", o.Sala, o.Parede)
		idx := contagem[chave]
		contagem[chave]++
		frac := float64(idx+1) / float64(totalParede[chave]+1)
		x0 := salaX[o.Sala]
		var p ponto
		switch o.Parede {
		case "B":
			p = ponto{x0 + frac*larguraSala, topo + altura - 34}
		case "C":
			p = ponto{x0 + 34, topo + frac*altura}
		case "D":
			p = ponto{x0 + larguraSala - 34, topo + frac*altura}
		default: // parede A, a de cima
			p = ponto{x0 + frac*larguraSala, topo + 62}
		}
		pontos[o.Numero] = p
	}

	// percurso tracejado ligando as obras na ordem de visita
	b.WriteString(`<polyline fill="none" stroke="#b3402e" stroke-width="2.5" stroke-dasharray="7 6" points="`)
	for i, o := range a.Percurso {
		if i > 0 {
			b.WriteString(" ")
		}
		p := pontos[o.Numero]
		fmt.Fprintf(&b, "%.0f,%.0f", p.x, p.y)
	}
	b.WriteString(`"/>` + "\n")
	for _, o := range a.Percurso {
		p := pontos[o.Numero]
		fmt.Fprintf(&b, `<circle cx="%.0f" cy="%.0f" r="16" fill="#fdf6e3" stroke="#26303a" stroke-width="2.5"/>`+"\n", p.x, p.y)
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" text-anchor="middle" font-family="monospace" font-size="14" fill="#26303a">%d</text>`+"\n", p.x, p.y+5, o.Numero)
	}
	// entrada e saída
	if len(a.Percurso) > 0 {
		p := pontos[a.Percurso[0].Numero]
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" text-anchor="middle" font-family="monospace" font-size="12" fill="#b3402e">ENTRADA →</text>`+"\n", p.x, p.y-26)
		q := pontos[a.Percurso[len(a.Percurso)-1].Numero]
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" text-anchor="middle" font-family="monospace" font-size="12" fill="#b3402e">← SAÍDA</text>`+"\n", q.x, q.y+38)
	}
	// legenda narrativa + medidor de fluxo
	fmt.Fprintf(&b, `<text x="36" y="556" font-family="Georgia,serif" font-size="17" fill="#26303a">Narrativa: %s</text>`+"\n", esc(strings.Join(a.Narrativa, " → ")))
	barra := a.FluxoPct
	if barra > 100 {
		barra = 100
	}
	b.WriteString(`<rect x="36" y="576" width="420" height="16" fill="#e8dfc9" stroke="#26303a"/>` + "\n")
	fmt.Fprintf(&b, `<rect x="36" y="576" width="%.0f" height="16" fill="#b3402e"/>`+"\n", 420*barra/100)
	fmt.Fprintf(&b, `<text x="468" y="590" font-family="monospace" font-size="13" fill="#26303a">fluxo %d/%d visitantes/hora · gargalo: %s</text>`+"\n",
		a.VisitantesHora, a.CapacidadeHora, esc(a.SalaGargalo))
	b.WriteString("</svg>\n")
	return b.String()
}
