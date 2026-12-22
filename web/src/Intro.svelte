<script lang="ts">
  // Before the first round: meet your secret role and learn what it wants.
  import type { Role } from "./lib/game.gen";
  import { lang, t } from "./lib/i18n.svelte";
  import { quip, roleFigure } from "./lib/people";

  let { role, done }: { role: Role; done: () => void } = $props();
  let open = $state(false);
</script>

<section class="intro">
  <h1>{t("introTitle")}</h1>
  {#if !open}<p>{t("introHide")}</p>{/if}
  <button class={["curtained", "big", open && "open"]} aria-expanded={open} onclick={() => (open = true)}>
    <span class="portrait">{#if open}{@html roleFigure(role.name)}{/if}<i></i><i></i></span>
    {#if open}<span><b>{role.name}</b><small>«{quip(role.name, lang.now)}»</small></span>{:else}<span><b>{t("openCurtain")}</b></span>{/if}
  </button>
  {#if open}
    <div class="leaf likes">
      <p><strong>{t("loves", role.loves.join(", "))}</strong><br />{t("introLoves")}</p>
      <p><strong>{t("hates", role.hates.join(", "))}</strong><br />{t("introHates")}</p>
      <p>{t("introSecret")}</p>
    </div>
    <button class="main" onclick={done}>{t("introGo")}</button>
  {/if}
</section>
