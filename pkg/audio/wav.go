package audio

import (
	"github.com/go-audio/audio"
	"github.com/go-audio/wav"
	"os"
)

// EncodeToWav converts raw float32 samples to a WAV file in memory.
// Sampling rate is 24000Hz, Mono.
func EncodeToWav(samples []float32, sampleRate int) ([]byte, error) {
	tmpFile, err := os.CreateTemp("", "kokoro-*.wav")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	// 24kHz, 16-bit, 1 channel
	encoder := wav.NewEncoder(tmpFile, sampleRate, 16, 1, 1)

	// Convert float32 samples (-1.0 to 1.0) to int16 samples
	intSamples := make([]int, len(samples))
	for i, s := range samples {
		// Clamp and scale
		val := s * 32767
		if val > 32767 {
			val = 32767
		} else if val < -32768 {
			val = -32768
		}
		intSamples[i] = int(val)
	}

	audioBuf := &audio.IntBuffer{
		Format: &audio.Format{
			SampleRate:  sampleRate,
			NumChannels: 1,
		},
		Data:           intSamples,
		SourceBitDepth: 16,
	}

	if err := encoder.Write(audioBuf); err != nil {
		return nil, err
	}

	if err := encoder.Close(); err != nil {
		return nil, err
	}

	return os.ReadFile(tmpFile.Name())
}
