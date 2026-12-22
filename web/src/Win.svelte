<script lang="ts">
  import type { Score } from "./lib/game.gen";
  import { t } from "./lib/i18n.svelte";

  let { goals }: { goals: Score } = $props();
</script>

<div class="leaf win">
  <p>{t("winHow")} <strong>{t("winRule")}</strong></p>
  <p><strong>{t("orator")}, {t("need", goals.orator)}.</strong> {t("winOrator")}</p>
  <p><strong>{t("ideologue")}, {t("need", goals.ideologue)}.</strong> {t("winIdeologue")}</p>
  <p><strong>{t("detective")}, {t("need", goals.detective)}.</strong> {t("winDetective")}</p>
</div>
