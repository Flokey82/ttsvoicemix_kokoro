document.addEventListener('DOMContentLoaded', async () => {
    const voiceA = document.getElementById('voice-a');
    const voiceB = document.getElementById('voice-b');
    const blendRatio = document.getElementById('blend-ratio');
    const blendValue = document.getElementById('blend-value');
    const generateBtn = document.getElementById('generate-btn');
    const textInput = document.getElementById('text-input');
    const audioCard = document.getElementById('audio-card');
    const audioPlayer = document.getElementById('audio-player');
    const downloadLink = document.getElementById('download-link');
    const btnText = generateBtn.querySelector('.btn-text');
    const loader = generateBtn.querySelector('.loader');

    // Update blend value display
    blendRatio.addEventListener('input', () => {
        const value = Math.round(blendRatio.value * 100);
        blendValue.textContent = `${value}%`;
    });

    // Load voices
    try {
        const response = await fetch('/api/voices');
        const voices = await response.json();
        
        voices.sort().forEach(voice => {
            const optA = document.createElement('option');
            optA.value = voice;
            optA.textContent = voice;
            voiceA.appendChild(optA);

            const optB = document.createElement('option');
            optB.value = voice;
            optB.textContent = voice;
            voiceB.appendChild(optB);
        });

        // Set defaults
        if (voices.includes('af_bella')) voiceA.value = 'af_bella';
        if (voices.includes('am_adam')) voiceB.value = 'am_adam';
    } catch (err) {
        console.error('Failed to load voices:', err);
    }

    // Generate audio
    generateBtn.addEventListener('click', async () => {
        const text = textInput.value.trim();
        if (!text) return;

        // UI Feedback
        generateBtn.disabled = true;
        btnText.textContent = 'Generating...';
        loader.classList.remove('hidden');
        audioCard.classList.add('hidden');

        try {
            const response = await fetch('/api/synthesize', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    text: text,
                    voice_a: voiceA.value,
                    voice_b: voiceB.value,
                    blend_ratio: parseFloat(blendRatio.value),
                    speed: 1.0
                })
            });

            if (!response.ok) {
                const error = await response.text();
                throw new Error(error);
            }

            const blob = await response.blob();
            const url = URL.createObjectURL(blob);
            
            audioPlayer.src = url;
            downloadLink.href = url;
            audioCard.classList.remove('hidden');
            audioPlayer.play();
        } catch (err) {
            alert(`Error: ${err.message}`);
        } finally {
            generateBtn.disabled = false;
            btnText.textContent = 'Generate Audio';
            loader.classList.add('hidden');
        }
    });
});
