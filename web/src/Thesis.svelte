<script lang="ts">
  // The case on a phone: what happened, what is being decided, what each verdict raises
  // and who the cards call the hero.
  import type { Thesis } from "./lib/game.gen";
  import { t, x } from "./lib/i18n.svelte";

  let { thesis, won }: { thesis: Thesis; won?: number } = $props();
</script>

<div class="leaf thesis">
  <p>{x(thesis.story)}</p>
  <h2><small>{t("resolved")}</small> {x(won === 1 ? thesis.against : thesis.text)}</h2>
  {#if won === undefined}
    <p class="stakes"><span class="pro">{t("proRaises", x(thesis.values[0]))}</span><span class="con">{t("conRaises", x(thesis.values[1]))}</span></p>
    <p class="hero">{t("heroIs", x(thesis.hero))}</p>
  {/if}
</div>
