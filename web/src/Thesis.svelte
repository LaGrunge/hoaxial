<script lang="ts">
  // The case on a phone: what happened, what is being decided, what each verdict raises
  // and who the cards call the hero.
  import type { TableCard, Thesis } from "./lib/game.gen";
  import Story from "./Story.svelte";
  import { t, x } from "./lib/i18n.svelte";

  // brief: the decision itself is written next to it
  // cards: open modifiers add their values to the stakes
  let { thesis, won, brief = false, cards = [] }: { thesis: Thesis; won?: number; brief?: boolean; cards?: TableCard[] } = $props();
  const raises = (side: number) =>
    [thesis.values[side], ...cards.filter((c) => c.kind === "modifier" && c.side === side).map((c) => c.value!)].map(x).join(", ");
</script>

<div class="leaf thesis">
  <p>{x(thesis.story)}</p>
  {#if !brief}<h2><small>{t(won === undefined ? "proposed" : "resolved")}</small> {x(won === 1 ? thesis.against : thesis.text)}</h2>{/if}
  {#if won === undefined}
    <p class="stakes"><span class="pro">{t("proRaises", raises(0))}</span><span class="con">{t("conRaises", raises(1))}</span></p>
    {#if !brief}<p class="hero">{t("heroIs", x(thesis.hero))}</p>{/if}
  {/if}
  <details class="whole">
    <summary>{t("wholeCase")}</summary>
    <Story {thesis} />
  </details>
</div>
