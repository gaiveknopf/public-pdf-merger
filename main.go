package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/pdfcpu/pdfcpu/pkg/api"
)

//go:embed static/*
var staticFiles embed.FS

type PDFMerger struct {
	files []string
	mu    sync.Mutex
}

var merger = &PDFMerger{
	files: []string{},
}

func main() {
	// Criar diretório temporário para uploads
	uploadDir := filepath.Join(os.TempDir(), "pdf-merger-uploads")
	os.MkdirAll(uploadDir, 0755)

	// Servir arquivos estáticos
	http.Handle("/", http.FileServer(http.FS(staticFiles)))

	// Handler para upload de arquivos
	http.HandleFunc("/upload", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		file, header, err := r.FormFile("file")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defer file.Close()

		// Criar arquivo temporário
		tempFile := filepath.Join(uploadDir, header.Filename)
		dst, err := os.Create(tempFile)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer dst.Close()

		// Copiar arquivo
		if _, err := io.Copy(dst, file); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		merger.mu.Lock()
		merger.files = append(merger.files, tempFile)
		merger.mu.Unlock()

		json.NewEncoder(w).Encode(map[string]string{
			"filename": header.Filename,
			"status":   "success",
		})
	})

	// Handler para juntar PDFs
	http.HandleFunc("/merge", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var request struct {
			Files []string `json:"files"`
		}

		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if len(request.Files) < 2 {
			http.Error(w, "At least 2 files required", http.StatusBadRequest)
			return
		}

		// Criar lista de arquivos completos
		merger.mu.Lock()
		fullPaths := make([]string, 0, len(merger.files))
		for _, filename := range request.Files {
			for _, fullPath := range merger.files {
				if filepath.Base(fullPath) == filename {
					fullPaths = append(fullPaths, fullPath)
					break
				}
			}
		}
		merger.mu.Unlock()

		if len(fullPaths) != len(request.Files) {
			http.Error(w, "Some files not found", http.StatusNotFound)
			return
		}

		// Criar arquivo de saída temporário
		outputFile := filepath.Join(uploadDir, "merged-"+fmt.Sprintf("%d", os.Getpid())+".pdf")

		// Juntar PDFs
		err := api.MergeCreateFile(fullPaths, outputFile, false, nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Enviar arquivo
		w.Header().Set("Content-Disposition", "attachment; filename=merged.pdf")
		w.Header().Set("Content-Type", "application/pdf")

		file, err := os.Open(outputFile)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer file.Close()
		defer os.Remove(outputFile)

		io.Copy(w, file)
	})

	// Handler para limpar arquivos
	http.HandleFunc("/clear", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		merger.mu.Lock()
		// Remover arquivos temporários
		for _, file := range merger.files {
			os.Remove(file)
		}
		merger.files = []string{}
		merger.mu.Unlock()

		json.NewEncoder(w).Encode(map[string]string{"status": "success"})
	})

	port := "8080"
	url := fmt.Sprintf("http://localhost:%s/static/index.html", port)

	log.Printf("Servidor iniciado em %s", url)
	log.Println("Abrindo navegador...")

	// Abrir navegador automaticamente
	go openBrowser(url)

	// Iniciar servidor
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func openBrowser(url string) {
	var err error
	switch runtime.GOOS {
	case "linux":
		err = exec.Command("xdg-open", url).Start()
	case "windows":
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		err = exec.Command("open", url).Start()
	default:
		err = fmt.Errorf("unsupported platform")
	}

	if err != nil {
		log.Printf("Por favor, abra o navegador manualmente em: %s", url)
	}
}
