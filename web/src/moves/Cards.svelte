<script lang="ts">
  import Card from "../Card.svelte";
  import Thesis from "../Thesis.svelte";
  import type { PlayerView } from "../lib/game.gen";
  import { t, x, type Key } from "../lib/i18n.svelte";
  import { fling } from "../lib/motion.svelte";
  import type { Room } from "../lib/net.svelte";

  let { room, me }: { room: Room; me: PlayerView } = $props();
  let chosen = $state(-1);
  const card = $derived(me.hand?.[chosen]);
  const table = $derived(me.table);
  const sides: Key[] = ["pro", "con"];
  let hand: HTMLElement;
  function play(side: number) {
    if (room.status === "online") fling(hand.querySelector(".pick[aria-pressed=true] .card"));
    room.send({ type: "play", card: chosen, side });
  }
  const blocked = (s: number) => card?.kind === "modifier" && card.value === table.thesis.values[s];
</script>

<Thesis thesis={table.thesis} />
<h3>{t("yourHand")}</h3>
<div class="hand" bind:this={hand}>
  {#each me.hand ?? [] as c, i (c.text)}
    <button class="pick" aria-pressed={chosen === i} style:--i={i} onclick={() => (chosen = chosen === i ? -1 : i)}><Card card={c}><small class="hint">{t(`k_${c.kind}` as Key)}</small></Card></button>
    {#if chosen === i && card}
      <div class="target">
        <p>{t(`e_${c.kind}` as Key, x(c.value ?? ""))}</p>
        <p><strong>{t("chooseSide")}</strong></p>
        {#each sides as side, s (side)}
          <button class={["side", side]} disabled={blocked(s)} onclick={() => play(s)}>
            {t(side)}: {table.players[table.debaters[s]]}{#if table.debaters[s] === me.you}, {t("you")}{/if}
          </button>
          {#if blocked(s)}<p class="muted">{t("alreadyRaises", x(card.value!))}</p>{/if}
        {/each}
      </div>
    {/if}
  {/each}
</div>
<p class="muted">{t("refill")}</p>
<button onclick={() => room.send({ type: "pass" })}>{t("pass")}</button>
