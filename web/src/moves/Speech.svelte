<script lang="ts">
  import Card from "../Card.svelte";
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
  <div class="listen">
    <div class="portrait">{@html avatar(room.state!.seats[table.speaker!].avatar)}</div>
    <h2>{t("speaks", table.players[table.speaker!])}</h2>
    <p>{t("listen")}</p>
  </div>
{:else}
  <h2>{speaking ? t("youSpeak") : table.step < 2 && !(side === 0 && table.step > 0) ? t("youNext") : t("speaks", table.players[table.speaker!])}</h2>
  {#if speaking}<p>{t(table.step < 2 ? "firstTask" : "replyTask")}</p>{/if}
  <p class="thesis"><strong>{t(side === 0 ? "pro" : "con")}.</strong> {t("resolved")} {table.thesis.text}</p>

  {#if me.modifier}
    <Card card={me.modifier} label={t("mustSay")} truth={revealed} />
    {#if speaking && !revealed}<button onclick={() => room.send({ type: "reveal" })}>{t("said")}</button>{/if}
  {/if}
  {#each own.filter((c) => c.kind === "complication") as c (c.id)}
    <Card card={c} label={t("obey")} />
  {/each}
  {#if own.some((c) => c.kind === "fact")}
    <fieldset disabled={!speaking}>
      <legend>{speaking ? t("markFacts") : t("fact")}</legend>
      {#each own.filter((c) => c.kind === "fact") as c (c.id)}
        <label class="check">
          {#if speaking}<input type="checkbox" checked={marked.includes(c.id)} onchange={() => toggle(c.id)} />{/if}
          <Card card={c} />
        </label>
      {/each}
    </fieldset>
  {/if}
  {#if me.trick}
    <div class="leaf trick">
      <small>{t("yourTrick")}</small>
      <h3>{me.trick}</h3>
      <p>{tricks[me.trick] ?? ""}</p>
      {#if speaking}
        <label class="check">
          <input type="checkbox" checked={trickMarked} onchange={(e) => mark(marked, e.currentTarget.checked)} />
          {t("trickUsed")}
        </label>
      {/if}
    </div>
  {/if}
  {#if speaking}
    <button class="main" onclick={() => room.send({ type: "end", facts: marked, trick: trickMarked })}>{t("endSpeech")}</button>
  {/if}
{/if}
