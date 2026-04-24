package voices

import (
	"encoding/json"
	"fmt"
	"os"
)

// VoiceData maps voice names to their embedding vectors.
type VoiceData map[string][]float32

// LoadVoices loads voice embeddings from a JSON file.
// The expected format is {"voice_name": [[[f, f, ...]]]} where the inner array is 256 floats.
func LoadVoices(path string) (VoiceData, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var raw map[string][][][]float32
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	voices := make(VoiceData)
	for name, vec3d := range raw {
		if len(vec3d) > 0 && len(vec3d[0]) > 0 && len(vec3d[0][0]) == 256 {
			voices[name] = vec3d[0][0]
		} else {
			// Try a different format if needed
			fmt.Printf("Warning: Voice %s has unexpected shape\n", name)
		}
	}

	return voices, nil
}

// SaveVoices saves voice embeddings to a JSON file.
func SaveVoices(path string, voices map[string][][][]float32) error {
	data, err := json.MarshalIndent(voices, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Blend mixes two voice vectors based on a ratio (0.0 to 1.0).
func Blend(v1, v2 []float32, ratio float32) ([]float32, error) {
	if len(v1) != 256 || len(v2) != 256 {
		return nil, fmt.Errorf("invalid vector length: %d and %d (expected 256)", len(v1), len(v2))
	}

	if ratio < 0 {
		ratio = 0
	} else if ratio > 1 {
		ratio = 1
	}

	mixed := make([]float32, 256)
	for i := 0; i < 256; i++ {
		mixed[i] = v1[i]*(1-ratio) + v2[i]*ratio
	}

	return mixed, nil
}
