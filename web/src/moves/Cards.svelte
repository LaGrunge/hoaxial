<script lang="ts">
  import Card from "../Card.svelte";
  import type { PlayerView } from "../lib/game.gen";
  import { t, type Key } from "../lib/i18n.svelte";
  import type { Room } from "../lib/net.svelte";

  let { room, me }: { room: Room; me: PlayerView } = $props();
  let chosen = $state(-1);
  const card = $derived(me.hand?.[chosen]);
  const table = $derived(me.table);
  const sides: Key[] = ["pro", "con"];
  const blocked = (s: number) => card?.kind === "modifier" && card.value === table.thesis.values[s];
</script>

<h2 class="thesis leaf"><small>{t("resolved")}</small> {table.thesis.text}</h2>
<h3>{t("chooseCard")}</h3>
<div class="hand">
  {#each me.hand ?? [] as c, i (c.text)}
    <button class="pick" aria-pressed={chosen === i} style:--i={i} onclick={() => (chosen = chosen === i ? -1 : i)}><Card card={c} /></button>
    {#if chosen === i && card}
      <div class="target">
        <p>{t("chooseSide")}</p>
        {#if c.value}<p class="muted">{t("addsValue", c.value)}</p>{/if}
        {#each sides as side, s (side)}
          <button class={["side", side]} disabled={blocked(s)} onclick={() => room.send({ type: "play", card: i, side: s })}>
            {t(side)}: {table.players[table.debaters[s]]}{#if table.debaters[s] === me.you}, {t("you")}{/if}
          </button>
          {#if blocked(s)}<p class="muted">{t("alreadyRaises", card.value!)}</p>{/if}
        {/each}
      </div>
    {/if}
  {/each}
</div>
<button onclick={() => room.send({ type: "pass" })}>{t("pass")}</button>
