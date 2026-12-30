/** The server's downmix policy: `stereoDownmixBoostFilterV3` in internal/playback/transcode.go. */
const BOOST = 2;
const LIMIT = 0.794328235; // -2 dBFS
const LOOKAHEAD_SECONDS = 0.005;
const RELEASE_SECONDS = 0.05;

/**
 * Raises a surround-to-stereo downmix by 6 dB and holds its peaks at -2 dBFS,
 * so a file the engine mixes down plays as loud as one the server converts.
 *
 * The output runs LOOKAHEAD_SECONDS behind the input, which lets the gain ramp
 * down before a peak instead of clipping it.
 */
export class StereoBoost {
  /** Frames in the gain window: the lookahead plus the frame being output. */
  private readonly window: number;
  private readonly release: number;
  private readonly delayed: [Float32Array, Float32Array];
  /** The last `window` gains, whose average is the gain applied. */
  private readonly gains: Float64Array;
  private gainSum = 0;
  private gain = 1;
  /** Ascending gains still inside the window, as a ring; the first is the lowest. */
  private readonly lowGains: Float64Array;
  private readonly lowFrames: Float64Array;
  private lowStart = 0;
  private lowCount = 0;
  private frame = 0;

  constructor(sampleRate: number) {
    this.window = Math.round(LOOKAHEAD_SECONDS * sampleRate) + 1;
    this.release = 1 - Math.exp(-1 / (RELEASE_SECONDS * sampleRate));
    this.delayed = [new Float32Array(this.window), new Float32Array(this.window)];
    this.gains = new Float64Array(this.window);
    this.lowGains = new Float64Array(this.window);
    this.lowFrames = new Float64Array(this.window);
    this.reset();
  }

  reset(): void {
    for (const channel of this.delayed) channel.fill(0);
    this.gains.fill(1);
    this.gainSum = this.window;
    this.gain = 1;
    this.lowStart = 0;
    this.lowCount = 0;
    this.frame = 0;
  }

  /** Processes the first `frames` frames of a planar stereo block in place. */
  process(left: Float32Array, right: Float32Array, frames: number): void {
    const [delayedLeft, delayedRight] = this.delayed;
    for (let f = 0; f < frames; f++) {
      const l = left[f]! * BOOST;
      const r = right[f]! * BOOST;
      const peak = Math.max(Math.abs(l), Math.abs(r));
      const lowest = this.lowestGain(peak > LIMIT ? LIMIT / peak : 1);
      this.gain = Math.min(lowest, this.gain + (1 - this.gain) * this.release);

      const slot = this.frame % this.window;
      this.gainSum += this.gain - this.gains[slot]!;
      this.gains[slot] = this.gain;
      delayedLeft[slot] = l;
      delayedRight[slot] = r;
      this.frame += 1;

      // The slot written next holds the oldest frame. Every gain in the window
      // is at or below what that frame needs, so their average is too.
      const oldest = this.frame % this.window;
      const gain = this.gainSum / this.window;
      left[f] = delayedLeft[oldest]! * gain;
      right[f] = delayedRight[oldest]! * gain;
    }
  }

  /** The lowest gain any frame in the window needs, after adding this frame's. */
  private lowestGain(gain: number): number {
    const size = this.window;
    if (this.lowCount > 0 && this.lowFrames[this.lowStart]! <= this.frame - size) {
      this.lowStart = (this.lowStart + 1) % size;
      this.lowCount -= 1;
    }
    while (
      this.lowCount > 0 &&
      this.lowGains[(this.lowStart + this.lowCount - 1) % size]! >= gain
    ) {
      this.lowCount -= 1;
    }
    const end = (this.lowStart + this.lowCount) % size;
    this.lowGains[end] = gain;
    this.lowFrames[end] = this.frame;
    this.lowCount += 1;
    return this.lowGains[this.lowStart]!;
  }
}
