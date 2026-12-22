import { setRoom } from "./motion.svelte";
import type { Move, State } from "./server.gen";

export async function api<T>(path: string, body?: unknown): Promise<T> {
  let res: Response;
  try {
    res = await fetch(path, body === undefined ? {} : { method: "POST", body: JSON.stringify(body) });
  } catch {
    throw new Error("other");
  }
  const out = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(out.error ?? "other");
  return out;
}

const seatKey = (code: string) => `hoaxial:seat:${code}`;
export const seat = {
  get: (code: string) => localStorage.getItem(seatKey(code)),
  set: (code: string, token: string) => localStorage.setItem(seatKey(code), token),
  drop: (code: string) => localStorage.removeItem(seatKey(code)),
};

/** Cases this television has shown, oldest first: the next room starts with fresh ones. */
export const seen = {
  list: (): string[] => {
    try {
      const v = JSON.parse(localStorage.getItem("hoaxial:seen") ?? "[]");
      return Array.isArray(v) ? v : [];
    } catch {
      return [];
    }
  },
  add: (name: string) =>
    localStorage.setItem("hoaxial:seen", JSON.stringify([...seen.list().filter((c) => c !== name), name].slice(-60))),
};

/** Room connection that comes back by itself. The server always sends a full state. */
export class Room {
  state = $state.raw<State | null>(null);
  status = $state<"connecting" | "online" | "lost" | "gone" | "no_seat">("connecting");
  error = $state("");
  /** Local time when the clock reaches zero. */
  deadline = $state(0);

  #socket: WebSocket | null = null;
  #retry = 0;
  #timer = 0;
  #closed = false;

  constructor(
    readonly code: string,
    readonly token: string,
  ) {
    this.#connect();
    document.addEventListener("visibilitychange", this.#wake);
    window.addEventListener("online", this.#wake);
  }

  close() {
    this.#closed = true;
    setRoom();
    clearTimeout(this.#timer);
    this.#socket?.close();
    document.removeEventListener("visibilitychange", this.#wake);
    window.removeEventListener("online", this.#wake);
  }

  send(move: Partial<Move> & { type: string }) {
    this.error = "";
    if (this.#socket?.readyState === WebSocket.OPEN) this.#socket.send(JSON.stringify(move));
  }

  // A phone that was asleep should not wait for the next attempt.
  #wake = () => {
    if (!document.hidden && this.status === "lost") {
      clearTimeout(this.#timer);
      this.#connect();
    }
  };

  #connect() {
    const url = `${location.protocol === "https:" ? "wss" : "ws"}://${location.host}/api/rooms/${this.code}/ws`;
    const socket = new WebSocket(url);
    this.#socket = socket;
    socket.onopen = () => socket.send(JSON.stringify({ token: this.token }));
    socket.onmessage = (e) => {
      const m = JSON.parse(e.data);
      if (m.type === "error") {
        this.error = m.error;
        return;
      }
      this.#retry = 0;
      this.status = "online";
      clock.now = Date.now();
      this.deadline = clock.now + m.timeLeft;
      setRoom(!m.still);
      this.state = m;
    };
    socket.onclose = (e) => {
      if (this.#closed || socket !== this.#socket) return;
      void this.#lost(e.code === 1008);
    };
  }

  async #lost(refused: boolean) {
    this.status = "lost";
    try {
      await api(`/api/rooms/${this.code}`);
      if (refused) {
        this.status = "no_seat";
        return;
      }
    } catch (e) {
      if ((e as Error).message === "no_such_room") {
        this.status = "gone";
        return;
      }
    }
    if (this.#closed) return;
    this.#timer = window.setTimeout(() => this.#connect(), Math.min(500 * 2 ** this.#retry++, 8000));
  }
}

export const clock = $state({ now: Date.now() });
setInterval(() => (clock.now = Date.now()), 250);
