<script lang="ts">
  // Sound of the television: music between speeches, effects in step with the animations,
  // two switches. During a speech the music stops, so that people can hear each other.
  import { onMount } from "svelte";
  import { t } from "./lib/i18n.svelte";
  import { clock, type Room } from "./lib/net.svelte";
  import { applyChoice, open, play, setMood, sound, toggle } from "./lib/sound.svelte";

  type Props = { room: Room; truth?: number; curtains: number[] }; // curtains: when each one opens, seconds
  let { room, truth, curtains }: Props = $props();

  onMount(open);
  const k = matchMedia("(prefers-reduced-motion: reduce)").matches ? 0.4 : 1; // as in tv.css

  const table = $derived(room.state?.table);
  const phase = $derived(table?.phase);
  const people = $derived(room.state?.seats.length ?? 0);
  const waiting = $derived(phase === "speech" ? -1 : (table?.pending?.length ?? -1));
  const scene = $derived(table ? `${table.round} ${phase} ${table.speaker ?? ""} ${table.step}` : "lobby");
  const left = $derived(!table || room.state?.paused || phase === "over" ? -1 : Math.max(0, Math.ceil((room.deadline - clock.now) / 1000)));

  $effect(() => {
    const quiet = phase === "speech" || room.state?.paused || room.status !== "online";
    setMood(quiet ? "off" : phase === "vote" || phase === "guess" || phase === "cards" ? "think" : "yard");
  });

  // Every watcher skips what was already there when the screen opened.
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
    if (!start || !table) return;
    if (phase === "cards") {
      for (const d of [0.1, 2, 2.25]) play((b, at) => b.paper(at), d * k + 0.25);
    } else if (phase === "speech") {
      play((b, at) => b.glass(at));
      if (table.step === 0) {
        const seen = [0, 0];
        for (const c of table.cards ?? []) play((b, at) => b.card(at), (0.2 + seen[c.side]++ * 0.25 + c.side * 0.12) * k + 0.4);
      }
    } else if (phase === "vote") {
      play((b, at) => b.gong(at));
    } else if (phase === "clues" && table.result) {
      const r = table.result;
      if (k === 1) for (const s of [0, 1]) for (let i = 0; i < r.votes[s] + r.bonus[s]; i++) play((b, at) => b.token(at, i + s * 3), 0.6 + i * 0.09 + s * 0.05);
      play((b, at) => b.stamp(at), 1.9 * k + 0.22);
      for (const d of [2.7, 3]) play((b, at) => b.paper(at), d * k + 0.25);
    } else if (phase === "guess") {
      play((b, at) => b.curtain(at));
    } else if (phase === "over") {
      for (const d of curtains) play((b, at) => b.curtain(at), d * k);
      play((b, at) => b.fanfare(at), Math.max(...curtains) * k + 0.8);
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
  <button aria-pressed={sound.effects} aria-label={t("sounds")} title={t("sounds")} onclick={() => flip("effects")}>
    <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 9v6h4l5 4V5L8 9z" /><path d="M17 9a4 4 0 010 6M19.5 6a8 8 0 010 12" />{#if !sound.effects}<path d="M2 2l20 20" />{/if}</svg>
  </button>
{/if}
