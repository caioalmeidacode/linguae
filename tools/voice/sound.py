import numpy as np

LEVEL = 10 ** (-20 / 20)
EDGE = 0.012


def trim(audio, rate):
    loud = np.flatnonzero(np.abs(audio) > EDGE * np.abs(audio).max())
    if len(loud) == 0:
        return audio
    start, end = max(0, loud[0] - int(0.03 * rate)), min(len(audio), loud[-1] + int(0.09 * rate))
    audio = audio[start:end].copy()
    fade = int(0.02 * rate)
    audio[:fade] *= np.linspace(0, 1, fade)
    audio[-fade:] *= np.linspace(1, 0, fade)
    return audio


def level(audio):
    window = 2400
    power = np.array([np.mean(audio[i:i + window] ** 2) for i in range(0, max(1, len(audio) - window), window // 2)])
    active = np.sqrt(np.mean(power[power > power.max() * 0.05]))
    audio = audio * (LEVEL / active)
    peak = np.abs(audio).max()
    return audio * (0.97 / peak) if peak > 0.97 else audio
