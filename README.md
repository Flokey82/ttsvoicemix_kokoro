# Kokoro Voice Mixer

A web-based and command-line Voice Mixer for the [Kokoro-82M](https://huggingface.co/hexgrad/Kokoro-82M) TTS model. This tool allows you to dynamically interpolate between two distinct voice profiles (style vectors) to generate new, synthetic voices and render high-quality audio from text.

## Features

- **Dynamic Blending**: Mix any two voices using a linear interpolation of their style vectors.
- **Web Interface**: A premium, responsive UI with real-time synthesis and audio playback.
- **CLI Tool**: Permanently blend voices and save them to your voice library for reuse.
- **High Quality**: Produces 24kHz Mono WAV files.
- **Efficient**: Uses ONNX Runtime for fast inference on both CPU and Apple Silicon (Metal/CoreML support).

## Prerequisites

1.  **Go**: Version 1.21 or higher.
2.  **espeak-ng**: Required for text-to-phoneme conversion.
    - macOS: `brew install espeak-ng`
    - Linux: `sudo apt-get install espeak-ng`
3.  **ONNX Runtime**: The shared library is required. You can use the provided setup script to download it automatically.

## Quick Start

### 1. Clone and Setup
```bash
# Clone the repository
git clone https://github.com/Flokey82/ttsvoicemix_kokoro.git
cd ttsvoicemix_kokoro

# Download models, voices, and ONNX runtime
chmod +x scripts/download_assets.sh
./scripts/download_assets.sh
```

### 2. Run the Web Server
```bash
go run main.go
```
Open your browser to `http://localhost:8080`.

### 3. Use the Voice Blender CLI
You can create new, permanent voices by blending existing ones:
```bash
go run cmd/voice-blend/main.go -a af_bella -b am_adam -ratio 0.7 -name my_custom_voice
```
This will add `my_custom_voice` to `assets/voices.json`, making it available in both the CLI and the web UI.

## Project Structure

- `/api`: HTTP handlers for the web server.
- `/cmd/voice-blend`: CLI tool for permanent voice blending.
- `/pkg/audio`: WAV encoding and audio utilities.
- `/pkg/model`: ONNX model management and inference engine.
- `/pkg/voices`: Voice vector loading, blending, and persistence.
- `/pkg/tokenization`: Phonemization wrapper for `espeak-ng`.
- `/static`: Frontend assets (HTML, CSS, JS).
- `/assets`: (Git-ignored) ONNX model, tokenizer, and voice embeddings.
- `/bin`: (Git-ignored) ONNX Runtime shared libraries.

## API Documentation

### `POST /api/synthesize`
Generates audio from text using blended voices.

**Request Body:**
```json
{
  "text": "Hello world",
  "voice_a": "af_bella",
  "voice_b": "am_adam",
  "blend_ratio": 0.5,
  "speed": 1.0
}
```

**Response:** `audio/wav` stream.

### `GET /api/voices`
Returns a list of all available voice names.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
The Kokoro-82M model and voice embeddings are subject to their own licenses (Apache 2.0).

## Acknowledgments

- [Kokoro-82M](https://huggingface.co/hexgrad/Kokoro-82M) by hexgrad.
- [onnxruntime-go](https://github.com/yalue/onnxruntime_go) for the Go bindings.
- [espeak-ng](https://github.com/espeak-ng/espeak-ng) for phonemization.
