<script lang="ts">
  import Thesis from "../Thesis.svelte";
  import type { Ballot, PlayerView, Trick } from "../lib/game.gen";
  import { quote, t, x, type Key } from "../lib/i18n.svelte";
  import type { Room } from "../lib/net.svelte";

  let { room, me, tricks }: { room: Room; me: PlayerView; tricks: Record<string, Trick> } = $props();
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
  const half = $derived(callSide >= 0 && !trick); // a debater is picked, the fallacy is not
  const ready = $derived((!judge || (verdict >= 0 && speech >= 0)) && !half);

  function send() {
    const ballot: Ballot = { verdict: Math.max(0, verdict), speech: Math.max(0, speech) };
    if (callSide >= 0 && trick) ballot.call = { side: callSide, trick };
    if (judge && setup >= 0) ballot.setup = setup;
    if (judge) ballot.broken = broken;
    room.send({ type: "vote", ballot });
  }
</script>

{#snippet tokens(title: string, hint: string, ends: string[], name: string, value: number, set: (n: number) => void)}
  <fieldset>
    <legend>{title}</legend>
    <p class="muted">{hint}</p>
    <div class="ends"><span>{ends[0]}</span><span>{ends[1]}</span></div>
    <div class="split tokens">
      {#each [3, 2, 1, 0] as n (n)}
        <label class="chip"><input type="radio" {name} checked={value === n} onchange={() => set(n)} />{n}:{3 - n}</label>
      {/each}
    </div>
  </fieldset>
{/snippet}

{#if judge}
  <Thesis thesis={table.thesis} cards={table.cards ?? []} brief />
  {@render tokens(t("verdictQ"), t(table.players.length > 3 ? "secretVote" : "openVerdict"), [x(table.thesis.text), x(table.thesis.against)], "verdict", verdict, (n) => (verdict = n))}
  {@render tokens(t("speechQ"), t("openVote"), [0, 1].map((k) => `${t(sides[k])}: ${table.players[table.debaters[k]]}`), "speech", speech, (n) => (speech = n))}
{/if}

{#snippet call()}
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
    {#each Object.entries(tricks) as [name, k] (name)}
      <label class="check">
        <input type="radio" name="trick" value={name} bind:group={trick} />
        <span><strong>{x(name)}.</strong> {x(k.text)}{#if trick === name}<small><em>{t("forExample", quote(x(k.example)))}</em></small>{/if}</span>
      </label>
    {/each}
  {/if}
{/snippet}

{#if judge}
  {#each (table.cards ?? []).filter((c) => c.kind === "complication") as c (c.id)}
    <label class="check leaf">
      <input type="checkbox" value={c.side} bind:group={broken} />
      <span><small>{table.players[table.debaters[c.side]]}. {t("brokenQ")}</small>{x(c.text)}</span>
    </label>
  {/each}
  <h2 class="extra">{t("optional")}</h2>
  <details>
    <summary>{t("callQ")} <small>{callSide >= 0 && trick ? `${table.players[table.debaters[callSide]]}: ${x(trick)}` : t("callPrize")}</small></summary>
    <fieldset><legend class="hidden">{t("callQ")}</legend>{@render call()}</fieldset>
  </details>
  <details>
    <summary>{t("setupQ")} <small>{setup >= 0 ? table.players[table.debaters[setup]] : t("callPrize")}</small></summary>
    <fieldset>
      <legend class="hidden">{t("setupQ")}</legend>
      <p class="muted">{t("setupHint")}</p>
      <div class="split">
        <label class="chip"><input type="radio" name="setup" checked={setup < 0} onchange={() => (setup = -1)} />{t("nobody")}</label>
        {#each sides as side, s (side)}
          <label class="chip"><input type="radio" name="setup" checked={setup === s} onchange={() => (setup = s)} />{table.players[table.debaters[s]]}</label>
        {/each}
      </div>
    </fieldset>
  </details>
{:else}
  <fieldset><legend>{t("callQ")}</legend>{@render call()}</fieldset>
{/if}

<div class="dock">
  {#if !ready}<p role="status">{t(half ? "chooseTrick" : "chooseBoth")}</p>{/if}
  <button class="main" disabled={!ready} onclick={send}>{t(judge ? "vote" : "done")}</button>
</div>
