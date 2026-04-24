package tokenization

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Tokenizer struct {
	vocab map[string]int64
}

func NewTokenizer(path string) (*Tokenizer, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var raw struct {
		Model struct {
			Vocab map[string]int64 `json:"vocab"`
		} `json:"model"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	return &Tokenizer{vocab: raw.Model.Vocab}, nil
}

// Phonemize converts text to phonemes using espeak-ng.
func (t *Tokenizer) Phonemize(text string) (string, error) {
	// Simple cleanup
	text = strings.ReplaceAll(text, "\n", " ")
	
	// Execute espeak-ng
	// -q: quiet
	// --ipa: output International Phonetic Alphabet
	// -v: voice (en-us for English)
	cmd := exec.Command("espeak-ng", "-q", "--ipa", "-v", "en-us", text)
	var out strings.Builder
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("espeak-ng failed: %w", err)
	}

	phonemes := strings.TrimSpace(out.String())
	
	// Kokoro expects specific IPA characters.
	// We might need to do some mapping here if espeak-ng output differs from vocab.
	return phonemes, nil
}

// Tokenize converts phonemes to token IDs.
func (t *Tokenizer) Tokenize(phonemes string) []int64 {
	// The model expects a start token ($) and an end token ($).
	// Wait, let's check the vocab for start/end tokens.
	// Vocab has "$": 0.
	
	tokens := []int64{0} // Start token
	
	for _, char := range phonemes {
		s := string(char)
		if id, ok := t.vocab[s]; ok {
			tokens = append(tokens, id)
		} else {
			// Skip unknown characters or handle them?
			fmt.Printf("Warning: Unknown phoneme character: %s\n", s)
		}
	}
	
	tokens = append(tokens, 0) // End token
	return tokens
}
