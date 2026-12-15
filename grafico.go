package main

import (
	"fmt"
	"html"
	"strings"
)

// graficoSVG: custo e remessas por transportadora na demo.
// Determinístico byte a byte (sem relógio, sem aleatoriedade).
func graficoSVG() string {
	res := resultadoDemo()
	cores := []string{"#b3541e", "#2e6b4f", "#31597f", "#8a6d1f"}
	maxCusto := 1.0
	for _, r := range res.Resumo {
		if r.CustoTotal > maxCusto {
			maxCusto = r.CustoTotal
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="420" viewBox="0 0 820 420">` + "\n")
	b.WriteString(`<rect width="820" height="420" fill="#f3e7cf"/>` + "\n")
	b.WriteString(`<text x="36" y="48" font-family="Georgia,serif" font-size="26" fill="#4a3220">Ponte de Entregas — custo por transportadora (demo)</text>` + "\n")
	b.WriteString(fmt.Sprintf(`<text x="36" y="76" font-family="monospace" font-size="14" fill="#7a5c3d">%d remessas · custo total R$ %.2f · origem CEP %s · %s</text>`+"\n",
		res.TotalRemessas, res.CustoTotal, res.OrigemCEP, res.DataReferencia))
	y := 120
	for i, r := range res.Resumo {
		largura := int(520 * r.CustoTotal / maxCusto)
		if largura < 4 {
			largura = 4
		}
		b.WriteString(fmt.Sprintf(`<text x="36" y="%d" font-family="monospace" font-size="15" fill="#4a3220">%s</text>`+"\n",
			y+20, html.EscapeString(r.Transportadora)))
		b.WriteString(fmt.Sprintf(`<rect x="220" y="%d" width="%d" height="30" fill="%s" stroke="#4a3220" stroke-dasharray="5 3"/>`+"\n",
			y, largura, cores[i%len(cores)]))
		b.WriteString(fmt.Sprintf(`<text x="%d" y="%d" font-family="monospace" font-size="14" fill="#4a3220">R$ %.2f · %d remessa(s) · %.3f kg</text>`+"\n",
			230+largura, y+20, r.CustoTotal, r.Remessas, r.PesoFaturadoKg))
		y += 64
	}
	b.WriteString(fmt.Sprintf(`<text x="36" y="%d" font-family="monospace" font-size="13" fill="#7a5c3d">fila: prazo mais curto primeiro · peso faturado = máx(real, cubado)</text>`+"\n", y+16))
	b.WriteString("</svg>\n")
	return b.String()
}
