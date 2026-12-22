<script lang="ts">
  // Before the first round: meet your secret role and learn what it wants.
  import type { Role, Score } from "./lib/game.gen";
  import { lang, t, x, quote } from "./lib/i18n.svelte";
  import Win from "./Win.svelte";
  import { quip, roleFigure } from "./lib/people";

  let { role, goals, done }: { role: Role; goals: Score; done: () => void } = $props();
  let open = $state(false);
  let page = $state(0);
</script>

{#if page === 1}
  <section class="intro">
    <h1>{t("howToWin")}</h1>
    <Win {goals} />
    <p>{t("winWhere")}</p>
    <button class="main" onclick={done}>{t("introGo")}</button>
  </section>
{:else}
<section class="intro">
  <h1>{t("introTitle")}</h1>
  {#if !open}<p>{t("introHide")}</p>{/if}
  <button class={["curtained", "big", open && "open"]} aria-expanded={open} onclick={() => (open = true)}>
    <span class="portrait">{#if open}{@html roleFigure(role.name)}{/if}<i></i><i></i></span>
    {#if open}<span><b>{x(role.name)}</b><small>{quote(quip(role.name, lang.now))}</small></span>{:else}<span><b>{t("openCurtain")}</b></span>{/if}
  </button>
  {#if open}
    <div class="leaf likes">
      <p><strong>{t("loves", role.loves.map(x).join(", "))}</strong><br />{t("introLoves")}</p>
      <p><strong>{t("hates", role.hates.map(x).join(", "))}</strong><br />{t("introHates")}</p>
      <p>{t("introSecret")}</p>
    </div>
    <button class="main" onclick={() => ((page = 1), scrollTo(0, 0))}>{t("next")}</button>
  {/if}
</section>
{/if}
