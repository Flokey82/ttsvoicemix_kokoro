#!/bin/bash

mkdir -p assets
mkdir -p bin

echo "Downloading Kokoro-82M assets..."

# Model
curl -L -o assets/model.onnx https://huggingface.co/onnx-community/Kokoro-82M-ONNX/resolve/main/onnx/model_quantized.onnx

# Tokenizer & Config
curl -L -o assets/tokenizer.json https://huggingface.co/onnx-community/Kokoro-82M-ONNX/resolve/main/tokenizer.json
curl -L -o assets/config.json https://huggingface.co/onnx-community/Kokoro-82M-ONNX/resolve/main/config.json

# Voices
curl -L -o assets/voices.json https://huggingface.co/datasets/ecyht2/kokoro-82M-voices/resolve/main/voices.json

echo "Downloading ONNX Runtime (arm64)..."
curl -L -o bin/onnxruntime.tgz https://github.com/microsoft/onnxruntime/releases/download/v1.25.0/onnxruntime-osx-arm64-1.25.0.tgz
tar -xzf bin/onnxruntime.tgz -C bin/
rm bin/onnxruntime.tgz

echo "Setup complete. Assets are in assets/ and ONNX runtime is in bin/"
