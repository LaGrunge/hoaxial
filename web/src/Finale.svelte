<script lang="ts">
  // The finale: who won and why, all scores, and the authors of the cards. The television
  // turns the pages itself, a phone unfolds them and explains the points of its owner.
  import type { Gain, Story, TableView } from "./lib/game.gen";
  import { quote, t, x, type Key } from "./lib/i18n.svelte";
  import { award } from "./lib/voice";

  // tour: seconds before the television shows the sheet
  let { table, you, tour }: { table: TableView; you?: number; tour?: number } = $props();
  const f = $derived(table.final!);
  const paths = ["orator", "ideologue", "detective"] as const;
  type Path = (typeof paths)[number];

  /** Paths of a player, the strongest first: the order the winner is chosen by. */
  const ranked = (p: number) =>
    paths.map((path) => ({ path, over: f.scores[p][path] - f.thresholds[path] })).sort((a, b) => b.over - a.over);
  const gainsOf = (p: number, path: Path) => (f.gains[p] ?? []).filter((g) => g.path === path);
  const number = (n: number) => String(n).replace("-", "−");
  const signed = (n: number) => (n > 0 ? "+" : "") + number(n);

  const reasons = $derived(
    f.winners.map((p) => {
      const [best] = ranked(p);
      const sums = new Map<string, number>();
      for (const g of gainsOf(p, best.path)) sums.set(g.why, (sums.get(g.why) ?? 0) + g.points);
      const level = table.players.map((_, q) => q).filter((q) => ranked(q)[0].over === best.over);
      const tied = level.some((q) => !f.winners.includes(q));
      return {
        head: t(best.over < 0 ? "wonClosest" : "wonBy", table.players[p], t(best.path), number(f.scores[p][best.path]), f.thresholds[best.path]),
        sums: [...sums].filter(([, n]) => n).map(([why, n]) => `${t(`sum_${why}` as Key)} ${signed(n)}`).join(", "),
        second: tied ? t("wonSecond", level.map((q) => table.players[q]).join(", "), level.map((q) => `${table.players[q]} ${signed(ranked(q)[1].over)}`).join(", ")) : "",
      };
    }),
  );

  function gainText(g: Gain): string {
    if (g.about != null) return t(`gain_${g.why}${g.points > 0 ? 1 : 0}` as Key, table.players[g.about]);
    return t(`gain_${g.why}` as Key, x(g.value ?? ""));
  }

  // Page 0 is the scores, page 1 the awards, then one page a round.
  let page = $state(0);
  $effect(() => {
    if (tour === undefined) return;
    const stay = page === 0 ? 14 + (started ? 0 : tour) : 9;
    const timer = setTimeout(() => {
      started = true;
      page = (page + 1) % (f.stories.length + 2);
    }, stay * 1000);
    return () => clearTimeout(timer);
  });
  let started = false;
</script>

{#snippet story(s: Story, i: number)}
  <h3>{t("round", i + 1, table.rounds)}. {x(s.resolved)}</h3>
  <ul class="played">
    {#each s.cards ?? [] as c, n (n)}
      <li><b>{c.author === s.debaters[c.side] ? t("toSelf", table.players[c.author]) : t("thrownTo", table.players[c.author], table.players[s.debaters[c.side]])}</b> {quote(x(c.name))}. {x(c.text)}</li>
    {:else}<li>{t("noThrown")}</li>{/each}
  </ul>
{/snippet}

<h2>{t("winners", f.winners.map((p) => table.players[p]).join(", "))}</h2>
{#each reasons as r (r.head)}
  <p class="why"><b>{r.head}</b>{#if r.sums}<small>{r.sums}</small>{/if}{#if r.second}<small>{r.second}</small>{/if}</p>
{/each}
{#if you !== undefined}
  {const mine = $derived(award(table, you))}
  <p class="award"><small>{t("yourAward")}</small><b>{mine.name}</b>{mine.why}</p>
{/if}
{#if page === 1}
  <section class="fade" style:--d={0}>
    <h3 class="who">{t("awards")}</h3>
    <ul class="played">
      {#each table.players as name, i (i)}{const a = $derived(award(table, i))}<li><b>{name}: {a.name}</b> {a.why}</li>{/each}
    </ul>
  </section>
{:else if page > 1}
  {#key page}<section class="fade" style:--d={0}><h3 class="who">{t("whoPlayed")}</h3>{@render story(f.stories[page - 2], page - 2)}</section>{/key}
{:else}
  <table>
    <thead>
      <tr><td></td>{#each paths as p (p)}<th scope="col">{t(p)}<small>{t("need", f.thresholds[p])}</small></th>{/each}</tr>
    </thead>
    <tbody>
      {#each table.players as name, i (i)}
        <tr class={{ won: f.winners.includes(i) }}>
          <th scope="row">{name}<small>{x(f.roles[i].name)}</small></th>
          {#each paths as p (p)}<td class={{ reached: f.scores[i][p] >= f.thresholds[p] }}>{number(f.scores[i][p])}</td>{/each}
        </tr>
      {/each}
    </tbody>
  </table>
  <p class="rule">{t("winRule")}</p>
{/if}
{#if you !== undefined}
  <details>
    <summary>{t("myPoints")}</summary>
    {#each paths as p (p)}
      <h3>{t(p)}: {number(f.scores[you][p])}, {t("need", f.thresholds[p])}</h3>
      <ul>
        {#each gainsOf(you, p) as g, i (i)}<li>{g.why === "guess" ? gainText(g) : t("inRound", g.round + 1, gainText(g))} <b>{signed(g.points)}</b></li>{:else}<li>{t("noPoints")}</li>{/each}
      </ul>
    {/each}
  </details>
  <details>
    <summary>{t("awards")}</summary>
    <ul>{#each table.players as name, i (i)}{const a = $derived(award(table, i))}<li><b>{name}: {a.name}.</b> {a.why}</li>{/each}</ul>
  </details>
  <details>
    <summary>{t("whoPlayed")}</summary>
    {#each f.stories as s, i (i)}{@render story(s, i)}{/each}
  </details>
{/if}
