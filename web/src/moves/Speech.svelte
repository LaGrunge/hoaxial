<script lang="ts">
  import Card from "../Card.svelte";
  import Thesis from "../Thesis.svelte";
  import type { PlayerView } from "../lib/game.gen";
  import { avatar } from "../lib/people";
  import { t, x } from "../lib/i18n.svelte";
  import type { Room } from "../lib/net.svelte";

  type Props = { room: Room; me: PlayerView; marked: number[]; trickMarked: boolean; tricks: Record<string, string> };
  let { room, me, marked, trickMarked, tricks }: Props = $props();
  const table = $derived(me.table);
  const side = $derived(table.debaters.indexOf(me.you));
  const speaking = $derived(table.speaker === me.you);
  const own = $derived((table.cards ?? []).filter((c) => c.side === side));
  const reply = $derived(table.step >= 2);
  // The four speeches go for, against, against, for: "against" is through first.
  const through = $derived(side === 1 && table.step === 3);
  const counted = $derived(me.counted ?? []);
  const facts = $derived(own.filter((c) => c.kind === "fact" && !counted.includes(c.id)));
  const revealed = $derived(own.some((c) => c.kind === "modifier"));

  // Marks go to the server at once: if the time runs out, they still count. They are kept
  // here as well, so a second tick does not wait for the answer to the first one. Every
  // speech opens this screen anew.
  // svelte-ignore state_referenced_locally
  let ticked = $state([...marked]);
  // svelte-ignore state_referenced_locally
  let trickTicked = $state(trickMarked);
  const mark = () => room.send({ type: "mark", facts: ticked, trick: trickTicked });
  function toggle(id: number) {
    ticked = ticked.includes(id) ? ticked.filter((m) => m !== id) : [...ticked, id];
    mark();
  }
</script>

{#if side < 0}
  <div class="portrait speaker">{@html avatar(room.state!.seats[table.speaker!].avatar)}</div>
{/if}
<Thesis thesis={table.thesis} cards={table.cards ?? []} />
{#if side < 0}
  <details>
    <summary>{t("trickList")}</summary>
    <ul>{#each Object.entries(tricks) as [name, text] (name)}<li><strong>{x(name)}.</strong> {x(text)}</li>{/each}</ul>
  </details>
{:else if !through}
  {#if counted.length || me.tricked}
    <p class="muted">{t("countedAlready", [counted.length ? t("countedFacts", counted.length) : "", me.tricked ? t("countedTrick") : ""].filter(Boolean).join(", "))}</p>
  {/if}
  <div class="todo">
    {#if me.modifier && !(revealed && reply)}
      <section>
        <h3>{t("mustSay")}</h3>
        <Card card={me.modifier} truth={revealed} />
        {#if !revealed}<p>{t("mustSayHow")}</p>{/if}
        {#if speaking && !revealed}<button onclick={() => room.send({ type: "reveal" })}>{t("said")}</button>{/if}
      </section>
    {/if}
    {#if facts.length}
      <section>
        <h3>{t("markFacts")}</h3>
        <fieldset disabled={!speaking}>
          <legend class="hidden">{t("markFacts")}</legend>
          {#each facts as c (c.id)}
            <label class="check">
              {#if speaking}<input type="checkbox" checked={ticked.includes(c.id)} onchange={() => toggle(c.id)} />{/if}
              <Card card={c} />
            </label>
          {/each}
        </fieldset>
        <p>{t("factsHow")}</p>
      </section>
    {/if}
    {#each own.filter((c) => c.kind === "complication") as c (c.id)}
      <section>
        <h3>{t("obey")}</h3>
        <Card card={c} />
        <p>{t("obeyHow")}</p>
      </section>
    {/each}
    {#if me.trick && !me.tricked}
      <section>
        <h3>{t("yourTrick")} <small>{t("optional")}</small></h3>
        <div class="leaf trick">
          <h3>{x(me.trick)}</h3>
          <p>{x(tricks[me.trick] ?? "")}</p>
          {#if speaking}
            <label class="check">
              <input type="checkbox" bind:checked={trickTicked} onchange={mark} />
              {t("trickUsed")}
            </label>
          {/if}
        </div>
        <p>{t("trickWhy")}</p>
      </section>
    {/if}
  </div>
  {#if speaking}
    <div class="dock"><button class="main" onclick={() => room.send({ type: "end", facts: ticked, trick: trickTicked })}>{t("endSpeech")}</button></div>
  {/if}
{/if}
