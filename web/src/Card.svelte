<script lang="ts">
  // One playable card. The kind shows in the silhouette and the icon, the name is a joke,
  // the text below it is the rule.
  import type { Snippet } from "svelte";
  import type { Card } from "./lib/game.gen";
  import { t, x, type Key } from "./lib/i18n.svelte";

  type Props = { card: Card; label?: string; fromDeck?: boolean; truth?: boolean; children?: Snippet };
  let { card, label, fromDeck = false, truth = false, children }: Props = $props();
  const icons: Record<string, string> = {
    fact: "M4 5h12M4 10h12M4 15h7",
    complication: "M7 7a3 3 0 1 1 6 0M5 7h10l2 10H3z",
    modifier: "M3 6q7-3 14 0v4q-1 6-7 6t-7-6zM6.500 9.500h2M11.500 9.500h2",
  };
</script>

<div class={["card", card.kind]}>
  <span class="kind">
    <svg viewBox="0 0 20 20" aria-hidden="true"><path d={icons[card.kind]} /></svg>
    <b>{x(card.name)}</b><span>{label ?? t(card.kind as Key)}</span>{#if card.value}<em>{x(card.value)}</em>{/if}{#if fromDeck}<em>{t("fromDeck")}</em>{/if}
  </span>
  <p>{x(card.text)}</p>
  {#if truth}<strong class="truth">{t("itsTrue")}</strong>{/if}
  {@render children?.()}
</div>
