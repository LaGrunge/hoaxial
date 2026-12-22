<script lang="ts">
  import { onDestroy } from "svelte";
  import { renderSVG } from "uqr";
  import Card from "./Card.svelte";
  import Clock from "./Clock.svelte";
  import Finale from "./Finale.svelte";
  import Sound from "./Sound.svelte";
  import Status from "./Status.svelte";
  import Verdict from "./Verdict.svelte";
  import Window from "./Window.svelte";
  import { t, type Key } from "./lib/i18n.svelte";
  import { Room, seen } from "./lib/net.svelte";

  let { code, go }: { code: string; go: (to: string) => void } = $props();
  // svelte-ignore state_referenced_locally
  const room = new Room(code, "");
  onDestroy(() => room.close());
  const s = $derived(room.state);
  const table = $derived(s?.table);
  // svelte-ignore state_referenced_locally
  const qr = renderSVG(`${location.origin}/r/${code}`, { border: 1 });

  const sides = ["pro", "con"] as const;
  const seats = $derived(s?.seats ?? []);
  const phase = $derived(table?.phase);
  const wide = $derived(phase === "guess" || phase === "over");
  const speaker = $derived(phase === "speech" ? table?.speaker : undefined);
  const waits = $derived(phase !== "speech" && phase !== "over");
  const modifier = $derived(speaker === undefined ? undefined : (table?.cards ?? []).find((c) => c.kind === "modifier" && table!.debaters[c.side] === speaker));

  $effect(() => {
    if (table?.thesis.case) seen.add(table.thesis.case);
  });

  // Winners open last.
  const order = $derived.by(() => {
    const won = table?.final?.winners ?? [];
    return seats.map((_, i) => i).sort((a, b) => Number(won.includes(a)) - Number(won.includes(b)) || a - b);
  });
  const opensAt = (i: number) => 1 + order.indexOf(i) * 0.7;
  const side = (i: number) => (table && !wide && table.debaters.includes(i) ? sides[table.debaters.indexOf(i)] : undefined);
  const cardsOf = (k: number) => (table?.cards ?? []).filter((c) => c.side === k);
</script>

{#snippet person(i: number, big = false)}
  <Window
    who={seats[i]?.avatar}
    role={table?.final?.roles[i].name}
    seat={i}
    flag={side(i)}
    flagText={side(i) && t(side(i)!)}
    calm={!!table && !wide && !side(i)}
    closed={phase === "guess"}
    delay={opensAt(i)}
  >
    {#if seats[i]}
      <span class="name">{big ? t("speaks", seats[i].name) : seats[i].name}</span>
      {#if table?.final}<b class="tag pop" style:--d={opensAt(i) + 0.45}>{table.final.roles[i].name}</b>
      {:else if !seats[i].online}<b class="tag off">{t("offline")}</b>
      {:else if table && waits && !(table.pending ?? []).includes(i)}<b class="tag pop">{t("ready")}</b>{/if}
    {:else}<span>{t("free")}</span>{/if}
  </Window>
{/snippet}

<Status {room} {go} />
{#if s && room.status !== "gone"}
  <main class={["tv", (!table || seats.length > 6) && "crowd"]}>
    <div class="sky">
      <p>{#if table}{t(`phase_${table.phase}` as Key)}<small>{t("round", table.round + 1, table.rounds)}<br />{t("house")} {code}</small>{:else}{t("title")}{/if}</p>
      {#if table && !wide}<p class="now">{t((phase === "speech" ? `tv_speech${table.step}` : `tv_${phase}`) as Key, table.players[speaker ?? 0])}</p>
      {:else if !table}<p class="house">{t("house")} <b>{code}</b></p>{/if}
      <div class="tools"><Sound {room} truth={modifier?.id} curtains={order.map(opensAt)} />{#if table && phase !== "over"}<Clock {room} />{/if}</div>
    </div>

    {#if speaker !== undefined}
      {#key speaker}<div class="windows speaker">{@render person(speaker, true)}</div>{/key}
      <div class="windows row">{#each seats as p, i (p.name)}{#if i !== speaker}{@render person(i)}{/if}{/each}</div>
      {#if modifier}
        <div class="bubble"><b>{t("itsTrue")}</b><p>{modifier.text}</p></div>
      {/if}
    {:else}
      <div class={["windows", wide && "broad"]}>
        {#each { length: table ? seats.length : 8 } as _, i (i)}{@render person(i)}{/each}
      </div>
    {/if}

    {#if wide}
      <div class="bunting" style:--d={phase === "over" ? opensAt(order[order.length - 1]) + 1 : 0}>
        {#if phase === "over"}<p>{t("tv_over")}</p><Finale table={table!} />
        {:else}
          <h2>{t("whatIf")}</h2>
          <p>{t("tv_guess")}</p>
          <p>{t("cluesSpent", table!.cluesSpent)}</p>
        {/if}
      </div>
    {:else}
      <div class={["board", phase]}>
        {#if !table}
          <div class="leaf code"><span>{t("scan", location.host)}</span><b>{code.slice(0, 3)} {code.slice(3)}</b><span>{t("waitingPlayers")}</span></div>
          <div class="leaf qr" role="img" aria-label="QR">{@html qr}</div>
          <div class="leaf howto">
            <h3>{t("noRules")}</h3>
            <ol><li>{t("h1")}</li><li>{t("h2")}</li><li>{t("h3")}</li><li>{t("h4")}</li></ol>
          </div>
        {:else if phase === "cards"}
          {#key table.round}
            <div class="leaf case slap" style:--d={0.1}>
              <p>{table.thesis.story}</p>
              <span class="label pop" style:--d={1}>{t("resolved")}</span>
              <h2 class="fade" style:--d={1.3}>{table.thesis.text}</h2>
            </div>
            {#each sides as side, k (side)}
              <div class={["leaf", "stake", side, "slap"]} style:--d={2 + k * 0.25}>
                <b>{t(side)}: {table.players[table.debaters[k]]}</b><span>{t("raises", table.thesis.values[k])}</span>
              </div>
            {/each}
          {/key}
        {:else if phase === "clues"}
          <Verdict {table} />
        {:else}
          <div class="leaf mini"><p>{table.thesis.story}</p><p class="verdict"><b>{t("resolved")}</b> {table.thesis.text}</p></div>
          {#each sides as side, k (side)}
            <section class={["column", side, cardsOf(k).length === 3 && "snug", cardsOf(k).length > 3 && "strips", cardsOf(k).length > 5 && "tight", cardsOf(k).length > 7 && "packed"]}>
              <h3><b>{t(side)}</b><span>{table.players[table.debaters[k]]}</span><small>{table.thesis.values[k]}</small></h3>
              <div class="cards">
                {#each cardsOf(k) as c, n (c.id)}
                  <div class="fly" style:--d={0.2 + n * 0.25 + k * 0.12} style:--from={k ? "-6cqw" : "18cqw"}>
                    <Card card={c} label={c.kind === "modifier" ? t("modifierOpen") : undefined} fromDeck={c.fromDeck} truth={c.kind === "modifier"} />
                  </div>
                {:else}<p>{t("noCards")}</p>{/each}
              </div>
            </section>
          {/each}
        {/if}
      </div>
    {/if}
  </main>
{/if}
