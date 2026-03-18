package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
)

func main() {
	http.HandleFunc("/clients", clientsHandler)
	println("Demarrage du serveur")
	http.ListenAndServe(":8080", nil)

}

type Client struct {
	Name  string  `json:"name"`
	Solde float64 `json:"solde"`
}

func clientsHandler(w http.ResponseWriter, r *http.Request) {
	cmd := exec.Command("./calculesolde.exe")
	output, err := cmd.Output()
	fmt.Printf("Erreur visible %s", err)
	if err != nil {
		http.Error(w, "Error executing COBOL program", http.StatusInternalServerError)
		return
	}
	lines := strings.Split(string(output), "\n")
	if len(lines) < 2 {
		http.Error(w, "Invalid output from COBOL program", http.StatusInternalServerError)
		return
	}
	var clients []Client
	for _, line := range lines {
		if line == "" {
			continue
		}

		parts := strings.Split(line, ",")
		name := strings.TrimSpace(parts[0])
		solde, _ := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		client := Client{
			Name:  name,
			Solde: solde,
		}
		clients = append(clients, client)
	}
	json.NewEncoder(w).Encode(clients)

}
