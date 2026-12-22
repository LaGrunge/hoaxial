<script lang="ts">
  // An open modifier changes what a verdict raises. The phone says so aloud, but what it
  // means for the role stays behind the curtain: a neighbour may be looking.
  import type { PlayerView } from "./lib/game.gen";
  import { t, x } from "./lib/i18n.svelte";

  let { me }: { me: PlayerView } = $props();
  const table = $derived(me.table);
  const side = $derived(table.debaters.indexOf(me.you));
  const open = $derived((table.cards ?? []).filter((c) => c.kind === "modifier"));
  const added = $derived([
    ...open.map((c) => ({ side: c.side, value: c.value!, secret: false })),
    ...(me.modifier && side >= 0 && !open.some((c) => c.side === side) ? [{ side, value: me.modifier.value!, secret: true }] : []),
  ]);
  const likes = (value: string) => Number(me.role.loves.includes(value)) - Number(me.role.hates.includes(value));
  const before = $derived(Math.sign(likes(table.thesis.values[0]) - likes(table.thesis.values[1])));
</script>

{#if added.length}
  <p class="fresh" role="status">
    <strong>{t("stakesChanged")}</strong>
    {added.map((a) => t(a.side === 0 ? "proAlso" : "conAlso", x(a.value)) + (a.secret ? ` ${t("onlyYou")}` : "")).join(" ")}
    {#if before !== me.wish}<strong>{t("wishChanged")}</strong>{/if}
  </p>
{/if}
