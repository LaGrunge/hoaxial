<script lang="ts">
  import Card from "../Card.svelte";
  import Thesis from "../Thesis.svelte";
  import type { PlayerView } from "../lib/game.gen";
  import { avatar } from "../lib/people";
  import { t } from "../lib/i18n.svelte";
  import type { Room } from "../lib/net.svelte";

  type Props = { room: Room; me: PlayerView; marked: number[]; trickMarked: boolean; tricks: Record<string, string> };
  let { room, me, marked, trickMarked, tricks }: Props = $props();
  const table = $derived(me.table);
  const side = $derived(table.debaters.indexOf(me.you));
  const speaking = $derived(table.speaker === me.you);
  const own = $derived((table.cards ?? []).filter((c) => c.side === side));
  const revealed = $derived(own.some((c) => c.kind === "modifier"));

  // Marks go to the server at once: if the time runs out, they still count.
  function mark(facts: number[], trick: boolean) {
    room.send({ type: "mark", facts, trick });
  }
  const toggle = (id: number) => mark(marked.includes(id) ? marked.filter((x) => x !== id) : [...marked, id], trickMarked);
</script>

{#each me.returned ?? [] as c (c.text)}<p class="muted">{t("returned", c.text)}</p>{/each}
{#if side < 0}
  <div class="portrait speaker">{@html avatar(room.state!.seats[table.speaker!].avatar)}</div>
  <Thesis thesis={table.thesis} />
{:else}
  <Thesis thesis={table.thesis} />
  <div class="todo">
    {#if me.modifier}
      <section>
        <h3>{t("mustSay")}</h3>
        <Card card={me.modifier} truth={revealed} />
        {#if !revealed}<p>{t("mustSayHow")}</p>{/if}
        {#if speaking && !revealed}<button onclick={() => room.send({ type: "reveal" })}>{t("said")}</button>{/if}
      </section>
    {/if}
    {#if own.some((c) => c.kind === "fact")}
      <section>
        <h3>{t("markFacts")}</h3>
        <fieldset disabled={!speaking}>
          <legend class="hidden">{t("markFacts")}</legend>
          {#each own.filter((c) => c.kind === "fact") as c (c.id)}
            <label class="check">
              {#if speaking}<input type="checkbox" checked={marked.includes(c.id)} onchange={() => toggle(c.id)} />{/if}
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
    {#if me.trick}
      <section>
        <h3>{t("yourTrick")} <small>{t("optional")}</small></h3>
        <div class="leaf trick">
          <h3>{me.trick}</h3>
          <p>{tricks[me.trick] ?? ""}</p>
          {#if speaking}
            <label class="check">
              <input type="checkbox" checked={trickMarked} onchange={(e) => mark(marked, e.currentTarget.checked)} />
              {t("trickUsed")}
            </label>
          {/if}
        </div>
        <p>{t("trickWhy")}</p>
      </section>
    {/if}
  </div>
  {#if speaking}
    <button class="main" onclick={() => room.send({ type: "end", facts: marked, trick: trickMarked })}>{t("endSpeech")}</button>
  {/if}
{/if}
