<script lang="ts">
  // The verdict on the television: tokens fall into the boxes, then the stamp lands.
  import type { TableView } from "./lib/game.gen";
  import { t, x } from "./lib/i18n.svelte";
  import { onCourt, onVerdict } from "./lib/voice";

  let { table }: { table: TableView } = $props();
  const r = $derived(table.result!);
  const sides = ["pro", "con"] as const;
  const resolved = $derived(x(r.winner === 0 ? table.thesis.text : table.thesis.against));

  // The caretaker comments on the verdict, then on what the real court has decided.
  let turned = $state(false);
  const remark = $derived((turned && onCourt(table, r)) || onVerdict(table, r));
  $effect(() => {
    const timer = setTimeout(() => (turned = true), 14_000);
    return () => clearTimeout(timer);
  });
</script>

<div class="leaf case small">
  <p>{x(table.thesis.story)}</p>
  <div class={["stamp", resolved.length > 18 && "long"]} style:--d={1.9}><small>{t("resolved").replace(":", "")}</small>{resolved}</div>
</div>
<div class="boxes">
  {#each sides as side, s (side)}
    <div class={["box", side, r.winner === s && "won"]}>
      {#each { length: r.votes[s] + r.bonus[s] } as _, i (i)}
        <i class="token" style:--d={0.2 + i * 0.09 + s * 0.05} style:left={`${22 + ((i * 37) % 50)}%`}></i>
      {/each}
      <i class="slot"></i>
      <div class="total"><b>{t(side)}: {table.players[table.debaters[s]]}</b><em class="pop" style:--d={1.4}>{r.votes[s] + r.bonus[s]}</em></div>
      <span>{t("tokens", r.votes[s], r.bonus[s])}</span>
      <span>{t("speechTokens", r.speech[s], r.speech[0] + r.speech[1])}</span>
      <span>
        {#if r.tricks[s].name}{t("trickWas", x(r.tricks[s].name!))}, {t(r.tricks[s].success ? "trickWorked" : "trickCaught")}{:else}{t("trickHidden")}{/if}
      </span>
      {#if r.tricks[s].text}<small class="means">{x(r.tricks[s].text!)}</small>{/if}
      {#if r.broken[s]}<span>{t("brokenWas")}</span>{/if}
    </div>
  {/each}
</div>
<div class="after">
  <div class="leaf note slap" style:--d={2.7}><b>{t("outcome")}</b> {x(r.outcome)}{#if table.compared}<br /><strong>{t("agreed", table.agreed, table.compared)}</strong>{/if}</div>
  <div class="leaf note slap" style:--d={3}>
    <b>{t("raised", r.raised.map(x).join(", "))}</b>
    {#if r.tie}<strong>{t(r.tie === "facts" ? "tieFacts" : r.tie === "speech" ? "tieSpeech" : "tieDeck")}</strong><br />{/if}
    {#if r.marks?.length}{t("marks")}: {r.marks.map((m) => `${table.players[m.judge]} ${m.tokens[0]}:${m.tokens[1]}`).join(", ")}{/if}
  </div>
</div>
{#key remark}<p class="caretaker fade" style:--d={turned ? 0 : 3.4}><b>{t("caretaker")}</b><span>{remark}</span></p>{/key}
