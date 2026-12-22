<script lang="ts">
  import type { TableView } from "./lib/game.gen";
  import { t, type Key } from "./lib/i18n.svelte";

  let { table }: { table: TableView } = $props();
  const r = $derived(table.result!);
  const sides: Key[] = ["pro", "con"];
</script>

<h2 class="thesis">{t("winner", t(sides[r.winner]))}</h2>
<p>{t("raised", r.raised.join(", "))}</p>
<p><strong>{t("outcome")}.</strong> {r.outcome}</p>
<div class="scroll">
  <table>
    <thead>
      <tr><td></td>{#each sides as side, s (side)}<th scope="col">{t(side)}: {table.players[table.debaters[s]]}</th>{/each}</tr>
    </thead>
    <tbody>
      <tr><th scope="row">{t("judgesVotes")}</th><td>{r.votes[0]}</td><td>{r.votes[1]}</td></tr>
      <tr><th scope="row">{t("tableVotes")}</th><td>{r.bonus[0]}</td><td>{r.bonus[1]}</td></tr>
      <tr><th scope="row">{t("speechVotes")}</th><td>{r.speech[0]}</td><td>{r.speech[1]}</td></tr>
    </tbody>
  </table>
</div>
<ul>
  {#each sides as side, s (side)}
    <li>
      {table.players[table.debaters[s]]}:
      {#if r.tricks[s].name}
        {t("trickWas", r.tricks[s].name!)}, {t(r.tricks[s].success ? "trickWorked" : "trickCaught")}
      {:else}
        {t("trickHidden")}
      {/if}{#if r.broken[s]}. {t("brokenWas")}{/if}
    </li>
  {/each}
</ul>
{#if r.marks?.length}
  <p>{t("marks")}: {r.marks.map((m) => `${table.players[m.judge]} ${m.tokens[0]}:${m.tokens[1]}`).join(", ")}</p>
{/if}
