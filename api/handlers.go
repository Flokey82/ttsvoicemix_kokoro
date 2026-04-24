package api

import (
	"encoding/json"
	"fmt"
	"kokoro-mixer/pkg/audio"
	"kokoro-mixer/pkg/model"
	"kokoro-mixer/pkg/tokenization"
	"kokoro-mixer/pkg/voices"
	"log"
	"net/http"
)

type Server struct {
	Engine    *model.Engine
	Voices    voices.VoiceData
	Tokenizer *tokenization.Tokenizer
}

type SynthesizeRequest struct {
	Text       string  `json:"text"`
	VoiceA     string  `json:"voice_a"`
	VoiceB     string  `json:"voice_b"`
	BlendRatio float32 `json:"blend_ratio"`
	Speed      float32 `json:"speed"`
}

func (s *Server) HandleSynthesize(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req SynthesizeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Speed == 0 {
		req.Speed = 1.0
	}

	// 1. Get voices
	log.Printf("Synthesizing: %s", req.Text)
	v1, ok1 := s.Voices[req.VoiceA]
	v2, ok2 := s.Voices[req.VoiceB]
	if !ok1 || !ok2 {
		log.Printf("Voice not found: %s or %s", req.VoiceA, req.VoiceB)
		http.Error(w, "One or both voices not found", http.StatusBadRequest)
		return
	}

	// 2. Blend voices
	mixed, err := voices.Blend(v1, v2, req.BlendRatio)
	if err != nil {
		log.Printf("Blend failed: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 3. Phonemize & Tokenize
	phonemes, err := s.Tokenizer.Phonemize(req.Text)
	if err != nil {
		log.Printf("Phonemize failed: %v", err)
		http.Error(w, fmt.Sprintf("Phonemization failed: %v", err), http.StatusInternalServerError)
		return
	}
	log.Printf("Phonemes: %s", phonemes)
	tokens := s.Tokenizer.Tokenize(phonemes)
	log.Printf("Tokens: %v", tokens)

	// 4. Infer
	samples, err := s.Engine.Infer(tokens, mixed, req.Speed)
	if err != nil {
		log.Printf("Inference failed: %v", err)
		http.Error(w, fmt.Sprintf("Inference failed: %v", err), http.StatusInternalServerError)
		return
	}
	log.Printf("Inference success, samples: %d", len(samples))

	// 5. Encode to WAV
	wavData, err := audio.EncodeToWav(samples, 24000)
	if err != nil {
		http.Error(w, fmt.Sprintf("WAV encoding failed: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "audio/wav")
	w.Write(wavData)
}

func (s *Server) HandleVoices(w http.ResponseWriter, r *http.Request) {
	voiceNames := make([]string, 0, len(s.Voices))
	for name := range s.Voices {
		voiceNames = append(voiceNames, name)
	}
	json.NewEncoder(w).Encode(voiceNames)
}
