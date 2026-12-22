// The announcer of the yard: short recorded lines that tell people where to look. The files
// lie on the server in voice/<language>, their names say when they are heard:
// <moment>-<m|f|mf>-<number>.mp3. No file for a moment means silence, and the game goes on.
import { api } from "./net.svelte";
import { sound, studio } from "./sound.svelte";

const GAP = 2500; // between two lines
const LATE = 1500; // a line that could not start in time is not needed any more

/** Files of the current language. */
export const lines = $state<{ all: string[] }>({ all: [] });
let bytes = new Map<string, ArrayBuffer>();
let folder = "";
let room = "";

type How = {
  delay?: number; // seconds, to come after an effect
  urgent?: boolean; // interrupts whatever is said now
  now?: boolean; // at once or not at all: somebody is about to speak
  hint?: boolean; // a reminder: it stops as soon as its moment is over
  quiet?: boolean;
};
let current: { stop: () => void; hint: boolean } | undefined;
let endedAt = -GAP;
const planned = new Set<number>();

/** Loads the lines of a language in the background, one after another. */
export async function hire(lang: string, code: string) {
  room = code;
  if (folder === lang) return;
  folder = lang;
  bytes = new Map();
  lines.all = [];
  const all = await api<string[]>(`/api/voice/${lang}`).catch(() => []);
  if (folder !== lang) return;
  lines.all = all;
  const soon = (name: string) => Number(!name.startsWith("lobby-")); // the lobby comes first
  for (const name of all.toSorted((a, b) => soon(a) - soon(b))) {
    const r = await fetch(`/voice/${lang}/${name}`).catch(() => undefined);
    if (folder !== lang) return;
    if (r?.ok) bytes.set(name, await r.arrayBuffer());
  }
}

const voiceOf = (name: string) => name.match(/-(m|f|mf)-\d+\.mp3$/)?.[1];
const cueOf = (name: string) => name.replace(/-(m|f|mf)-\d+\.mp3$/, "");

/** Takes a line this company has not heard yet, better in the other voice. */
export function choose(pool: string[], said: string[], random = Math.random): string | undefined {
  let left = pool.filter((l) => !said.includes(l));
  if (!left.length) left = pool.filter((l) => l !== said.findLast((s) => pool.includes(s)));
  if (!left.length) left = pool;
  const last = voiceOf(said.at(-1) ?? "");
  const other = left.filter((l) => voiceOf(l) !== last);
  if (other.length) left = other;
  return left[Math.floor(random() * left.length)];
}

// The second match in a row and a reloaded page go on from what has been said.
const key = () => `hoaxial:said:${room}`;
const heard = (): string[] => JSON.parse(sessionStorage.getItem(key()) ?? "[]");
function remember(name: string, pool: string[]) {
  let said = heard();
  if (pool.every((l) => said.includes(l))) said = said.filter((l) => !pool.includes(l)); // a new lap
  sessionStorage.setItem(key(), JSON.stringify([...said.filter((l) => l !== name), name]));
}

/** Says a line of one of the moments, or the very file that is named. */
export function say(moment: string | string[], how: How = {}) {
  const wanted = [moment].flat();
  const due = performance.now() + (how.delay ?? 0) * 1000;
  const plan = (ms: number) => {
    const id = window.setTimeout(() => {
      planned.delete(id);
      attempt();
    }, ms);
    planned.add(id);
  };
  const attempt = () => {
    if (!sound.voice || !studio()) return;
    const now = performance.now();
    if (how.urgent) current?.stop();
    else if (current || (!how.now && now - endedAt < GAP)) {
      if (!how.now && now - due < LATE) plan(100);
      return;
    }
    const fit = lines.all.filter((l) => wanted.includes(l) || wanted.includes(cueOf(l)));
    const pool = fit.filter((l) => bytes.has(l));
    const name = choose(pool, heard());
    if (!name) {
      if (fit.length && now - due < LATE) plan(100); // still loading
      return;
    }
    remember(name, pool);
    void speak(name, how);
  };
  plan((how.delay ?? 0) * 1000);
}

async function speak(name: string, how: How) {
  const band = studio()!;
  let stopped = false;
  const mine = { hint: !!how.hint, stop: () => void (stopped = true) };
  const done = () => {
    if (current !== mine) return;
    current = undefined;
    endedAt = performance.now();
    band.duck(false);
  };
  mine.stop = () => {
    stopped = true;
    done();
  };
  current = mine;
  const buffer = await band.ctx.decodeAudioData(bytes.get(name)!.slice(0)).catch(() => undefined);
  if (!buffer || stopped) return done();
  const source = new AudioBufferSourceNode(band.ctx, { buffer });
  const gain = new GainNode(band.ctx, { gain: how.quiet ? 0.5 : 1 });
  source.connect(gain).connect(band.voice);
  source.onended = done;
  mine.stop = () => {
    gain.gain.setTargetAtTime(0, band.ctx.currentTime, 0.04);
    source.stop(band.ctx.currentTime + 0.15);
    done();
  };
  band.duck(true);
  source.start();
}

/** The scene has changed: what was planned for it is forgotten, reminders stop. */
export function forget() {
  for (const id of planned) clearTimeout(id);
  planned.clear();
  if (current?.hint) current.stop();
}

export function hush() {
  forget();
  current?.stop();
}
