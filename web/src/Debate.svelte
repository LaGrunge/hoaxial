<script lang="ts">
  // The case with both sides and their open cards; the same on every screen.
  import type { TableView } from "./lib/game.gen";
  import { t, type Key } from "./lib/i18n.svelte";

  let { table, story = true }: { table: TableView; story?: boolean } = $props();
  const sides: Key[] = ["pro", "con"];
</script>

{#if story}<p class="story">{table.thesis.story}</p>{/if}
<h2 class="thesis"><small>{t("resolved")}</small> {table.thesis.text}</h2>
<div class="sides">
  {#each sides as side, s (side)}
    <section class={["side", side, table.speaker === table.debaters[s] && "speaking"]}>
      <h3>{t(side)}: {table.players[table.debaters[s]]}</h3>
      <p class="muted">{t("raises", table.thesis.values[s])}</p>
      {#if table.phase !== "cards"}
        <ul class="cards">
          {#each (table.cards ?? []).filter((c) => c.side === s) as c (c.id)}
            <li class={["card", c.kind]}>
              <small>
                {t(c.kind as Key)}{#if c.fromDeck}, {t("fromDeck")}{/if}{#if c.value}, {c.value}{/if}
              </small>
              {c.text}
              {#if c.kind === "modifier"}<strong>{t("itsTrue")}</strong>{/if}
            </li>
          {:else}
            <li class="muted">{t("noCards")}</li>
          {/each}
        </ul>
      {/if}
    </section>
  {/each}
</div>
