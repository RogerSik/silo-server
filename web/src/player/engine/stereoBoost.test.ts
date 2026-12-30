import { describe, expect, it } from "vitest";
import { StereoBoost } from "./stereoBoost";

const RATE = 48_000;
const LOOKAHEAD = 240;
const QUANTUM = 128;

function run(input: Float32Array): Float32Array {
  const boost = new StereoBoost(RATE);
  const left = input.slice();
  const right = input.slice();
  for (let at = 0; at < input.length; at += QUANTUM) {
    const l = left.subarray(at, at + QUANTUM);
    boost.process(l, right.subarray(at, at + QUANTUM), l.length);
  }
  expect(right).toEqual(left);
  return left;
}

describe("StereoBoost", () => {
  it("doubles audio that stays under the limit", () => {
    const input = Float32Array.from({ length: 4_800 }, (_, i) => 0.3 * Math.sin(i / 20));
    const out = run(input);
    for (let i = LOOKAHEAD; i < out.length; i++) {
      expect(out[i]).toBeCloseTo(2 * input[i - LOOKAHEAD]!, 5);
    }
  });

  it("holds peaks at the limit and recovers after them", () => {
    // Single-frame peaks closer together than the lookahead, the larger one first and last.
    const input = new Float32Array(48_000).fill(0.1);
    for (const [at, level] of [
      [1_000, 1],
      [1_100, -0.6],
      [1_300, 0.8],
      [1_301, -1],
    ] as const) {
      input[at] = level;
    }
    const out = run(input);
    expect(Math.max(...out.map(Math.abs))).toBeLessThanOrEqual(0.7944);
    expect(out[1_000 + LOOKAHEAD]).toBeGreaterThan(0.75);
    expect(out[47_999]).toBeCloseTo(0.2, 4);
  });
});
