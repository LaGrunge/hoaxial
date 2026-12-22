<script lang="ts">
  // The case on a phone: what happened, what is being decided, what each verdict raises
  // and who the cards call the hero.
  import type { Thesis } from "./lib/game.gen";
  import { t, x } from "./lib/i18n.svelte";

  // brief: the decision itself is written next to it
  let { thesis, won, brief = false }: { thesis: Thesis; won?: number; brief?: boolean } = $props();
</script>

<div class="leaf thesis">
  <p>{x(thesis.story)}</p>
  {#if !brief}<h2><small>{t("resolved")}</small> {x(won === 1 ? thesis.against : thesis.text)}</h2>{/if}
  {#if won === undefined}
    <p class="stakes"><span class="pro">{t("proRaises", x(thesis.values[0]))}</span><span class="con">{t("conRaises", x(thesis.values[1]))}</span></p>
    {#if !brief}<p class="hero">{t("heroIs", x(thesis.hero))}</p>{/if}
  {/if}
</div>
