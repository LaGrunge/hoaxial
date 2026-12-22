<script lang="ts">
  import { onDestroy } from "svelte";
  import { renderSVG } from "uqr";
  import Clock from "./Clock.svelte";
  import Debate from "./Debate.svelte";
  import Finale from "./Finale.svelte";
  import Status from "./Status.svelte";
  import Verdict from "./Verdict.svelte";
  import { t, type Key } from "./lib/i18n.svelte";
  import { Room } from "./lib/net.svelte";

  let { code, go }: { code: string; go: (to: string) => void } = $props();
  // svelte-ignore state_referenced_locally
  const room = new Room(code, "");
  onDestroy(() => room.close());
  const s = $derived(room.state);
  const table = $derived(s?.table);
  // svelte-ignore state_referenced_locally
  const qr = renderSVG(`${location.origin}/r/${code}`, { border: 2 });
  const waiting = $derived((table?.pending ?? []).map((p) => table!.players[p]).join(", "));
  // A crowded side gets smaller type: a television cannot be scrolled.
  const tallest = $derived(Math.max(0, ...[0, 1].map((x) => (table?.cards ?? []).filter((c) => c.side === x).length)));
</script>

<Status {room} {go} />
{#if s && room.status !== "gone"}
  <main class={["tv", tallest > 4 ? "packed" : tallest > 2 && "dense"]}>
    {#if !table}
      <div class="lobby">
        <div class="qr" role="img" aria-label="QR">{@html qr}</div>
        <div>
          <h1>{t("title")}</h1>
          <p class="bigcode">{code}</p>
          <p>{t("scan", location.host)}</p>
          <ul class="seats">
            {#each s.seats as p (p.name)}<li class={{ off: !p.online }}>{p.name}</li>{:else}<li class="muted">{t("waitingPlayers")}</li>{/each}
          </ul>
        </div>
      </div>
    {:else}
      <header>
        <p>{t("round", table.round + 1, table.rounds)}. {t(`phase_${table.phase}` as Key)}</p>
        {#if table.phase !== "over"}<Clock {room} />{/if}
        <p class="muted">{code}</p>
      </header>
      {#if table.phase === "over"}
        <Finale {table} />
      {:else if table.phase === "clues"}
        <Verdict {table} />
      {:else if table.phase === "guess"}
        <h2 class="thesis">{t("guessQ")}</h2>
        <p>{t("guessHint")}</p>
      {:else}
        <Debate {table} />
      {/if}
      <footer>
        {#if table.phase === "speech" && table.speaker !== undefined}
          <p>{t("speaks", table.players[table.speaker])}, {t(table.step < 2 ? "first" : "reply")}</p>
        {:else if waiting}
          <p>{t("waitingFor", waiting)}</p>
        {/if}
        {#if (table.phase === "cards" && table.round > 0) || table.phase === "guess"}<p>{t("cluesSpent", table.cluesSpent)}</p>{/if}
        {#each s.seats.filter((p) => !p.online) as p (p.name)}<p class="error">{p.name}: {t("offline")}</p>{/each}
      </footer>
    {/if}
  </main>
{/if}
