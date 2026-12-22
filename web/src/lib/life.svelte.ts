// Life between the events. The house gives short acts to its people, one or two at a time:
// a quiet picture, and a weak television draws only what moves. life.css shows the acts.
import { mode } from "./motion.svelte";

/** Length of every act in milliseconds; the styles get it as --t. */
const LENGTH = {
  // anybody
  blink: 260, glance: 1900, quirk: 2600, nod: 900, yawn: 2800, tap: 2200, gasp: 1500, jump: 700,
  // a speaker and a talk between neighbours
  talk: 2600, argue: 3000, chat: 2800, attend: 2800,
  // after the verdict and in the finale
  cheer: 3400, sulk: 3200, clap: 2800,
  // windows
  hello: 2600, peep: 2400, throw: 1100,
  // free windows: people of the yard who do not play
  lamp: 6000, spy: 5200, cat: 7000, pigeon: 5200, water: 5600,
} as const;
export type Act = keyof typeof LENGTH;
export type Look = [x: number, y: number]; // each from -1 to 1

export class Life {
  acts = $state<Record<number, Act>>({});
  looks = $state<Record<number, Look>>({});
  #timers = new Set<number>();
  #turn: Record<string, number> = {}; // so that an old timer does not end a new act

  after(ms: number, what: () => void) {
    const id = window.setTimeout(() => {
      this.#timers.delete(id);
      what();
    }, ms);
    this.#timers.add(id);
  }

  /** Gives an act to a window. A later one takes over. */
  cue(who: number, act: Act, delay = 0) {
    if (mode() !== "full") return;
    if (delay > 0) return this.after(delay, () => this.cue(who, act));
    this.acts[who] = act;
    this.#until(`act${who}`, LENGTH[act], () => delete this.acts[who]);
  }

  face(who: number, look: Look, ms: number) {
    if (mode() !== "full") return;
    this.looks[who] = look;
    this.#until(`look${who}`, ms, () => delete this.looks[who]);
  }

  #until(key: string, ms: number, end: () => void) {
    const turn = (this.#turn[key] = (this.#turn[key] ?? 0) + 1);
    this.after(ms, () => {
      if (this.#turn[key] === turn) end();
    });
  }

  /** Calls next again and again; it returns the pause before the next call. */
  run(next: () => number): () => void {
    let timer = 0;
    const turn = () => {
      const pause = mode() === "full" && !document.hidden ? next() : 1000;
      timer = window.setTimeout(turn, pause);
    };
    timer = window.setTimeout(turn, 700);
    return () => {
      clearTimeout(timer);
      this.clear();
    };
  }

  clear() {
    this.#timers.forEach(clearTimeout);
    this.#timers.clear();
    this.acts = {};
    this.looks = {};
  }

  busy = () => Object.keys(this.acts).length;
  free = (who: number) => !(who in this.acts);
}

export const length = (act?: Act) => (act ? LENGTH[act] : 0);
export const between = (a: number, b: number) => a + Math.random() * (b - a);
export const any = <T>(list: readonly T[]): T => list[Math.floor(Math.random() * list.length)];

/** Small acts for a few portraits on a phone. */
export function idle(life: Life, who: () => number[], acts: readonly Act[] = ["blink", "blink", "glance", "quirk"]) {
  return life.run(() => {
    const list = who().filter(life.free);
    if (list.length && life.busy() < 2) life.cue(any(list), any(acts));
    return between(700, 2200);
  });
}
