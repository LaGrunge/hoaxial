<script lang="ts" module>
  const files = import.meta.glob<string>("./art/*.svg", { query: "?url", import: "default", eager: true });
</script>

<script lang="ts">
  // The whole case: the picture, the story and one circumstance for each side.
  import type { Thesis } from "./lib/game.gen";
  import { t, x } from "./lib/i18n.svelte";

  // decision: what is proposed, unless it is written next to it
  // hooks: the television shows them later, next to the sides
  let { thesis, decision = false, hooks = true }: { thesis: Thesis; decision?: boolean; hooks?: boolean } = $props();
  const text = $derived(x(thesis.details || thesis.story));
  const art = $derived(files[`./art/${thesis.art}.svg`]);
</script>

<div class={["story", { long: text.length > 330 }]}>
  {#if art}<img src={art} alt="" width="400" height="300" />{/if}
  <div class="words">
    <p>{text}</p>
    {#if decision}<h2><small>{t("proposed")}</small> {x(thesis.text)}</h2>{/if}
    {#if hooks}
      {#each ["pro", "con"] as const as side, s (side)}{#if thesis.hooks[s]}<p class={["hook", side]}><b>{t(side)}</b> {x(thesis.hooks[s])}</p>{/if}{/each}
    {/if}
  </div>
</div>
