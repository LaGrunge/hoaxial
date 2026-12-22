<script lang="ts">
  // The verdict on the television: tokens fall into the boxes, then the stamp lands.
  import type { TableView } from "./lib/game.gen";
  import { t } from "./lib/i18n.svelte";

  let { table }: { table: TableView } = $props();
  const r = $derived(table.result!);
  const sides = ["pro", "con"] as const;
  const resolved = $derived(r.winner === 0 ? table.thesis.text : table.thesis.against);
</script>

<div class="leaf case small">
  <p class="story">{table.thesis.story}</p>
  <p class="mini"><b>{t("resolved")}</b> {table.thesis.text}?</p>
  <div class={["stamp", resolved.length > 26 && "long"]} style:--d={1.9}><small>{t("resolved").replace(":", "")}</small>{resolved}</div>
</div>
<div class="boxes">
  {#each sides as side, s (side)}
    <div class={["box", side, r.winner === s && "won"]}>
      {#each { length: r.votes[s] + r.bonus[s] } as _, i (i)}
        <i class="token" style:--d={0.2 + i * 0.09 + s * 0.05} style:left={`${22 + ((i * 37) % 50)}%`}></i>
      {/each}
      <i class="slot"></i>
      <b>{t(side)}: {table.players[table.debaters[s]]}</b>
      <em class="pop" style:--d={1.4}>{r.votes[s] + r.bonus[s]}</em>
      <span>{t("tokens", r.votes[s], r.bonus[s])}. {t("speechTokens", r.speech[s])}</span>
      <span>
        {#if r.tricks[s].name}{t("trickWas", r.tricks[s].name!)}, {t(r.tricks[s].success ? "trickWorked" : "trickCaught")}{:else}{t("trickHidden")}{/if}{#if r.broken[s]}. {t("brokenWas")}{/if}
      </span>
    </div>
  {/each}
</div>
<div class="after">
  <div class="leaf note slap" style:--d={2.7}><b>{t("outcome")}</b> {r.outcome}</div>
  <div class="leaf note slap" style:--d={3}>
    <b>{t("raised", r.raised.join(", "))}</b>
    {#if r.marks?.length}{t("marks")}: {r.marks.map((m) => `${table.players[m.judge]} ${m.tokens[0]}:${m.tokens[1]}`).join(", ")}{/if}
  </div>
</div>
