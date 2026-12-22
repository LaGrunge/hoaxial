<script lang="ts">
  // Behind every curtain is a role: open a neighbour, tap a portrait.
  import type { PlayerView, Role } from "../lib/game.gen";
  import { t, x } from "../lib/i18n.svelte";
  import type { Room } from "../lib/net.svelte";
  import { avatar, roleFigure } from "../lib/people";

  let { room, me, roles }: { room: Room; me: PlayerView; roles: Role[] } = $props();
  let guesses = $state<Record<number, string>>({});
  let open = $state(-1);
  const others = $derived(me.table.players.map((_, p) => p).filter((p) => p !== me.you));
  const offered = $derived(roles.filter((r) => r.name !== me.role.name));

  function choose(p: number, role: string) {
    guesses[p] = role;
    open = -1;
  }
  function send() {
    room.send({ type: "guess", roles: Object.fromEntries(Object.entries(guesses).filter(([, r]) => r)) });
  }
</script>

{#each others as p (p)}
  <section class="suspect">
    <button class={["curtained", "strip", guesses[p] && "open"]} aria-expanded={open === p} onclick={() => (open = open === p ? -1 : p)}>
      <span class="portrait">{#if guesses[p]}{@html roleFigure(guesses[p])}{:else}{@html avatar(room.state!.seats[p].avatar)}{/if}<i></i><i></i></span>
      <span><b>{me.table.players[p]}</b><small>{guesses[p] ? x(guesses[p]) : t("whoIsIt")}</small></span>
    </button>
    {#if open === p}
      <div class="avatars roles">
        {#each offered as r (r.name)}
          <label>
            <input type="radio" name={`role${p}`} value={r.name} checked={guesses[p] === r.name} onclick={() => choose(p, r.name)} />
            <span class="portrait">{@html roleFigure(r.name)}</span>
            <span><b>{x(r.name)}</b>{r.loves.map(x).join(", ")}</span>
          </label>
        {/each}
      </div>
      {#if guesses[p]}<button onclick={() => choose(p, "")}>{t("dontKnow")}</button>{/if}
    {/if}
  </section>
{/each}
<div class="dock"><button class="main" onclick={send}>{t("sendGuess")}</button></div>
