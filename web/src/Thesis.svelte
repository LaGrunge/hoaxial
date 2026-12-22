<script lang="ts">
  // The case on a phone: what happened and what is being decided.
  import type { Thesis } from "./lib/game.gen";
  import { t } from "./lib/i18n.svelte";

  let { thesis }: { thesis: Thesis } = $props();
</script>

<div class="leaf thesis">
  <p>{thesis.story}</p>
  <h2><small>{t("resolved")}</small> {thesis.text}</h2>
</div>
