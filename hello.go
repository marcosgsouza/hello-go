package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const monitoramento = 3
const deley = 5

func main() {
	exibirIntroducao()

	for {
		exibirMenu()
		comando := obterComando()

		switch comando {
		case 1:
			iniciarMonitoramento()
		case 2:
			exibirLog()
		case 0:
			fmt.Println("")
			fmt.Println("Saindo do programa")
			os.Exit(0)
		default:
			fmt.Println("")
			fmt.Println("Não conheço esse comando")
			os.Exit(-1)
		}
	}
}

func exibirIntroducao() {
	nome := "Marcos"
	idade := 30
	version := 1.1

	fmt.Println("Olá sr.", nome, "sua idade é", idade)
	fmt.Println("Nossa versão é", version)
	fmt.Println("------------------------------------------")
}

func exibirMenu() {
	fmt.Println("")
	fmt.Println("1- Iniciar Monitoramento")
	fmt.Println("2- Exibir Logs")
	fmt.Println("0- Sair do Programa")
	fmt.Println("")
}

func obterComando() int {
	var comando int
	fmt.Scan(&comando)
	return comando
}

func iniciarMonitoramento() {
	fmt.Println("")
	fmt.Println("Monitorando...")

	// sites := []string{
	// 	"https://random-status-code.herokuapp.com/",
	// 	"https://www.alura.com.br",
	// 	"https://www.caelum.com.br"}

	sites := lerArquivo()

	for i := 0; i < monitoramento; i++ {
		for _, site := range sites {
			testaSites(site)
		}

		fmt.Println("")
		time.Sleep(deley * time.Second)
	}
}

func exibirLog() {
	fmt.Println("")
	fmt.Println("Exibindo logs...")

	arquivo, err := os.ReadFile("log.txt")
	if err != nil {
		fmt.Println("Ocorreu um erro:", err)
	}

	fmt.Println(string(arquivo))
}

func testaSites(site string) {
	resp, err := http.Get(site)
	if err != nil {
		fmt.Println("Ocorreu um erro:", err)
	}

	if resp.StatusCode == 200 {
		fmt.Println("Site:", site, "foi carregado com sucesso!")
		registrarLog(site, true)
	} else {
		fmt.Println("Site:", site, "esta com problemas. Status Code:", resp.StatusCode)
		registrarLog(site, false)
	}
}

func lerArquivo() []string {
	var sites []string

	arquivo, err := os.Open("sites.txt")
	if err != nil {
		fmt.Println("Ocorreu um erro:", err)
	}

	leitor := bufio.NewReader(arquivo)
	for {
		linha, err := leitor.ReadString('\n')
		linha = strings.TrimSpace(linha)

		sites = append(sites, linha)

		if err == io.EOF {
			break
		}
	}

	arquivo.Close()
	return sites
}

func registrarLog(site string, status bool) {
	arquivo, err := os.OpenFile("log.txt", os.O_CREATE|os.O_RDWR|os.O_APPEND, 0666)
	if err != nil {
		fmt.Println("Ocorreu um erro:", err)
	}

	arquivo.WriteString(time.Now().Format("02/01/2006 15:04:05") + " - " + site + " - online: " + strconv.FormatBool(status) + "\n")

	arquivo.Close()
}
