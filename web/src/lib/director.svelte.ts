// Who does what on the television and when. It knows only what everybody sees on the
// table: a secret can never show in a face.
import type { TableView } from "./game.gen";
import { any, between, Life, type Act, type Look } from "./life.svelte";
import { mode, pace } from "./motion.svelte";
import type { Seat } from "./server.gen";

export interface Stage {
  seats: Seat[];
  windows: number[]; // which seat each window shows, -1 for a free one
  table?: TableView;
  paused: boolean;
  truth: boolean; // the hidden card of the speaker is open
  reveal: number; // seconds before the last curtain opens
  fresh: boolean; // the stage was already like this when the screen opened
}

const TENANTS: Act[] = ["lamp", "spy", "cat", "pigeon", "water"];
const GREETING = 3500;
const TRUTH = 5500;

export class Director {
  life = new Life();
  greetings = $state<Record<number, number>>({}); // window to the number of a greeting
  truth = $state(false); // "checked, this is true" is said right now
  plane = $state<{ from: number; to: number }>();
  stray = $state(false); // the cat walks past
  #scene = "";
  #lastTenant: Act | undefined;
  #strayAt = performance.now() + 45_000;
  #openAt = 0; // when all the curtains of the finale are open

  constructor(stage: () => Stage | undefined) {
    let names: string[] | undefined, pending: number[] = [], truth: boolean | undefined;

    $effect(() => this.life.run(() => this.#idle(stage())));

    $effect(() => {
      const s = stage();
      if (!s) return;
      const now = s.windows.map((i) => s.seats[i]?.name ?? "");
      if (names && !s.table) now.forEach((n, w) => n && !names!.includes(n) && this.#welcome(w, now));
      names = now;
    });

    $effect(() => {
      const s = stage();
      const t = s?.table;
      const waits = t && t.phase !== "speech" ? (t.pending ?? []) : [];
      const scene = t ? `${t.round} ${t.phase} ${t.step}` : "";
      if (scene === this.#scene) for (const p of pending) if (!waits.includes(p)) this.life.cue(p, "nod");
      pending = waits;
      if (!s || scene === this.#scene) return;
      this.#scene = scene;
      this.life.clear(); // nobody finishes an old chat over a new case
      this.plane = undefined;
      this.stray = false;
      if (t && !s.fresh) this.#open(t, s);
      else if (t?.phase === "over") this.#openAt = performance.now();
    });

    $effect(() => {
      const s = stage();
      if (!s) return;
      const now = s.truth;
      if (now && truth === false) {
        this.truth = true;
        setTimeout(() => (this.truth = false), TRUTH);
        const t = s.table!;
        this.life.cue(t.debaters[1 - t.debaters.indexOf(t.speaker!)], "gasp", 250);
        for (const p of this.#judges(t)) if (Math.random() < 0.6) this.life.cue(p, "nod", between(700, 1800));
      }
      if (!now) this.truth = false;
      truth = now;
    });
  }

  #judges = (t: TableView) => t.players.map((_, i) => i).filter((i) => !t.debaters.includes(i));

  /** Two columns of windows in the lobby: which way a neighbour is. */
  #towards(from: number, to: number): Look {
    const x = (to % 2) - (from % 2), y = Math.floor(to / 2) - Math.floor(from / 2);
    const far = Math.max(1, Math.abs(x), Math.abs(y));
    return [x / far, y / far];
  }

  #welcome(w: number, names: string[]) {
    this.greetings[w] = any([0, 1, 2]);
    setTimeout(() => delete this.greetings[w], GREETING);
    this.life.cue(w, "hello");
    names.forEach((n, i) => {
      if (!n || i === w) return;
      this.life.face(i, this.#towards(i, w), 2600);
      if (Math.random() < 0.5) this.life.cue(i, "nod", between(600, 1300));
    });
  }

  /** A new scene begins. */
  #open(t: TableView, s: Stage) {
    const all = t.players.map((_, i) => i);
    if (t.phase === "cards") for (const i of all) this.life.face(i, [1, 0], 5000);
    if (t.phase === "clues" && t.result) {
      const hit = 2220; // the stamp lands, see Verdict.svelte and tv.css
      for (const i of all) this.life.face(i, [1, 0.3], hit + 1500);
      for (const i of all) this.life.cue(i, "jump", hit + between(0, 140));
      this.life.cue(t.debaters[t.result.winner], "cheer", hit + 900);
      this.life.cue(t.debaters[1 - t.result.winner], "sulk", hit + 1100);
      for (const p of this.#judges(t)) this.life.cue(p, any(["clap", "nod"]), hit + between(1000, 1700));
    }
    if (t.phase === "over") {
      const open = s.reveal * 1000 * pace() + 900;
      this.#openAt = performance.now() + open + 3500;
      for (const i of all) this.life.cue(i, t.final!.winners.includes(i) ? "cheer" : "clap", open + (t.final!.winners.includes(i) ? 0 : between(300, 900)));
    }
  }

  /** One small thing, then a pause of a random length. */
  #idle(s?: Stage): number {
    if (!s || s.paused) return 1500;
    const t = s.table;
    if (!t) return this.#lobby(s);
    const all = t.players.map((_, i) => i).filter((i) => this.life.free(i));
    if (!all.length) return 800;
    if (t.phase === "speech") {
      const speaker = t.speaker!;
      if (this.life.free(speaker)) {
        this.life.cue(speaker, any(["talk", "talk", "argue"]));
        return between(1200, 2000);
      }
      // The others hardly move: everybody should watch the speaker.
      if (Math.random() < 0.35) this.life.cue(any(all), "blink");
      return between(1200, 2000);
    }
    if (t.phase === "over") {
      if (performance.now() < this.#openAt) return 700;
      const who = any(all);
      this.life.cue(who, any(t.final!.winners.includes(who) ? ["cheer", "cheer", "quirk"] : ["clap", "quirk", "blink", "nod"]));
      return between(900, 2200);
    }
    if (this.life.busy() >= 2) return 500;
    const late = (t.pending ?? []).filter((i) => this.life.free(i));
    if (t.phase === "guess") {
      if (late.length) this.life.cue(any(late), "peep");
      return between(1500, 3500);
    }
    if (late.length && late.length <= 2 && Math.random() < 0.45) this.life.cue(any(late), any(["yawn", "tap"]));
    else this.life.cue(any(all), any(["blink", "blink", "quirk", "glance"]));
    this.#cat(90_000);
    return between(800, 2400);
  }

  #lobby(s: Stage): number {
    const free = s.windows.flatMap((p, w) => (p < 0 && this.life.free(w) ? [w] : []));
    const taken = s.windows.flatMap((p, w) => (p >= 0 && this.life.free(w) ? [w] : []));
    const enough = s.seats.length >= 3;
    const quiet = this.life.busy() + (this.plane ? 1 : 0) + (this.stray ? 1 : 0);
    if (quiet >= 3) return 600;
    const dice = Math.random();
    if (free.length && (!taken.length || dice < 0.42)) {
      this.#lastTenant = any(TENANTS.filter((a) => a !== this.#lastTenant && !(a === "cat" && this.stray)));
      this.life.cue(any(free), this.#lastTenant);
    } else if (taken.length > 1 && dice < 0.68) this.#chat(taken);
    else if (taken.length > 1 && dice < 0.76 && !this.plane) this.#throw(any(taken), s);
    else if (taken.length) this.life.cue(any(taken), any(enough ? ["tap", "yawn", "quirk", "glance", "quirk"] : ["quirk", "blink", "glance", "quirk"]));
    this.#cat(50_000);
    return enough ? between(500, 1500) : between(700, 2200);
  }

  #chat(taken: number[]) {
    const a = any(taken);
    const b = taken.find((w) => w === (a ^ 1)) ?? any(taken.filter((w) => w !== a));
    this.life.face(a, this.#towards(a, b), 5600);
    this.life.face(b, this.#towards(b, a), 5600);
    this.life.cue(a, "chat");
    this.life.cue(b, "nod", 1200);
    this.life.cue(b, "chat", 2900);
    this.life.cue(a, any(["nod", "quirk"]), 4000);
  }

  #throw(from: number, s: Stage) {
    const to = any(s.windows.map((_, w) => w).filter((w) => w !== from));
    this.life.face(from, this.#towards(from, to), 2600);
    this.life.cue(from, "throw");
    this.life.after(500, () => (this.plane = { from, to }));
    this.life.after(2100, () => {
      this.plane = undefined;
      this.life.cue(to, s.windows[to] < 0 ? "spy" : "gasp");
    });
  }

  #cat(every: number) {
    if (this.stray || performance.now() < this.#strayAt) return;
    this.stray = true;
    this.life.after(15_000, () => {
      this.stray = false;
      this.#strayAt = performance.now() + every * between(0.8, 1.6);
    });
  }

  /** Where a person looks: at an event, otherwise at the one who speaks. */
  look(w: number, table?: TableView): Look | undefined {
    if (mode() !== "full") return;
    return this.life.looks[w] ?? (table?.phase === "speech" && table.speaker !== w ? [0, -1] : undefined);
  }
}
