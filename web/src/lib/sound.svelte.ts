// Effects are made here with Web Audio. Music is a folder of tracks the server may have; without
// it a tune of our own plays.
// Only the television plays it. Phones stay silent.

import { api } from "./net.svelte";

const read = (key: string) => localStorage.getItem(`hoaxial:${key}`) !== "off";

/** What the listener chose, and whether the browser still waits for a click. */
export const sound = $state({ music: read("music"), effects: read("effects"), voice: read("voice"), blocked: false });

export type Channel = "music" | "effects" | "voice";
export function toggle(what: Channel) {
  sound[what] = !sound[what];
  localStorage.setItem(`hoaxial:${what}`, sound[what] ? "on" : "off");
}

export type Mood = "yard" | "think" | "off";

const freq = (midi: number) => 440 * 2 ** ((midi - 69) / 12);

/** Instruments and effects on any audio context, so that a test can render them. */
export class Band {
  readonly music: GainNode;
  readonly effects: GainNode;
  readonly voice: GainNode;
  #duck: GainNode;
  #noise: AudioBuffer;

  constructor(readonly ctx: BaseAudioContext) {
    const out = ctx.createDynamicsCompressor();
    out.threshold.value = -12;
    out.connect(new GainNode(ctx, { gain: 0.8 })).connect(ctx.destination);
    this.music = new GainNode(ctx, { gain: 0 });
    this.effects = new GainNode(ctx, { gain: 0.8 });
    this.voice = new GainNode(ctx, { gain: 1 });
    this.#duck = new GainNode(ctx);
    this.music.connect(this.#duck).connect(out);
    this.voice.connect(out);
    this.effects.connect(out);
    this.#noise = ctx.createBuffer(1, ctx.sampleRate, ctx.sampleRate);
    const data = this.#noise.getChannelData(0);
    for (let i = 0; i < data.length; i++) data[i] = Math.random() * 2 - 1;
  }

  /** The music steps back while somebody speaks. */
  duck(on: boolean) {
    this.#duck.gain.setTargetAtTime(on ? 0.33 : 1, this.ctx.currentTime, on ? 0.05 : 0.17);
  }

  /** One note: quick attack, then a fall to silence over len seconds. */
  tone(to: AudioNode, type: OscillatorType, from: number, at: number, len: number, level: number, slideTo = from, attack = 0.005) {
    const o = new OscillatorNode(this.ctx, { type, frequency: from });
    const g = new GainNode(this.ctx, { gain: 0 });
    g.gain.setValueAtTime(0, at);
    g.gain.linearRampToValueAtTime(level, at + attack);
    g.gain.exponentialRampToValueAtTime(0.0005, at + len);
    if (slideTo !== from) o.frequency.exponentialRampToValueAtTime(slideTo, at + len);
    o.connect(g).connect(to);
    o.start(at);
    o.stop(at + len + 0.02);
  }

  hiss(to: AudioNode, type: BiquadFilterType, from: number, till: number, at: number, len: number, level: number, attack = 0.005) {
    const n = new AudioBufferSourceNode(this.ctx, { buffer: this.#noise, loop: true });
    const f = new BiquadFilterNode(this.ctx, { type, frequency: from, Q: 0.8 });
    const g = new GainNode(this.ctx, { gain: 0 });
    f.frequency.setValueAtTime(from, at);
    f.frequency.exponentialRampToValueAtTime(till, at + len);
    g.gain.setValueAtTime(0, at);
    g.gain.linearRampToValueAtTime(level, at + attack);
    g.gain.exponentialRampToValueAtTime(0.0005, at + len);
    n.connect(f).connect(g).connect(to);
    n.start(at, Math.random() * 0.5);
    n.stop(at + len + 0.02);
  }

  // Effects. Each takes the moment it is heard.
  paper(at: number) {
    this.hiss(this.effects, "bandpass", 1800, 500, at, 0.12, 0.5);
    this.tone(this.effects, "sine", 190, at, 0.08, 0.35, 90);
  }
  card(at: number) {
    this.hiss(this.effects, "bandpass", 700, 3200, at, 0.2, 0.22, 0.12);
    this.hiss(this.effects, "lowpass", 1600, 400, at + 0.19, 0.06, 0.4);
  }
  token(at: number, n: number) {
    this.tone(this.effects, "triangle", freq(76 + ((n * 5) % 12)), at, 0.12, 0.22);
    this.hiss(this.effects, "highpass", 3000, 2000, at, 0.03, 0.12);
  }
  stamp(at: number) {
    this.tone(this.effects, "sine", 150, at, 0.4, 1, 42);
    this.hiss(this.effects, "lowpass", 2400, 160, at, 0.22, 0.9);
    this.tone(this.effects, "square", 95, at, 0.07, 0.2, 60);
  }
  curtain(at: number) {
    this.hiss(this.effects, "bandpass", 500, 2600, at, 0.6, 0.3, 0.25);
    for (let i = 0; i < 6; i++) this.tone(this.effects, "sine", 2300 + i * 130, at + 0.08 + i * 0.07, 0.05, 0.05);
  }
  doorbell(at: number) {
    this.#bell(76, at, 0.3);
    this.#bell(72, at + 0.28, 0.3);
  }
  glass(at: number) {
    for (const d of [0, 0.17, 0.34]) this.#bell(96, at + d, 0.16);
  }
  truth(at: number) {
    [67, 72, 76, 84].forEach((n, i) => this.#bell(n, at + i * 0.09, 0.28));
  }
  ready(at: number) {
    this.tone(this.effects, "sine", 520, at, 0.09, 0.2, 780);
  }
  tick(at: number) {
    this.tone(this.effects, "square", 1500, at, 0.03, 0.07);
    this.tone(this.effects, "sine", 800, at, 0.05, 0.2);
  }
  gong(at: number) {
    for (const [f, l] of [[196, 0.4], [294, 0.22], [415, 0.12], [622, 0.06]] as const) this.tone(this.effects, "sine", f, at, 1.8, l, f * 0.995);
  }
  fanfare(at: number) {
    ([[67, 0], [67, 0.14], [67, 0.28], [72, 0.42], [76, 0.7], [72, 0.84], [79, 0.98]] as const).forEach(([n, d], i) => {
      const len = i === 6 ? 1.1 : 0.24;
      for (const m of [n, n - 5, n - 12]) this.reed(this.effects, m, at + d, len, 0.08);
    });
    this.stamp(at + 0.98);
  }
  #bell(n: number, at: number, level: number) {
    this.tone(this.effects, "sine", freq(n), at, 0.9, level);
    this.tone(this.effects, "sine", freq(n) * 2.76, at, 0.3, level * 0.3);
  }

  /** Accordion: two reeds a little out of tune. */
  reed(to: AudioNode, midi: number, at: number, len: number, level: number) {
    const f = new BiquadFilterNode(this.ctx, { type: "lowpass", frequency: 2200 });
    const g = new GainNode(this.ctx, { gain: 0 });
    g.gain.setValueAtTime(0, at);
    g.gain.linearRampToValueAtTime(level, at + 0.025);
    g.gain.setValueAtTime(level, at + Math.max(0.03, len - 0.05));
    g.gain.linearRampToValueAtTime(0, at + len);
    f.connect(g).connect(to);
    for (const detune of [-7, 7]) {
      const o = new OscillatorNode(this.ctx, { type: "sawtooth", frequency: freq(midi), detune });
      o.connect(f);
      o.start(at);
      o.stop(at + len + 0.02);
    }
  }

  /** Plays one eighth of the tune. */
  step(n: number, at: number, mood: Mood) {
    const i = n % TUNE.length;
    const bar = Math.floor(i / 4);
    const pass = Math.floor(n / TUNE.length);
    const [root, ...chord] = CHORDS[HARMONY[bar]];
    const beat = i % 4;
    if (beat === 0) this.tone(this.music, "triangle", freq(root), at, 0.26, 0.5);
    if (beat === 2) this.tone(this.music, "triangle", freq(root + (bar % 2 ? 7 : -5)), at, 0.22, 0.42);
    if (beat % 2) for (const c of chord) this.reed(this.music, c, at, 0.1, 0.055);
    this.hiss(this.music, "highpass", 7000, 6000, at, beat % 2 ? 0.05 : 0.02, 0.07);
    if (mood === "think" && pass % 2 === 0) return; // half of the time only the bass walks
    const note = TUNE[i];
    if (!note) return;
    let len = 1;
    while (len < 4 && i + len < TUNE.length && TUNE[i + len] === 0) len++;
    if (pass % 2) {
      this.tone(this.music, "triangle", freq(note + 12), at, 0.3, 0.22);
      this.tone(this.music, "sine", freq(note + 24), at, 0.1, 0.08);
    } else this.reed(this.music, note, at, len * EIGHTH * 0.85, 0.13);
  }
}

// An original polka for a yard with a cat: 32 bars, four eighths each, 0 holds or rests.
export const EIGHTH = 60 / 112 / 2;
const CHORDS: Record<string, number[]> = {
  C: [48, 60, 64, 67], F: [41, 60, 65, 69], G: [43, 59, 62, 65], D: [50, 60, 62, 66], d: [50, 62, 65, 69], a: [45, 60, 64, 69], E: [40, 59, 62, 68],
};
const A = "CCGGdGCC";
const HARMONY = (A + A + "aEaaDDGG" + A).split("");
const first = [76, 0, 79, 76, 72, 74, 76, 0, 74, 0, 77, 74, 71, 72, 74, 0, 77, 0, 81, 77, 79, 77, 76, 74];
const half = [...first, 76, 72, 67, 71, 72, 0, 0, 67];
const close = [...first, 76, 74, 71, 74, 72, 0, 84, 0];
const bridge = [81, 80, 81, 0, 83, 80, 76, 0, 81, 83, 84, 81, 76, 0, 0, 0, 78, 0, 81, 78, 74, 76, 78, 0, 79, 71, 74, 79, 77, 0, 74, 0];
export const TUNE = [...half, ...close, ...bridge, ...close];

let band: Band | undefined;
let record: HTMLAudioElement | undefined; // set once the server turns out to have music
const THEME = "theme.mp3"; // plays in the lobby and the finale, the other tracks take turns by round
let turn = -1; // round, -1 for the theme
let skipped = 0;
export const tracks = $state<{ all: string[] }>({ all: [] });

/** Puts on the track of the moment. The same track goes on from where it stopped. */
function choose() {
  if (!record) return;
  const n = tracks.all.length;
  const rounds = tracks.all[0] === THEME && n > 1 ? 1 : 0; // where the tracks of the rounds begin
  const first = turn < 0 ? 0 : rounds + (turn % (n - rounds));
  const src = `/music/${tracks.all[(first + skipped) % n]}`;
  if (new URL(record.src, location.href).pathname !== src) record.src = src;
}

export function setTurn(round: number) {
  if (round !== turn) skipped = 0;
  turn = round;
  choose();
  level();
}

export function nextTrack() {
  skipped++;
  choose();
  level();
}
let mood: Mood = "off";
let next = 0; // when the coming eighth is due
let n = 0;

function pump() {
  if (!band || band.ctx.state !== "running" || mood === "off" || !sound.music || record) return;
  const now = band.ctx.currentTime;
  if (next < now) next = now + 0.05; // the tab slept: do not catch up
  while (next < now + 0.35) {
    band.step(n++, next, mood);
    next += EIGHTH;
  }
}

let pause = 0;
function level() {
  if (!band) return;
  const now = band.ctx.currentTime;
  const on = sound.music && mood !== "off";
  const to = !on ? 0 : (mood === "yard" ? 0.55 : 0.38) * (record ? 0.8 : 1);
  clearTimeout(pause);
  if (record && on && band.ctx.state === "running") void record.play().catch(() => {});
  else pause = setTimeout(() => record?.pause(), 1200);
  band.music.gain.cancelScheduledValues(now);
  band.music.gain.setTargetAtTime(to, now, 0.25);
}

export function setMood(m: Mood) {
  if (m !== "off" && mood === "off") n = 0; // start the tune from the top
  mood = m;
  level();
}

/** Plays an effect after a delay in seconds, together with its animation. */
export function play(what: (b: Band, at: number) => void, delay = 0) {
  if (band && band.ctx.state === "running" && sound.effects) what(band, band.ctx.currentTime + 0.02 + delay);
}

/** The announcer speaks through the same mixer, and only when people have sound on. */
export const studio = () => (band?.ctx.state === "running" ? band : undefined);

/** Starts the sound for a television. Returns what stops it. */
export function open(): () => void {
  const ctx = new AudioContext();
  band = new Band(ctx);
  n = 0;
  next = 0;
  level();
  const look = () => {
    sound.blocked = ctx.state === "suspended";
    level();
  };
  const file = new Audio();
  file.loop = true;
  api<string[]>("/api/music").then((all) => {
    if (!all.length || !band || band.ctx !== ctx) return;
    tracks.all = all.sort((a, b) => Number(b === THEME) - Number(a === THEME)); // the rest keeps its order
    ctx.createMediaElementSource(file).connect(band.music);
    record = file;
    choose();
    level();
  }, () => {});
  const wake = () => void ctx.resume();
  ctx.onstatechange = look;
  setTimeout(look, 300); // a context allowed to play needs a moment to start
  const timer = setInterval(pump, 80);
  addEventListener("pointerdown", wake);
  addEventListener("keydown", wake);
  return () => {
    clearInterval(timer);
    removeEventListener("pointerdown", wake);
    removeEventListener("keydown", wake);
    ctx.onstatechange = null;
    clearTimeout(pause);
    file.pause();
    record = undefined;
    void ctx.close();
    band = undefined;
    mood = "off";
  };
}
export { level as applyChoice };
