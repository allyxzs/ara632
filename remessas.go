package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// ARA 632 · Ponte de Entregas
// Transforma pedidos locais (JSON/CSV) em remessas por transportadora:
// peso cubado, região pelo CEP, custo/prazo por tabela de tarifas
// configurável, etiquetas, resumo e fila de postagem ordenada.
// Nenhuma conexão externa é feita: URL/credencial declaradas pelo usuário
// só aparecem (mascaradas) no plano de envio.

type Tarifa struct {
	Base      float64 `json:"base"`
	PorKg     float64 `json:"por_kg"`
	PrazoDias int     `json:"prazo_dias"`
}

type Transportadora struct {
	Nome           string  `json:"nome"`
	URL            string  `json:"url,omitempty"`
	Credencial     string  `json:"credencial,omitempty"`
	DivisorCubagem float64 `json:"divisor_cubagem,omitempty"`
	PesoMaxKg      float64 `json:"peso_max_kg,omitempty"`
	DimensaoMaxCm  float64 `json:"dimensao_max_cm,omitempty"`
	// Tarifas por faixa: "local" (mesmo 1º dígito de CEP da origem),
	// "vizinha" (região de CEP limítrofe) e "nacional" (demais).
	Tarifas map[string]Tarifa `json:"tarifas,omitempty"`
}

type Pedido struct {
	ID                      string  `json:"id"`
	Destinatario            string  `json:"destinatario"`
	CEP                     string  `json:"cep"`
	Cidade                  string  `json:"cidade,omitempty"`
	UF                      string  `json:"uf,omitempty"`
	PesoKg                  float64 `json:"peso_kg"`
	AlturaCm                float64 `json:"altura_cm"`
	LarguraCm               float64 `json:"largura_cm"`
	ComprimentoCm           float64 `json:"comprimento_cm"`
	ValorDeclarado          float64 `json:"valor_declarado,omitempty"`
	Prioridade              string  `json:"prioridade,omitempty"` // "normal" | "urgente"
	PrazoMaxDias            int     `json:"prazo_max_dias,omitempty"`
	TransportadoraPreferida string  `json:"transportadora_preferida,omitempty"`
}

type Entrada struct {
	DataReferencia   string           `json:"data_referencia,omitempty"`
	OrigemCEP        string           `json:"origem_cep,omitempty"`
	SeguroPercentual float64          `json:"seguro_percentual,omitempty"`
	Transportadoras  []Transportadora `json:"transportadoras,omitempty"`
	Pedidos          []Pedido         `json:"pedidos"`
}

type Cotacao struct {
	Transportadora string  `json:"transportadora"`
	PesoCubadoKg   float64 `json:"peso_cubado_kg"`
	PesoFaturadoKg float64 `json:"peso_faturado_kg"`
	Faixa          string  `json:"faixa"`
	Custo          float64 `json:"custo"`
	PrazoDias      int     `json:"prazo_dias"`
	Elegivel       bool    `json:"elegivel"`
	Motivo         string  `json:"motivo,omitempty"`
}

type Remessa struct {
	PosicaoFila    int       `json:"posicao_fila"`
	PedidoID       string    `json:"pedido_id"`
	Destinatario   string    `json:"destinatario"`
	CEP            string    `json:"cep"`
	Cidade         string    `json:"cidade,omitempty"`
	UF             string    `json:"uf,omitempty"`
	Regiao         string    `json:"regiao"`
	Transportadora string    `json:"transportadora"`
	PesoRealKg     float64   `json:"peso_real_kg"`
	PesoCubadoKg   float64   `json:"peso_cubado_kg"`
	PesoFaturadoKg float64   `json:"peso_faturado_kg"`
	Custo          float64   `json:"custo"`
	PrazoDias      int       `json:"prazo_dias"`
	DataPrevista   string    `json:"data_prevista"`
	Etiqueta       string    `json:"etiqueta"`
	Cotacoes       []Cotacao `json:"cotacoes"`
}

type Rejeitado struct {
	PedidoID string `json:"pedido_id"`
	Motivo   string `json:"motivo"`
}

type ResumoTransportadora struct {
	Transportadora string  `json:"transportadora"`
	Remessas       int     `json:"remessas"`
	PesoFaturadoKg float64 `json:"peso_faturado_kg"`
	CustoTotal     float64 `json:"custo_total"`
	IntegracaoURL  string  `json:"integracao_url,omitempty"`
	Credencial     string  `json:"credencial_mascarada,omitempty"`
	Envio          string  `json:"envio"`
}

type Resultado struct {
	Agente         string                 `json:"agente"`
	DataReferencia string                 `json:"data_referencia"`
	OrigemCEP      string                 `json:"origem_cep"`
	Fila           []Remessa              `json:"fila_postagem"`
	Rejeitados     []Rejeitado            `json:"rejeitados"`
	Resumo         []ResumoTransportadora `json:"resumo_por_transportadora"`
	TotalRemessas  int                    `json:"total_remessas"`
	CustoTotal     float64                `json:"custo_total"`
}

func transportadorasPadrao() []Transportadora {
	return []Transportadora{
		{Nome: "Linha Leve", DivisorCubagem: 6000, PesoMaxKg: 30, DimensaoMaxCm: 100,
			Tarifas: map[string]Tarifa{"local": {12, 2.5, 2}, "vizinha": {18, 4, 4}, "nacional": {28, 6.5, 7}}},
		{Nome: "Rota Nacional", DivisorCubagem: 5000, PesoMaxKg: 50, DimensaoMaxCm: 150,
			Tarifas: map[string]Tarifa{"local": {14, 3.2, 1}, "vizinha": {22, 5, 3}, "nacional": {34, 8, 5}}},
		{Nome: "Carga Sul", DivisorCubagem: 4000, PesoMaxKg: 100, DimensaoMaxCm: 200,
			Tarifas: map[string]Tarifa{"local": {20, 1.8, 3}, "vizinha": {26, 3, 5}, "nacional": {40, 3.5, 8}}},
	}
}

var regioesCEP = map[byte]string{
	'0': "SP capital e Grande SP", '1': "Interior de SP", '2': "RJ e ES",
	'3': "MG", '4': "BA e SE", '5': "PE, AL, PB e RN",
	'6': "CE, PI, MA, PA, AP, AM, RR e AC", '7': "DF, GO, TO, MT, MS e RO",
	'8': "PR e SC", '9': "RS",
}

// normalizarCEP aceita "01310-100" ou "01310100"; devolve 8 dígitos.
func normalizarCEP(s string) (string, error) {
	d := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
	if len(d) != 8 {
		return "", fmt.Errorf("CEP inválido %q: esperados 8 dígitos", s)
	}
	return d, nil
}

func formatarCEP(d string) string { return d[:5] + "-" + d[5:] }

// pesoCubado: (C × L × A em cm) / divisor (padrão rodoviário 6000).
func pesoCubado(p Pedido, divisor float64) float64 {
	if divisor <= 0 {
		divisor = 6000
	}
	return arred3(p.ComprimentoCm * p.LarguraCm * p.AlturaCm / divisor)
}

// Vizinhança entre regiões de CEP (o 1º dígito não é distância linear:
// SP 0 faz divisa com RJ/ES 2, MG 3 e PR/SC 8, por exemplo).
var vizinhasCEP = map[byte]string{
	'0': "1238", '1': "02378", '2': "0134", '3': "01247", '4': "23567",
	'5': "46", '6': "457", '7': "13468", '8': "0179", '9': "8",
}

func faixa(origem, destino string) string {
	if origem[0] == destino[0] {
		return "local"
	}
	if strings.ContainsRune(vizinhasCEP[origem[0]], rune(destino[0])) {
		return "vizinha"
	}
	return "nacional"
}

func mascarar(segredo string) string {
	if segredo == "" {
		return ""
	}
	if len(segredo) <= 4 {
		return "••••"
	}
	return "••••" + segredo[len(segredo)-4:]
}

func arred2(v float64) float64 { return math.Round(v*100) / 100 }
func arred3(v float64) float64 { return math.Round(v*1000) / 1000 }

// completarTransportadora preenche limites/tarifas que faltam com os padrões
// de uma transportadora de mesmo nome, ou com padrões genéricos.
func completarTransportadora(t Transportadora) Transportadora {
	padrao := Transportadora{DivisorCubagem: 6000, PesoMaxKg: 30, DimensaoMaxCm: 100,
		Tarifas: map[string]Tarifa{"local": {15, 3, 2}, "vizinha": {22, 5, 4}, "nacional": {32, 7, 7}}}
	for _, p := range transportadorasPadrao() {
		if strings.EqualFold(p.Nome, t.Nome) {
			padrao = p
			break
		}
	}
	if t.DivisorCubagem <= 0 {
		t.DivisorCubagem = padrao.DivisorCubagem
	}
	if t.PesoMaxKg <= 0 {
		t.PesoMaxKg = padrao.PesoMaxKg
	}
	if t.DimensaoMaxCm <= 0 {
		t.DimensaoMaxCm = padrao.DimensaoMaxCm
	}
	if t.Tarifas == nil {
		t.Tarifas = map[string]Tarifa{}
	}
	for faixaNome, tarifa := range padrao.Tarifas {
		if _, ok := t.Tarifas[faixaNome]; !ok {
			t.Tarifas[faixaNome] = tarifa
		}
	}
	return t
}

func validarPedido(p Pedido) error {
	if strings.TrimSpace(p.ID) == "" {
		return fmt.Errorf("pedido sem id")
	}
	if _, err := normalizarCEP(p.CEP); err != nil {
		return err
	}
	if p.PesoKg <= 0 {
		return fmt.Errorf("peso_kg deve ser positivo (veio %v)", p.PesoKg)
	}
	if p.AlturaCm <= 0 || p.LarguraCm <= 0 || p.ComprimentoCm <= 0 {
		return fmt.Errorf("dimensões altura/largura/comprimento devem ser positivas")
	}
	if p.ValorDeclarado < 0 {
		return fmt.Errorf("valor_declarado não pode ser negativo")
	}
	return nil
}

func cotar(p Pedido, t Transportadora, origemCEP string, seguroPct float64) Cotacao {
	destino, _ := normalizarCEP(p.CEP)
	cubado := pesoCubado(p, t.DivisorCubagem)
	faturado := arred3(math.Max(p.PesoKg, cubado))
	f := faixa(origemCEP, destino)
	tarifa := t.Tarifas[f]
	c := Cotacao{Transportadora: t.Nome, PesoCubadoKg: cubado, PesoFaturadoKg: faturado,
		Faixa: f, PrazoDias: tarifa.PrazoDias, Elegivel: true}
	maiorDim := math.Max(p.AlturaCm, math.Max(p.LarguraCm, p.ComprimentoCm))
	switch {
	case faturado > t.PesoMaxKg:
		c.Elegivel, c.Motivo = false, fmt.Sprintf("peso faturado %.3f kg acima do limite de %.0f kg", faturado, t.PesoMaxKg)
	case maiorDim > t.DimensaoMaxCm:
		c.Elegivel, c.Motivo = false, fmt.Sprintf("maior dimensão %.0f cm acima do limite de %.0f cm", maiorDim, t.DimensaoMaxCm)
	case p.PrazoMaxDias > 0 && tarifa.PrazoDias > p.PrazoMaxDias:
		c.Elegivel, c.Motivo = false, fmt.Sprintf("prazo de %d dias acima do máximo de %d", tarifa.PrazoDias, p.PrazoMaxDias)
	}
	seguro := p.ValorDeclarado * seguroPct / 100
	c.Custo = arred2(tarifa.Base + tarifa.PorKg*faturado + seguro)
	return c
}

// escolher: urgente = menor prazo (desempate custo); normal = menor custo
// (desempate prazo). Preferida elegível vence sempre.
func escolher(p Pedido, cotacoes []Cotacao) (Cotacao, bool) {
	var elegiveis []Cotacao
	for _, c := range cotacoes {
		if !c.Elegivel {
			continue
		}
		if p.TransportadoraPreferida != "" && strings.EqualFold(c.Transportadora, p.TransportadoraPreferida) {
			return c, true
		}
		elegiveis = append(elegiveis, c)
	}
	if len(elegiveis) == 0 {
		return Cotacao{}, false
	}
	sort.SliceStable(elegiveis, func(i, j int) bool {
		a, b := elegiveis[i], elegiveis[j]
		if strings.EqualFold(p.Prioridade, "urgente") {
			if a.PrazoDias != b.PrazoDias {
				return a.PrazoDias < b.PrazoDias
			}
			return a.Custo < b.Custo
		}
		if a.Custo != b.Custo {
			return a.Custo < b.Custo
		}
		return a.PrazoDias < b.PrazoDias
	})
	return elegiveis[0], true
}

// etiqueta: código determinístico PREFIXO + sequência + dígito verificador.
func etiqueta(transportadora string, seq int) string {
	prefixo := ""
	for _, palavra := range strings.Fields(strings.ToUpper(transportadora)) {
		prefixo += string(palavra[0])
		if len(prefixo) == 2 {
			break
		}
	}
	for len(prefixo) < 2 {
		prefixo += "X"
	}
	base := fmt.Sprintf("%s%06d", prefixo, seq)
	soma := 0
	for i, r := range base {
		soma += int(r) * (i + 1)
	}
	return fmt.Sprintf("%s-%dBR", base, soma%10)
}

func somarDias(data string, dias int) string {
	// data no formato AAAA-MM-DD; soma dias corridos sem depender do relógio.
	var a, m, d int
	if _, err := fmt.Sscanf(data, "%d-%d-%d", &a, &m, &d); err != nil {
		return data
	}
	// conversão civil <-> dias (algoritmo de Howard Hinnant)
	diasCivil := func(y, mo, da int) int {
		if mo <= 2 {
			y--
		}
		era := y / 400
		yoe := y - era*400
		mp := (mo + 9) % 12
		doy := (153*mp+2)/5 + da - 1
		doe := yoe*365 + yoe/4 - yoe/100 + doy
		return era*146097 + doe - 719468
	}
	z := diasCivil(a, m, d) + dias + 719468
	era := z / 146097
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	y := yoe + era*400
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	da := doy - (153*mp+2)/5 + 1
	mo := mp + 3
	if mp >= 10 {
		mo = mp - 9
	}
	if mo <= 2 {
		y++
	}
	return fmt.Sprintf("%04d-%02d-%02d", y, mo, da)
}

func processar(e Entrada) (Resultado, error) {
	if len(e.Pedidos) == 0 {
		return Resultado{}, fmt.Errorf("nenhum pedido na entrada")
	}
	origem := "01310100"
	if e.OrigemCEP != "" {
		var err error
		if origem, err = normalizarCEP(e.OrigemCEP); err != nil {
			return Resultado{}, fmt.Errorf("origem: %w", err)
		}
	}
	data := e.DataReferencia
	if data == "" {
		data = "2026-12-15"
	}
	seguro := e.SeguroPercentual
	if seguro == 0 {
		seguro = 1 // 1% do valor declarado, padrão
	}
	transps := e.Transportadoras
	if len(transps) == 0 {
		transps = transportadorasPadrao()
	}
	for i := range transps {
		transps[i] = completarTransportadora(transps[i])
	}

	res := Resultado{Agente: "ara632", DataReferencia: data, OrigemCEP: formatarCEP(origem),
		Fila: []Remessa{}, Rejeitados: []Rejeitado{}}
	seqPorTransp := map[string]int{}
	for _, p := range e.Pedidos {
		if err := validarPedido(p); err != nil {
			id := p.ID
			if id == "" {
				id = "(sem id)"
			}
			res.Rejeitados = append(res.Rejeitados, Rejeitado{id, err.Error()})
			continue
		}
		cotacoes := make([]Cotacao, 0, len(transps))
		for _, t := range transps {
			cotacoes = append(cotacoes, cotar(p, t, origem, seguro))
		}
		escolhida, ok := escolher(p, cotacoes)
		if !ok {
			motivos := []string{}
			for _, c := range cotacoes {
				motivos = append(motivos, c.Transportadora+": "+c.Motivo)
			}
			res.Rejeitados = append(res.Rejeitados, Rejeitado{p.ID,
				"nenhuma transportadora elegível (" + strings.Join(motivos, "; ") + ")"})
			continue
		}
		seqPorTransp[escolhida.Transportadora]++
		cep, _ := normalizarCEP(p.CEP)
		res.Fila = append(res.Fila, Remessa{
			PedidoID: p.ID, Destinatario: p.Destinatario, CEP: formatarCEP(cep),
			Cidade: p.Cidade, UF: p.UF, Regiao: regioesCEP[cep[0]],
			Transportadora: escolhida.Transportadora, PesoRealKg: p.PesoKg,
			PesoCubadoKg: escolhida.PesoCubadoKg, PesoFaturadoKg: escolhida.PesoFaturadoKg,
			Custo: escolhida.Custo, PrazoDias: escolhida.PrazoDias,
			DataPrevista: somarDias(data, escolhida.PrazoDias),
			Etiqueta:     etiqueta(escolhida.Transportadora, seqPorTransp[escolhida.Transportadora]),
			Cotacoes:     cotacoes,
		})
	}
	// Fila de postagem: prazo mais curto primeiro, depois transportadora e id.
	sort.SliceStable(res.Fila, func(i, j int) bool {
		a, b := res.Fila[i], res.Fila[j]
		if a.PrazoDias != b.PrazoDias {
			return a.PrazoDias < b.PrazoDias
		}
		if a.Transportadora != b.Transportadora {
			return a.Transportadora < b.Transportadora
		}
		return a.PedidoID < b.PedidoID
	})
	porTransp := map[string]*ResumoTransportadora{}
	for i := range res.Fila {
		r := &res.Fila[i]
		r.PosicaoFila = i + 1
		res.CustoTotal = arred2(res.CustoTotal + r.Custo)
		if porTransp[r.Transportadora] == nil {
			porTransp[r.Transportadora] = &ResumoTransportadora{Transportadora: r.Transportadora,
				Envio: "não enviado — plano local; envio externo só com URL/credencial declaradas por você"}
			for _, t := range transps {
				if t.Nome == r.Transportadora {
					porTransp[r.Transportadora].IntegracaoURL = t.URL
					porTransp[r.Transportadora].Credencial = mascarar(t.Credencial)
				}
			}
		}
		porTransp[r.Transportadora].Remessas++
		porTransp[r.Transportadora].PesoFaturadoKg = arred3(porTransp[r.Transportadora].PesoFaturadoKg + r.PesoFaturadoKg)
		porTransp[r.Transportadora].CustoTotal = arred2(porTransp[r.Transportadora].CustoTotal + r.Custo)
	}
	res.TotalRemessas = len(res.Fila)
	for _, t := range transps { // ordem estável: a da configuração
		if r, ok := porTransp[t.Nome]; ok {
			res.Resumo = append(res.Resumo, *r)
		}
	}
	if res.Resumo == nil {
		res.Resumo = []ResumoTransportadora{}
	}
	return res, nil
}

func analisarJSON(dados []byte) (Resultado, error) {
	var e Entrada
	dec := json.NewDecoder(strings.NewReader(string(dados)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		return Resultado{}, fmt.Errorf("JSON inválido: %w", err)
	}
	return processar(e)
}

// analisarCSV: cabeçalho obrigatório; separador ; ou , detectado;
// decimais com vírgula aceitos quando o separador é ;.
func analisarCSV(dados []byte) (Resultado, error) {
	texto := strings.TrimSpace(string(dados))
	if texto == "" {
		return Resultado{}, fmt.Errorf("CSV vazio")
	}
	sep := ','
	primeira := strings.SplitN(texto, "\n", 2)[0]
	if strings.Contains(primeira, ";") {
		sep = ';'
	}
	leitor := csv.NewReader(strings.NewReader(texto))
	leitor.Comma = sep
	leitor.TrimLeadingSpace = true
	linhas, err := leitor.ReadAll()
	if err != nil {
		return Resultado{}, fmt.Errorf("CSV inválido: %w", err)
	}
	if len(linhas) < 2 {
		return Resultado{}, fmt.Errorf("CSV sem linhas de pedidos")
	}
	col := map[string]int{}
	for i, nome := range linhas[0] {
		col[strings.ToLower(strings.TrimSpace(nome))] = i
	}
	for _, obrig := range []string{"id", "destinatario", "cep", "peso_kg", "altura_cm", "largura_cm", "comprimento_cm"} {
		if _, ok := col[obrig]; !ok {
			return Resultado{}, fmt.Errorf("CSV sem a coluna obrigatória %q", obrig)
		}
	}
	num := func(linha []string, nome string) float64 {
		i, ok := col[nome]
		if !ok || i >= len(linha) {
			return 0
		}
		v, _ := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(linha[i]), ",", "."), 64)
		return v
	}
	txt := func(linha []string, nome string) string {
		if i, ok := col[nome]; ok && i < len(linha) {
			return strings.TrimSpace(linha[i])
		}
		return ""
	}
	e := Entrada{}
	for _, linha := range linhas[1:] {
		if len(linha) == 0 || strings.TrimSpace(strings.Join(linha, "")) == "" {
			continue
		}
		prazo, _ := strconv.Atoi(txt(linha, "prazo_max_dias"))
		e.Pedidos = append(e.Pedidos, Pedido{
			ID: txt(linha, "id"), Destinatario: txt(linha, "destinatario"), CEP: txt(linha, "cep"),
			Cidade: txt(linha, "cidade"), UF: txt(linha, "uf"),
			PesoKg: num(linha, "peso_kg"), AlturaCm: num(linha, "altura_cm"),
			LarguraCm: num(linha, "largura_cm"), ComprimentoCm: num(linha, "comprimento_cm"),
			ValorDeclarado: num(linha, "valor_declarado"), Prioridade: txt(linha, "prioridade"),
			PrazoMaxDias: prazo, TransportadoraPreferida: txt(linha, "transportadora_preferida"),
		})
	}
	return processar(e)
}

func analisarArquivo(nome string, dados []byte) (Resultado, error) {
	if strings.HasSuffix(strings.ToLower(nome), ".csv") {
		return analisarCSV(dados)
	}
	return analisarJSON(dados)
}

// etiquetasTexto: bloco imprimível, uma etiqueta por remessa, na ordem da fila.
func etiquetasTexto(res Resultado) string {
	var b strings.Builder
	for _, r := range res.Fila {
		fmt.Fprintf(&b, "┌────────────────────────────────────────┐\n")
		fmt.Fprintf(&b, "│ %-38s │\n", r.Transportadora+" · "+r.Etiqueta)
		fmt.Fprintf(&b, "│ Para: %-32s │\n", truncar(r.Destinatario, 32))
		fmt.Fprintf(&b, "│ CEP %s · %s\n", r.CEP, truncar(r.Regiao, 24))
		fmt.Fprintf(&b, "│ Peso faturado %.3f kg · prazo %d dia(s) · R$ %.2f\n",
			r.PesoFaturadoKg, r.PrazoDias, r.Custo)
		fmt.Fprintf(&b, "│ Postagem nº %d · previsão %s\n", r.PosicaoFila, r.DataPrevista)
		fmt.Fprintf(&b, "└────────────────────────────────────────┘\n")
	}
	return b.String()
}

func truncar(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
