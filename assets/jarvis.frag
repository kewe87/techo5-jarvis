// The Jarvis ring, worked out for every pixel from its distance and angle from the middle.
//
// prm0: the line's colour, and how bright the phase is. prm1: the hot core's colour, and how bright the phase
// before was. prm2: the line's colour in the phase before, and how far its core was from that to white.
//
// A program keeps nothing from one picture to the next, so what eases from the phase before is worked out from
// how long this one lasts. How far the ring had turned by then is not known after listening and after
// replying: there its segments close for a moment and open where the new phase has them.
const float TAU = 6.28318530718;
const int BANDS = 18;

float c01(float x) { return clamp(x, 0.0, 1.0); }

// A ring at rc, hw either side of it: x its line times s, y its glow, falling away over gw, times g.
vec2 ring(float rr, float rc, float hw, float gw, float s, float g, float px) {
  float d = abs(rr - rc) - max(hw, 0.6 * px);
  if (d > max(gw * 3.0, 2.0 * px)) return vec2(0.0);
  float glow = 0.0;
  if (gw > 0.0) {
    float q = max(d, 0.0) / gw;
    float fall = max(1.0 - q / 3.0, 0.0);
    glow = fall * fall / (1.0 + q * q);
  }
  return vec2(s * c01(0.5 - d / px), g * glow);
}

// How far inside a dash u lies, in turns: below 0 outside it.
float dash(float u, float a, float b) { return min(u - a, b - u); }

float repeated(float a, float rot, float n, float duty) {
  float u = fract((a - rot) * n);
  return (u > duty ? -min(u - duty, 1.0 - u) : min(u, duty - u)) / n;
}

float segments(float u) {
  float a = max(dash(u, 0.0, 0.17), dash(u, 0.2, 0.25));
  float b = max(dash(u, 0.28, 0.45), dash(u, 0.5, 0.53));
  float c = max(dash(u, 0.56, 0.74), dash(u, 0.78, 0.92));
  return max(max(a, b), max(c, dash(u, 0.95, 0.97)));
}

// How far it turns in t seconds as its speed goes from one to another, in turns.
float turned(float t, float from, float to) { return to * t + (from - to) * 0.5 * (1.0 - exp(-2.0 * t)); }

vec4 shade(vec2 p) {
  float px = 2.48 / size.x;
  vec2 d = (p - 0.5 * size) * px;
  float rr = length(d);
  if (rr > 1.24) return vec4(0.0);
  float a = fract(atan(d.y, d.x) / TAU + 0.25);

  float k = 1.0 - exp(-4.0 * time);
  float b = mix(prm1.w, prm0.w, k);
  float beat = max(0.0, 1.0 - sinceBeat / 0.7);
  float flash = exp(-sinceFlash / 0.3);
  float since = sinceBeat < 3599.0 ? sinceBeat : 0.0;

  // What the phase does, eased from the one before: how deep it breathes, how far it follows the voice, with
  // the inner ring (ear) and with the main ring (mouth), and the scanning while it thinks.
  float breathe = 1.0;
  float voice = 1.0;
  float ear = 1.0;
  float mouth = 0.0;
  float think = 0.0;
  float rot = 0.03 * time;
  float closed = 0.0;
  if (phase > 2.5) {
    breathe = 0.2 * (1.0 - k);
    voice = 1.0 - k;
    ear = 0.25 * voice;
    mouth = voice;
    rot = 0.0;
    closed = exp(-5.0 * time);
  } else if (phase > 1.5) {
    breathe = 0.2;
    voice = k;
    ear = 0.25 * k;
    mouth = k;
    think = since > 0.0 ? 1.0 - k : 0.0;
    rot = turned(max(since - time, 0.0), 0.03, 0.16) + turned(time, 0.16, 0.015);
  } else if (phase > 0.5) {
    breathe = mix(1.0, 0.2, k);
    voice = 1.0 - k;
    ear = voice;
    think = k;
    rot = turned(time, 0.03, 0.16);
    closed = exp(-5.0 * time);
  }
  float breath = breathe * sin(2.1 * time);
  float hear = level * voice * ear;
  float say = level * voice * mouth;
  float sweepAt = 0.3 * since;

  float circ = TAU * rr / px;
  float soft = TAU * rr / 0.05;
  vec2 acc = vec2(0.0);
  float hot = 0.0;

  // The core, the inner ring and the thin one with the arcs that race round it.
  float q = 1.0 - rr / (0.30 * (1.0 + 0.1 * hear + 0.3 * say + 0.15 * beat));
  if (q > 0.0) {
    hot = q * q * (0.55 + 0.2 * hear + 0.6 * say + 0.9 * beat) * b;
    acc.y += q * (0.4 + 0.4 * say + 0.6 * beat) * b;
  }
  if (rr < 0.80) {
    acc += ring(rr, 0.30, 0.006, 0.03, 0.55 * b, 0.2 * b, px);
    acc += ring(rr, 0.44 + 0.08 * hear + 0.01 * breath - 0.05 * beat * beat, 0.012 + 0.028 * hear + 0.012 * beat,
                0.06 + 0.06 * beat, (0.5 + 0.5 * hear + 0.8 * beat) * b, (0.25 + 0.5 * hear + 1.4 * beat) * b, px);
    acc.x += ring(rr, 0.56, 0.0, 0.0, 0.45 * b, 0.0, px).x;
    if (think > 0.01) {
      float on = repeated(a, 0.7 * since, 3.0, 0.2);
      acc += ring(rr, 0.56, 0.016, 0.06, think * b, think * b, px) * vec2(c01(0.5 + on * circ), c01(0.5 + on * soft));
    }
    // The coils between their two thin rings, turning against the segments.
    acc.x += ring(abs(rr - 0.68), 0.058, 0.0, 0.0, 0.3 * b, 0.0, px).x;
    float in10 = repeated(a, 0.37 - 1.8 * rot, 10.0, 0.7);
    vec2 coil = vec2(c01(0.5 + in10 * circ), c01(0.5 + in10 * soft));
    acc += ring(rr, 0.68, 0.04, 0.025, 0.5 * b, 0.15 * b, px) * max(coil, closed);
  }

  // The main ring, the ripple as the answer is said and the one as it has heard enough.
  acc += ring(rr, 0.84 * (1.0 + 0.018 * breath) + 0.015 * hear + 0.03 * say, 0.02 + 0.006 * hear + 0.02 * say,
              0.07 + 0.09 * say, b, (0.36 + 0.12 * hear + 0.9 * say) * b, px);
  if (flash > 0.01) acc += ring(rr, 1.18 - 0.34 * flash, 0.008, 0.05, 0.6 * flash, 0.5 * flash, px);
  if (beat > 0.01) acc += ring(rr, 1.20 - 0.76 * beat * beat, 0.012, 0.08, beat, 1.2 * beat, px);

  // The ticks, rising with the voice, in the sweep's wake and all at the beat.
  float wake = fract(sweepAt - a);
  if (rr > 0.885 - px && rr < 0.995) {
    float n = mod(floor(a * 72.0), 36.0);
    n = min(n, 35.0 - n);
    float up = 0.0;
    for (int i = 0; i < BANDS; i++) {
      up += bands[i] * step(abs(float(i) - n), 0.5);
    }
    float f = max(1.0 - wake / 0.3, 0.0);
    up = max(max(up * voice, think * f * f), beat);
    float cov = c01(0.5 + (rr - 0.885) / px) * c01(0.5 + (0.897 + 0.085 * up - rr) / px);
    acc += vec2(0.7, 0.2) * b * cov * c01(0.5 + repeated(a, 0.0, 72.0, 0.45) * circ);
  }

  // The segments, the two arcs outside them, the fixed scale and the guide round it all.
  if (rr > 0.9) {
    float seg = segments(fract(a - 0.1 - rot));
    vec2 on = vec2(c01(0.5 + seg * circ), c01(0.5 + seg * soft));
    acc += ring(rr, 1.0, 0.016, 0.025, 0.85 * b, 0.3 * b, px) * max(on, closed);
    float u = fract(a + 0.6 * (0.1 + rot));
    float arc = max(dash(u, 0.05, 0.2), dash(u, 0.55, 0.7));
    acc.x += ring(rr, 1.07, 0.005, 0.0, 0.6 * b, 0.0, px).x * max(c01(0.5 + arc * circ), closed);
    acc.x += ring(rr, 1.21, 0.0, 0.0, 0.25, 0.0, px).x;
    float inner = mod(floor(a * 120.0 + 0.5), 10.0) < 0.5 ? 1.105 : 1.13;
    float mark = c01(0.5 + (rr - inner) / px) * c01(0.5 + (1.17 - rr) / px);
    acc.x += 0.35 * mark * c01(0.5 + repeated(a, -0.175 / 120.0, 120.0, 0.35) * circ);
  }

  // The sweep scanning around while it thinks: a bright edge, and a wake fading behind it.
  if (think > 0.01 && rr > 0.3 && rr < 1.05 && wake < 0.2) {
    float f = 1.0 - wake / 0.2;
    acc += think * vec2(0.7 * max(1.0 - wake * circ / 1.5, 0.0), 0.75 * f * f);
  }

  vec3 line = mix(prm2.rgb, prm0.rgb, k);
  vec3 core = mix(mix(prm2.rgb, vec3(1.0), prm2.w), prm1.rgb, k);
  vec3 c = min(line * (acc.x + 0.55 * acc.y) + core * hot, vec3(1.0));
  return vec4(c, max(c.r, max(c.g, c.b)));
}
