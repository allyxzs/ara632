package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 632 · Ponte de Entregas
Pedidos enviados às transportadoras sem digitação: peso cubado, CEP,
tarifa, etiqueta e fila de postagem — tudo local, na sua máquina.

Uso:
  ara632 demo                            ensaio determinístico offline (pedidos fictícios)
  ara632 remessas <arquivo.json|.csv>    transforma pedidos em remessas (JSON na saída)
  ara632 etiquetas <arquivo.json|.csv>   etiquetas imprimíveis na ordem da fila
  ara632 grafico [arquivo]               gráfico SVG da demo (padrão: assets/grafico.svg)
  ara632 serve [porta]                   balcão de expedição web em http://127.0.0.1:6320
  ara632 versao                          mostra a versão
  ara632 help                            esta ajuda

Exemplo: ara632 remessas exemplo/pedidos-exemplo.json
         ara632 remessas exemplo/pedidos-exemplo.csv

Integração externa: só com URL/credencial declaradas por você no JSON da
transportadora. Sem isso, nada é enviado — a ponte só planeja localmente e
credenciais aparecem sempre mascaradas (••••1234).
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 632 Ponte de Entregas %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "remessas", "etiquetas":
		if err := comandoArquivo(args[0], args[1:]); err != nil {
			falhar(err)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 6320
		if len(args) > 1 {
			var p int
			if _, err := fmt.Sscanf(args[1], "%d", &p); err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}

func comandoArquivo(comando string, args []string) error {
	arquivo := ""
	for _, a := range args {
		if strings.HasPrefix(a, "--") {
			return fmt.Errorf("opção desconhecida: %s", a)
		}
		if arquivo != "" {
			return fmt.Errorf("argumento extra inesperado: %s", a)
		}
		arquivo = a
	}
	if arquivo == "" {
		return fmt.Errorf("informe o arquivo de pedidos (ex.: exemplo/pedidos-exemplo.json ou .csv)")
	}
	dados, err := os.ReadFile(arquivo)
	if err != nil {
		return err
	}
	res, err := analisarArquivo(arquivo, dados)
	if err != nil {
		return err
	}
	if comando == "etiquetas" {
		fmt.Print(etiquetasTexto(res))
		return nil
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(res)
}
