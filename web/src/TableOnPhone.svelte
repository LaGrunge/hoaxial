<script lang="ts">
  // The address of the television opened on a phone: join from here, show the table elsewhere.
  import { errorText, t } from "./lib/i18n.svelte";
  import { api } from "./lib/net.svelte";

  let { code, go, show }: { code: string; go: (to: string) => void; show: () => void } = $props();
  let error = $state("");
  // svelte-ignore state_referenced_locally
  api(`/api/rooms/${code}`).catch((e) => (error = errorText((e as Error).message)));
</script>

<main class="narrow">
  <h1>{t("room", code)}</h1>
  {#if error}
    <p class="error" role="alert">{error}</p>
    <button class="main" onclick={() => go("/")}>{t("home")}</button>
  {:else}
    <p>{t("tableNeedsTv")}</p>
    <button class="main" onclick={() => go(`/r/${code}`)}>{t("playHere")}</button>
    <section class="leaf">
      <h2>{t("tvHowTitle")}</h2>
      <ol class="plain"><li>{t("tvHow1", location.host)}</li><li>{t("tvHow2", code)}</li><li>{t("tvHow3", t("showTable"))}</li></ol>
    </section>
    <button class="quiet" onclick={show}>{t("showAnyway")}</button>
  {/if}
</main>
