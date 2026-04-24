package main

import (
	"kokoro-mixer/api"
	"kokoro-mixer/pkg/model"
	"kokoro-mixer/pkg/tokenization"
	"kokoro-mixer/pkg/voices"
	"log"
	"net/http"
	"os"
)

func main() {
	// Paths
	modelPath := "assets/model.onnx"
	voicesPath := "assets/voices.json"
	vocabPath := "assets/tokenizer.json"
	libPath := "bin/onnxruntime-osx-arm64-1.25.0/lib/libonnxruntime.dylib"

	// Check if assets exist
	if _, err := os.Stat(modelPath); os.IsNotExist(err) {
		log.Fatalf("Model file not found at %s. Please run scripts/download_assets.sh first.", modelPath)
	}

	// Initialize components
	v, err := voices.LoadVoices(voicesPath)
	if err != nil {
		log.Fatalf("Failed to load voices: %v", err)
	}

	t, err := tokenization.NewTokenizer(vocabPath)
	if err != nil {
		log.Fatalf("Failed to load tokenizer: %v", err)
	}

	e, err := model.NewEngine(modelPath, libPath)
	if err != nil {
		log.Fatalf("Failed to initialize ONNX engine: %v", err)
	}
	defer e.Close()

	srv := &api.Server{
		Engine:    e,
		Voices:    v,
		Tokenizer: t,
	}

	// Routes
	http.HandleFunc("/api/synthesize", srv.HandleSynthesize)
	http.HandleFunc("/api/voices", srv.HandleVoices)
	http.Handle("/", http.FileServer(http.Dir("./static")))

	log.Println("Server starting on :8080...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
