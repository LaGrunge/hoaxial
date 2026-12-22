<script lang="ts">
  import type { Ballot, PlayerView } from "../lib/game.gen";
  import { t, type Key } from "../lib/i18n.svelte";
  import type { Room } from "../lib/net.svelte";

  let { room, me, tricks }: { room: Room; me: PlayerView; tricks: Record<string, string> } = $props();
  const table = $derived(me.table);
  const own = $derived(table.debaters.indexOf(me.you));
  const judge = $derived(own < 0);
  const sides: Key[] = ["pro", "con"];

  let verdict = $state(-1);
  let speech = $state(-1);
  let callSide = $state(-1);
  let trick = $state("");
  let setup = $state(-1);
  let broken = $state<number[]>([]);
  const ready = $derived(!judge || (verdict >= 0 && speech >= 0));

  function send() {
    const ballot: Ballot = { verdict: Math.max(0, verdict), speech: Math.max(0, speech) };
    if (callSide >= 0 && trick) ballot.call = { side: callSide, trick };
    if (judge && setup >= 0) ballot.setup = setup;
    if (judge) ballot.broken = broken;
    room.send({ type: "vote", ballot });
  }
</script>

{#snippet tokens(title: string, hint: string, name: string, value: number, set: (n: number) => void)}
  <fieldset>
    <legend>{title}</legend>
    <p class="muted">{hint}</p>
    <div class="ends"><span>{t("pro")}: {table.players[table.debaters[0]]}</span><span>{t("con")}: {table.players[table.debaters[1]]}</span></div>
    <div class="split tokens">
      {#each [3, 2, 1, 0] as n (n)}
        <label class="chip"><input type="radio" {name} checked={value === n} onchange={() => set(n)} />{n}:{3 - n}</label>
      {/each}
    </div>
  </fieldset>
{/snippet}

{#if judge}
  <p class="thesis">{t("resolved")} {table.thesis.text}</p>
  {@render tokens(t("verdictQ"), t("secretVote"), "verdict", verdict, (n) => (verdict = n))}
  {@render tokens(t("speechQ"), t("openVote"), "speech", speech, (n) => (speech = n))}
{/if}

<fieldset>
  <legend>{t("callQ")}</legend>
  <p class="muted">{t("callHint")}</p>
  <div class="split">
    <label class="chip"><input type="radio" name="call" checked={callSide < 0} onchange={() => (callSide = -1)} />{t("noCall")}</label>
    {#each sides as side, s (side)}
      {#if s !== own}
        <label class="chip"><input type="radio" name="call" checked={callSide === s} onchange={() => (callSide = s)} />{table.players[table.debaters[s]]}</label>
      {/if}
    {/each}
  </div>
  {#if callSide >= 0}
    {#each Object.entries(tricks) as [name, text] (name)}
      <label class="check">
        <input type="radio" name="trick" value={name} bind:group={trick} />
        <span><strong>{name}.</strong> {text}</span>
      </label>
    {/each}
  {/if}
</fieldset>

{#if judge}
  <fieldset>
    <legend>{t("setupQ")}</legend>
    <p class="muted">{t("setupHint")}</p>
    <div class="split">
      <label class="chip"><input type="radio" name="setup" checked={setup < 0} onchange={() => (setup = -1)} />{t("nobody")}</label>
      {#each sides as side, s (side)}
        <label class="chip"><input type="radio" name="setup" checked={setup === s} onchange={() => (setup = s)} />{table.players[table.debaters[s]]}</label>
      {/each}
    </div>
  </fieldset>
  {#each (table.cards ?? []).filter((c) => c.kind === "complication") as c (c.id)}
    <label class="check card complication">
      <input type="checkbox" value={c.side} bind:group={broken} />
      <span><small>{table.players[table.debaters[c.side]]}. {t("brokenQ")}</small>{c.text}</span>
    </label>
  {/each}
{/if}

<button class="main" disabled={!ready} onclick={send}>{t("vote")}</button>
{#if !ready}<p class="muted">{t("chooseBoth")}</p>{/if}
