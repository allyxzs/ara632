package main

import "fmt"

// Demo offline determinística: data fixa e pedidos fictícios.
func entradaDemo() Entrada {
	return Entrada{
		DataReferencia: "2026-12-15",
		OrigemCEP:      "01310-100",
		Pedidos: []Pedido{
			{ID: "P-1001", Destinatario: "Ana Fictícia", CEP: "01310-100", Cidade: "São Paulo", UF: "SP",
				PesoKg: 1.2, AlturaCm: 10, LarguraCm: 20, ComprimentoCm: 30, ValorDeclarado: 150},
			{ID: "P-1002", Destinatario: "Bruno Exemplo", CEP: "20040-020", Cidade: "Rio de Janeiro", UF: "RJ",
				PesoKg: 0.8, AlturaCm: 8, LarguraCm: 18, ComprimentoCm: 25, ValorDeclarado: 89.90},
			{ID: "P-1003", Destinatario: "Carla Modelo", CEP: "30130-010", Cidade: "Belo Horizonte", UF: "MG",
				PesoKg: 4.5, AlturaCm: 30, LarguraCm: 40, ComprimentoCm: 50, ValorDeclarado: 420,
				Prioridade: "urgente", PrazoMaxDias: 3},
			{ID: "P-1004", Destinatario: "Diego Amostra", CEP: "90010-150", Cidade: "Porto Alegre", UF: "RS",
				PesoKg: 12, AlturaCm: 40, LarguraCm: 50, ComprimentoCm: 60, ValorDeclarado: 900},
			{ID: "P-1005", Destinatario: "Elisa Teste", CEP: "69005-070", Cidade: "Manaus", UF: "AM",
				PesoKg: 2, AlturaCm: 15, LarguraCm: 25, ComprimentoCm: 35, ValorDeclarado: 210},
			{ID: "P-1006", Destinatario: "Fábio Sem CEP", CEP: "123",
				PesoKg: 1, AlturaCm: 10, LarguraCm: 10, ComprimentoCm: 10},
		},
	}
}

func resultadoDemo() Resultado {
	res, err := processar(entradaDemo())
	if err != nil {
		panic(err) // demo é fixa e válida por construção
	}
	return res
}

func rodarDemo() string {
	res := resultadoDemo()
	s := "ARA 632 · Ponte de Entregas — demo offline (pedidos fictícios, 2026-12-15)\n"
	s += fmt.Sprintf("Origem CEP %s · %d remessa(s) na fila · %d rejeitado(s) · custo total R$ %.2f\n\n",
		res.OrigemCEP, res.TotalRemessas, len(res.Rejeitados), res.CustoTotal)
	s += "Fila de postagem (prazo mais curto primeiro):\n"
	for _, r := range res.Fila {
		s += fmt.Sprintf(" %d. %s → %s (%s) · %s · peso faturado %.3f kg (real %.3f, cubado %.3f) · R$ %.2f · %d dia(s), previsão %s · etiqueta %s\n",
			r.PosicaoFila, r.PedidoID, r.Destinatario, r.CEP, r.Transportadora,
			r.PesoFaturadoKg, r.PesoRealKg, r.PesoCubadoKg, r.Custo, r.PrazoDias, r.DataPrevista, r.Etiqueta)
	}
	s += "\nResumo por transportadora:\n"
	for _, r := range res.Resumo {
		s += fmt.Sprintf(" - %s: %d remessa(s), %.3f kg faturados, R$ %.2f\n",
			r.Transportadora, r.Remessas, r.PesoFaturadoKg, r.CustoTotal)
	}
	for _, r := range res.Rejeitados {
		s += fmt.Sprintf("Rejeitado %s: %s\n", r.PedidoID, r.Motivo)
	}
	s += "\nNada foi enviado: sem URL/credencial declaradas por você, a ponte só planeja localmente.\n"
	return s
}
