package model

import (
	"fmt"
	ort "github.com/yalue/onnxruntime_go"
)

type Engine struct {
	session *ort.DynamicAdvancedSession
}

func NewEngine(modelPath, libPath string) (*Engine, error) {
	if !ort.IsInitialized() {
		ort.SetSharedLibraryPath(libPath)
		err := ort.InitializeEnvironment()
		if err != nil {
			return nil, err
		}
	}

	session, err := ort.NewDynamicAdvancedSession(modelPath,
		[]string{"input_ids", "style", "speed"},
		[]string{"waveform"},
		nil)
	if err != nil {
		return nil, err
	}

	return &Engine{session: session}, nil
}

func (e *Engine) Infer(tokens []int64, style []float32, speed float32) ([]float32, error) {
	// Shape of input_ids: [1, seq_len]
	inputIdsShape := ort.NewShape(1, int64(len(tokens)))
	inputIdsTensor, err := ort.NewTensor(inputIdsShape, tokens)
	if err != nil {
		return nil, err
	}
	defer inputIdsTensor.Destroy()

	// Shape of style: [1, 256]
	styleShape := ort.NewShape(1, 256)
	styleTensor, err := ort.NewTensor(styleShape, style)
	if err != nil {
		return nil, err
	}
	defer styleTensor.Destroy()

	// Shape of speed: [1]
	speedShape := ort.NewShape(1)
	speedTensor, err := ort.NewTensor(speedShape, []float32{speed})
	if err != nil {
		return nil, err
	}
	defer speedTensor.Destroy()

	// Prepare inputs and outputs
	inputs := []ort.Value{inputIdsTensor, styleTensor, speedTensor}
	outputs := []ort.Value{nil} // Dynamic allocation for output

	err = e.session.Run(inputs, outputs)
	if err != nil {
		return nil, fmt.Errorf("session run failed: %w", err)
	}
	defer outputs[0].Destroy()

	waveformTensor := outputs[0].(*ort.Tensor[float32])
	return waveformTensor.GetData(), nil
}

func (e *Engine) Close() {
	if e.session != nil {
		e.session.Destroy()
	}
}
