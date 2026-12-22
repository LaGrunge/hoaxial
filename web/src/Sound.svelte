<script lang="ts">
  // Sound of the television: music between speeches, effects in step with the animations,
  // two switches. During a speech the music stops, so that people can hear each other.
  import { onMount } from "svelte";
  import { t } from "./lib/i18n.svelte";
  import { clock, type Room } from "./lib/net.svelte";
  import { pace } from "./lib/motion.svelte";
  import { applyChoice, open, play, nextTrack, setMood, setTurn, sound, toggle, tracks } from "./lib/sound.svelte";

  type Props = { room: Room; truth?: number; nudge: boolean; curtains: number[]; fresh: boolean }; // curtains: when each one opens, seconds
  let { room, truth, nudge, curtains, fresh }: Props = $props();

  onMount(open);
  // Delays go with the pace of the pictures. Without animations everything comes at once,
  // so of many equal sounds one is enough.
  const k = $derived(pace());
  const once = $derived(k === 0);

  const table = $derived(room.state?.table);
  const phase = $derived(table?.phase);
  const people = $derived(room.state?.seats.length ?? 0);
  const waiting = $derived(phase === "speech" ? -1 : (table?.pending?.length ?? -1));
  const scene = $derived(table ? `${table.round} ${phase} ${table.speaker ?? ""} ${table.step}` : "lobby");
  const left = $derived(!table || room.state?.paused || room.state?.untimed || phase === "over" ? -1 : Math.max(0, Math.ceil((room.deadline - clock.now) / 1000)));

  $effect(() => {
    const quiet = phase === "speech" || room.state?.paused || room.status !== "online";
    setMood(quiet ? "off" : phase === "vote" || phase === "guess" || phase === "case" || phase === "cards" ? "think" : "yard");
  });

  // The first track differs from room to room.
  $effect(() => {
    if (room.state) setTurn(!table || phase === "over" ? -1 : table.round + Number(room.state.code));
  });

  // Every watcher skips what was already there when the screen opened.
  // The last one is called by the doorbell.
  $effect(() => {
    if (nudge) play((b, at) => b.doorbell(at));
  });
  let oldWarm: boolean | undefined;
  $effect(() => {
    const done = room.state?.warmup?.done;
    if (done && oldWarm === false) play((b, at) => b.stamp(at));
    oldWarm = done;
  });
  let oldPeople: number | undefined, oldWaiting: number | undefined, oldScene: string | undefined, oldTruth: number | undefined, oldLeft = -1;
  $effect(() => {
    if (!room.state) return;
    if (oldPeople !== undefined && people > oldPeople) play((b, at) => b.doorbell(at));
    oldPeople = people;
  });
  $effect(() => {
    if (oldWaiting !== undefined && waiting >= 0 && waiting < oldWaiting) play((b, at) => b.ready(at));
    oldWaiting = waiting;
  });
  $effect(() => {
    if (truth !== undefined && truth !== oldTruth && oldScene !== undefined) play((b, at) => b.truth(at));
    oldTruth = truth;
  });
  $effect(() => {
    if (left !== oldLeft && left >= 0 && oldLeft > left) {
      if (left === 0) play((b, at) => b.gong(at));
      else if (left <= 5) play((b, at) => b.tick(at));
    }
    oldLeft = left;
  });
  $effect(() => {
    if (!room.state || scene === oldScene) return;
    const start = oldScene !== undefined;
    oldScene = scene;
    if (!start || !table || fresh) return;
    const land = once ? 0 : k === 1 ? 1 : 0.5; // how long a thing flies before it is heard
    if (phase === "case") {
      play((b, at) => b.paper(at), 0.1 * k + 0.25 * land);
    } else if (phase === "cards") {
      for (const d of once ? [0] : [0.1, 2, 2.25]) play((b, at) => b.paper(at), d * k + 0.25 * land);
    } else if (phase === "speech") {
      play((b, at) => b.glass(at));
      if (table.step === 0) {
        const seen = [0, 0];
        for (const c of (table.cards ?? []).slice(0, once ? 1 : undefined)) play((b, at) => b.card(at), (0.2 + seen[c.side]++ * 0.25 + c.side * 0.12) * k + 0.4 * land);
      }
    } else if (phase === "vote") {
      play((b, at) => b.gong(at));
    } else if (phase === "clues" && table.result) {
      const r = table.result;
      if (k === 1) for (const s of [0, 1]) for (let i = 0; i < r.votes[s] + r.bonus[s]; i++) play((b, at) => b.token(at, i + s * 3), 0.6 + i * 0.09 + s * 0.05);
      play((b, at) => b.stamp(at), 1.9 * k + 0.32 * land);
      for (const d of once ? [] : [2.7, 3]) play((b, at) => b.paper(at), d * k + 0.25 * land);
    } else if (phase === "guess") {
      play((b, at) => b.curtain(at));
    } else if (phase === "over") {
      for (const d of once ? [0] : curtains) play((b, at) => b.curtain(at), d * k);
      play((b, at) => b.fanfare(at), Math.max(...curtains) * k + 0.8 * land);
    }
  });

  function flip(what: "music" | "effects") {
    toggle(what);
    applyChoice();
    if (what === "effects") play((b, at) => b.ready(at));
  }
</script>

{#if sound.blocked}
  <button>{t("unmute")}</button>
{:else}
  <button aria-pressed={sound.music} aria-label={t("music")} title={t("music")} onclick={() => flip("music")}>
    <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M9 18V5l11-2v13" /><circle cx="6" cy="18" r="3" /><circle cx="17" cy="16" r="3" />{#if !sound.music}<path d="M2 2l20 20" />{/if}</svg>
  </button>
  {#if sound.music && tracks.all.length > 1}
    <button aria-label={t("nextTrack")} title={t("nextTrack")} onclick={nextTrack}>
      <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 5l10 7-10 7zM19 5v14" /></svg>
    </button>
  {/if}
  <button aria-pressed={sound.effects} aria-label={t("sounds")} title={t("sounds")} onclick={() => flip("effects")}>
    <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 9v6h4l5 4V5L8 9z" /><path d="M17 9a4 4 0 010 6M19.5 6a8 8 0 010 12" />{#if !sound.effects}<path d="M2 2l20 20" />{/if}</svg>
  </button>
{/if}
