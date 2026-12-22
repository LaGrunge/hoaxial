<script lang="ts">
  import Card from "../Card.svelte";
  import type { PlayerView } from "../lib/game.gen";
  import { t } from "../lib/i18n.svelte";
  import type { Room } from "../lib/net.svelte";

  let { room, me }: { room: Room; me: PlayerView } = $props();
  const table = $derived(me.table);
  const cards = $derived((table.cards ?? []).filter((c) => !c.fromDeck && c.id !== me.mine));
  const useful = $derived(me.clues > 0 && (cards.length > 0 || !!me.voters?.length));
  let pick = $state("");

  function spend() {
    const [kind, id] = pick.split(":");
    room.send({ type: "clue", clue: kind === "card" ? { card: Number(id) } : { voter: Number(id) } });
  }
</script>

{#if useful}
  {#if cards.length}
    <fieldset>
      <legend>{t("clueCard")}</legend>
      {#each cards as c (c.id)}
        <label class="check"><input type="radio" name="clue" value={`card:${c.id}`} bind:group={pick} /><Card card={c} /></label>
      {/each}
    </fieldset>
  {/if}
  {#if me.voters?.length}
    <fieldset>
      <legend>{t("clueVoter")}</legend>
      {#each me.voters as p (p)}
        <label class="check leaf"><input type="radio" name="clue" value={`voter:${p}`} bind:group={pick} />{table.players[p]}</label>
      {/each}
    </fieldset>
  {/if}
{/if}
<div class="dock">
  <button onclick={() => room.send({ type: "clue", clue: {} })}>{t(useful ? "keepClue" : "next")}</button>
  {#if useful}<button class="main" disabled={!pick} onclick={spend}>{t("spend")}</button>{/if}
</div>
