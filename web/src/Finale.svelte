<script lang="ts">
  import type { TableView } from "./lib/game.gen";
  import { t } from "./lib/i18n.svelte";

  let { table }: { table: TableView } = $props();
  const f = $derived(table.final!);
  const paths = ["orator", "ideologue", "detective"] as const;
</script>

<h2>{t("winners", f.winners.map((p) => table.players[p]).join(", "))}</h2>
<table>
  <thead>
    <tr><td></td>{#each paths as p (p)}<th scope="col">{t(p)}<small>{t("need", f.thresholds[p])}</small></th>{/each}</tr>
  </thead>
  <tbody>
    {#each table.players as name, i (i)}
      <tr class={{ won: f.winners.includes(i) }}>
        <th scope="row">{name}<small>{f.roles[i].name}</small></th>
        {#each paths as p (p)}<td class={{ reached: f.scores[i][p] >= f.thresholds[p] }}>{f.scores[i][p]}</td>{/each}
      </tr>
    {/each}
  </tbody>
</table>
