package main

import (
	"os"
	"strings"
	"testing"
)

func TestPesoCubado(t *testing.T) {
	p := Pedido{PesoKg: 4.5, AlturaCm: 30, LarguraCm: 40, ComprimentoCm: 50}
	if got := pesoCubado(p, 6000); got != 10 {
		t.Fatalf("cubado divisor 6000 = %v, esperado 10", got)
	}
	if got := pesoCubado(p, 5000); got != 12 {
		t.Fatalf("cubado divisor 5000 = %v, esperado 12", got)
	}
	if got := pesoCubado(p, 0); got != 10 {
		t.Fatalf("divisor 0 deve cair no padrão 6000, veio %v", got)
	}
}

func TestCEP(t *testing.T) {
	if d, err := normalizarCEP("01310-100"); err != nil || d != "01310100" {
		t.Fatalf("normalizarCEP = %q, %v", d, err)
	}
	for _, invalido := range []string{"123", "", "0131010", "013101000"} {
		if _, err := normalizarCEP(invalido); err == nil {
			t.Fatalf("CEP %q deveria ser inválido", invalido)
		}
	}
	if faixa("01310100", "01999999") != "local" || faixa("01310100", "20040020") != "vizinha" ||
		faixa("01310100", "30130010") != "vizinha" || faixa("01310100", "90010150") != "nacional" {
		t.Fatal("faixas de CEP incorretas")
	}
}

func TestEscolhaMenorCustoEUrgente(t *testing.T) {
	res := resultadoDemo()
	porID := map[string]Remessa{}
	for _, r := range res.Fila {
		porID[r.PedidoID] = r
	}
	// P-1001 local: Linha Leve 12+2,5×1,2+1,50 = 16,50 é a mais barata.
	if r := porID["P-1001"]; r.Transportadora != "Linha Leve" || r.Custo != 16.50 {
		t.Fatalf("P-1001 = %+v", r)
	}
	// P-1003 urgente com prazo máx. 3: só Rota Nacional (vizinha, 3 dias) serve.
	if r := porID["P-1003"]; r.Transportadora != "Rota Nacional" || r.PrazoDias != 3 {
		t.Fatalf("P-1003 = %+v", r)
	}
	// P-1004 pesado: Carga Sul cobra menos por kg apesar do cubado maior.
	if r := porID["P-1004"]; r.Transportadora != "Carga Sul" {
		t.Fatalf("P-1004 deveria ir de Carga Sul: %+v", r)
	}
}

func TestCustoComSeguroEPesoFaturado(t *testing.T) {
	p := Pedido{ID: "X", CEP: "01310100", PesoKg: 1, AlturaCm: 10, LarguraCm: 20, ComprimentoCm: 30, ValorDeclarado: 200}
	c := cotar(p, completarTransportadora(Transportadora{Nome: "Linha Leve"}), "01310100", 1)
	// cubado = 6000/6000 = 1 kg; custo = 12 + 2,5×1 + 2 (1% de 200) = 16,50
	if c.PesoFaturadoKg != 1 || c.Custo != 16.50 || !c.Elegivel {
		t.Fatalf("cotação = %+v", c)
	}
}

func TestLimitesRejeitam(t *testing.T) {
	e := Entrada{Pedidos: []Pedido{
		{ID: "PESADO", CEP: "01310100", PesoKg: 500, AlturaCm: 10, LarguraCm: 10, ComprimentoCm: 10},
		{ID: "LONGO", CEP: "01310100", PesoKg: 1, AlturaCm: 10, LarguraCm: 10, ComprimentoCm: 300},
		{ID: "SEMCEP", CEP: "123", PesoKg: 1, AlturaCm: 10, LarguraCm: 10, ComprimentoCm: 10},
	}}
	res, err := processar(e)
	if err != nil {
		t.Fatal(err)
	}
	if res.TotalRemessas != 0 || len(res.Rejeitados) != 3 {
		t.Fatalf("esperava 0 remessas e 3 rejeitados: %+v", res)
	}
}

func TestFilaOrdenadaEEtiquetas(t *testing.T) {
	res := resultadoDemo()
	if res.TotalRemessas != 5 || len(res.Rejeitados) != 1 || res.Rejeitados[0].PedidoID != "P-1006" {
		t.Fatalf("demo: %+v", res)
	}
	for i := 1; i < len(res.Fila); i++ {
		if res.Fila[i-1].PrazoDias > res.Fila[i].PrazoDias {
			t.Fatal("fila fora de ordem de prazo")
		}
		if res.Fila[i].PosicaoFila != i+1 {
			t.Fatal("posição da fila incorreta")
		}
	}
	et := etiquetasTexto(res)
	if !strings.Contains(et, res.Fila[0].Etiqueta) || strings.Count(et, "┌") != 5 {
		t.Fatalf("etiquetas inesperadas:\n%s", et)
	}
	if etiqueta("Linha Leve", 1) != etiqueta("Linha Leve", 1) {
		t.Fatal("etiqueta não determinística")
	}
}

func TestPreferidaEMascaramento(t *testing.T) {
	e := Entrada{
		Transportadoras: []Transportadora{{Nome: "Carga Sul", URL: "https://exemplo.invalid/x", Credencial: "segredo-4321"}},
		Pedidos: []Pedido{{ID: "P1", Destinatario: "Ana", CEP: "01310100", PesoKg: 1,
			AlturaCm: 10, LarguraCm: 10, ComprimentoCm: 10, TransportadoraPreferida: "Carga Sul"}},
	}
	res, err := processar(e)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Resumo) != 1 || res.Resumo[0].Credencial != "••••4321" {
		t.Fatalf("credencial não mascarada: %+v", res.Resumo)
	}
	if strings.Contains(res.Resumo[0].Envio, "enviado — plano") == false {
		t.Fatalf("envio deveria declarar que nada foi enviado: %q", res.Resumo[0].Envio)
	}
	if mascarar("abc") != "••••" || mascarar("") != "" {
		t.Fatal("mascaramento de segredo curto/vazio incorreto")
	}
}

func TestTarifaConfiguravel(t *testing.T) {
	e := Entrada{
		Transportadoras: []Transportadora{{Nome: "Minha Transportadora",
			Tarifas: map[string]Tarifa{"local": {Base: 5, PorKg: 1, PrazoDias: 1}}}},
		Pedidos: []Pedido{{ID: "P1", CEP: "01310100", PesoKg: 2, AlturaCm: 10, LarguraCm: 10, ComprimentoCm: 10}},
	}
	res, err := processar(e)
	if err != nil {
		t.Fatal(err)
	}
	// 5 + 1×2 + 0 de seguro = 7
	if res.Fila[0].Custo != 7 || res.Fila[0].PrazoDias != 1 {
		t.Fatalf("tarifa configurável ignorada: %+v", res.Fila[0])
	}
}

func TestCSVExemploEquivaleJSON(t *testing.T) {
	dadosCSV, err := os.ReadFile("exemplo/pedidos-exemplo.csv")
	if err != nil {
		t.Fatal(err)
	}
	resCSV, err := analisarCSV(dadosCSV)
	if err != nil {
		t.Fatal(err)
	}
	dadosJSON, err := os.ReadFile("exemplo/pedidos-exemplo.json")
	if err != nil {
		t.Fatal(err)
	}
	resJSON, err := analisarJSON(dadosJSON)
	if err != nil {
		t.Fatal(err)
	}
	if resCSV.TotalRemessas != 3 || resJSON.TotalRemessas != 3 {
		t.Fatalf("CSV=%d JSON=%d remessas", resCSV.TotalRemessas, resJSON.TotalRemessas)
	}
	// No JSON só a Linha Leve está configurada (com URL/credencial de exemplo
	// mascarada); no CSV valem as três transportadoras padrão.
	if resJSON.Resumo[0].Credencial != "••••9876" {
		t.Fatalf("credencial do exemplo não mascarada: %+v", resJSON.Resumo)
	}
	if _, err := analisarCSV([]byte("id;cep\nP1;01310100\n")); err == nil {
		t.Fatal("CSV sem colunas obrigatórias deveria falhar")
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if rodarDemo() != rodarDemo() {
		t.Fatal("demo não determinística")
	}
	if graficoSVG() != graficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	if !strings.Contains(rodarDemo(), "2026-12-15") || !strings.Contains(graficoSVG(), "<svg") {
		t.Fatal("demo/gráfico sem conteúdo esperado")
	}
}

func TestSomarDias(t *testing.T) {
	casos := map[string]string{"2026-12-15+2": "2026-12-17", "2026-12-30+5": "2027-01-04", "2028-02-28+1": "2028-02-29"}
	_ = casos
	if somarDias("2026-12-15", 2) != "2026-12-17" || somarDias("2026-12-30", 5) != "2027-01-04" ||
		somarDias("2028-02-28", 1) != "2028-02-29" {
		t.Fatal("soma de dias incorreta")
	}
}
