<script lang="ts">
  import { onDestroy, tick } from "svelte";
  import { renderSVG } from "uqr";
  import Card from "./Card.svelte";
  import Clock from "./Clock.svelte";
  import Finale from "./Finale.svelte";
  import Sound from "./Sound.svelte";
  import Status from "./Status.svelte";
  import Story from "./Story.svelte";
  import Stray from "./Stray.svelte";
  import Verdict from "./Verdict.svelte";
  import Window from "./Window.svelte";
  import { lines } from "./lib/announcer.svelte";
  import { Director } from "./lib/director.svelte";
  import { t, x, type Key } from "./lib/i18n.svelte";
  import { mode, pace, skipScenes } from "./lib/motion.svelte";
  import { Room, seen } from "./lib/net.svelte";
  import { award, onLate, onWarmup, warmupOf } from "./lib/voice";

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
  const look = $derived(phase === "case" ? "reading" : phase); // .case is the sheet with the case
  const wide = $derived(phase === "guess" || phase === "over");
  const speaker = $derived(phase === "speech" ? table?.speaker : undefined);
  const waits = $derived(phase !== "speech" && phase !== "over");
  const modifier = $derived(speaker === undefined ? undefined : (table?.cards ?? []).find((c) => c.kind === "modifier" && table!.debaters[c.side] === speaker));

  // The last one or two are called by name, otherwise the whole room waits in silence.
  const late = $derived.by(() => {
    const p = table?.pending ?? [];
    return waits && p.length <= 2 && p.length < seats.length ? p.map((i) => seats[i].name).join(", ") : "";
  });

  // The caretaker teases the last one, but not at once.
  let slow = $state(false);
  $effect(() => {
    slow = false;
    if (!late || phase === "case" || phase === "cards") return; // people read and prepare, nobody hurries them
    const timer = setTimeout(() => (slow = true), 20_000);
    return () => clearTimeout(timer);
  });
  const tease = $derived(slow && table && table.pending.length === 1 ? onLate(table, lines.all) : undefined);
  const call = $derived(t("waitingFor", late) + (tease ? `. ${tease.text}` : ""));
  const gone = $derived(tease && !seats[table!.pending[0]]?.online); // the phone sleeps, teasing will not help

  const now = $derived(
    !table ? "" : late ? call : phase === "clues" && !table.cluesLeft ? t("tv_noClues") : t((phase === "speech" ? `tv_speech${table.step}` : `tv_${phase}`) as Key, table.players[speaker ?? 0]),
  );

  $effect(() => {
    if (table?.thesis.case) seen.add(table.thesis.case);
  });

  // Winners open last.
  const order = $derived.by(() => {
    const won = table?.final?.winners ?? [];
    return seats.map((_, i) => i).sort((a, b) => Number(won.includes(a)) - Number(won.includes(b)) || a - b);
  });
  const opensAt = (i: number) => 1 + order.indexOf(i) * 0.7;
  const allOpen = $derived(opensAt(order[order.length - 1]));

  // In the lobby a player keeps their window even if a neighbour leaves.
  let held: string[] = [];
  const windows = $derived.by(() => {
    const names = seats.map((p) => p.name);
    if (table) return names.map((_, i) => i);
    held = Array.from({ length: 8 }, (_, w) => (names.includes(held[w]) ? held[w] : ""));
    for (const n of names) if (!held.includes(n)) held[held.indexOf("")] = n;
    return held.map((n) => names.indexOf(n));
  });

  // A page opened in the middle of a match shows the result of the scene, not the scene.
  const scene = $derived(table && `${table.round} ${table.phase} ${table.step}`);
  let first: string | undefined | null = $state(null);
  const fresh = $derived(first === scene);
  $effect.pre(() => {
    if (!s) return;
    if (first !== null) {
      if (first !== scene) first = ""; // the first scene is over and will not come back
      return;
    }
    first = scene;
    if (table) void tick().then(skipScenes);
  });
  const director = new Director(() => !s ? undefined : { seats, windows, table, paused: s.paused, truth: !!modifier, reveal: allOpen, fresh });
  const life = director.life;
  const tour = $derived(fresh ? 0 : (allOpen + 1) * pace());
  // The lobby votes on a joke case, the windows show who is for and who is against.
  const warm = $derived(s?.warmup);
  const warming = $derived(!!warm && seats.length > 1);
  const side = (i: number) => (warming && warm!.votes[i] >= 0 ? sides[warm!.votes[i]] : table && !wide && table.debaters.includes(i) ? sides[table.debaters.indexOf(i)] : undefined);
  const cardsOf = (k: number) => (table?.cards ?? []).filter((c) => c.side === k);
</script>

{#snippet person(i: number, big = false, w = i)}
  <Window
    who={seats[i]?.avatar}
    role={table?.final?.roles[i].name}
    seat={w}
    flag={side(i)}
    flagText={side(i) && t(side(i)!)}
    calm={!!table && !wide && !side(i)}
    closed={phase === "guess"}
    won={table?.final?.winners.includes(i)}
    delay={opensAt(i)}
    after={allOpen + 0.9}
    act={life.acts[w]}
    look={director.look(w, table)}
    greeting={director.greetings[w] === undefined ? undefined : t(`hello${director.greetings[w]}` as Key)}
  >
    {#if seats[i]}
      <span class="name">{big ? t("speaks", seats[i].name) : seats[i].name}</span>
      {#if table?.final}<b class="tag pop" style:--d={opensAt(i) + 0.45}>{x(table.final.roles[i].name)}</b><i class="medal fade" style:--d={allOpen + 1.2}>{award(table, i).name}</i>
      {:else if !seats[i].online}<b class="tag off">{t("offline")}</b>
      {:else if table && waits && !(table.pending ?? []).includes(i)}<b class="tag pop">{t(phase === "guess" ? "guessed" : "ready")}</b>{/if}
    {:else}<span class="vacant">{t("free")}</span>{/if}
  </Window>
{/snippet}

<Status {room} {go} />
{#if s && room.status !== "gone"}
  <main class={["tv", (!table || seats.length > 6) && "crowd", table ? look : "lobby", !table && seats.length >= 3 && "enough"]}>
    <div class="bulbs" aria-hidden="true">
      {#each [0, 1, 2] as n (n)}<svg viewBox="0 0 330 26"><path d="M0 0 Q165 26 330 0" />{#each [30, 84, 138, 192, 246, 300] as cx (cx)}<circle {cx} cy={5 + 26 * 2 * (cx / 330) * (1 - cx / 330)} r="5" />{/each}</svg>{/each}
    </div>
    <div class="sky">
      <p>{#key phase}<span class="rise">{#if table}{t(`phase_${table.phase}` as Key)}<small>{t("round", table.round + 1, table.rounds)}<br />{t("house")} {code}</small>{:else}{t("title")}{/if}</span>{/key}</p>
      {#if table && !wide}{#key now}<p class="now rise">{now}</p>{/key}
      {:else if !table}<p class="house">{t("house")} <b>{code}</b></p>{/if}
      <div class="tools"><Sound {room} nudge={slow} tease={gone ? "drop" : tease?.file} truth={modifier?.id} {fresh} curtains={order.map(opensAt)} />{#if table && phase !== "over" && (s.paused || !s.untimed)}<Clock {room} />{/if}</div>
    </div>

    {#if speaker !== undefined}
      {#key speaker}<div class="windows speaker">{@render person(speaker, true)}</div>{/key}
      <div class="windows row">{#each seats as p, i (p.name)}{#if i !== speaker}{@render person(i)}{/if}{/each}</div>
      {#if modifier && director.truth}
        <div class="bubble"><b>{t("itsTrue")}</b><p>{x(modifier.text)}</p></div>
      {/if}
    {:else if phase !== "case"}
      <div class={["windows", wide && "broad"]}>
        {#each windows as i, w (w)}{@render person(i, false, w)}{/each}
        {#if director.plane}
          {const { from, to } = $derived(director.plane)}
          <div class="plane" style:--x1={from % 2} style:--y1={Math.floor(from / 2)} style:--x2={to % 2} style:--y2={Math.floor(to / 2)} style:--flip={to % 2 < from % 2 ? -1 : 1}>
            <svg viewBox="0 0 60 34"><path d="M0 4 L60 12 L16 20Z" /><path d="M16 20 L60 12 L22 34Z" /></svg>
          </div>
        {/if}
      </div>
    {/if}

    {#if wide}
      {#key phase}<div class="bunting" style:--d={phase === "over" ? allOpen + 1 : 0}>
        {#if phase === "over"}<p>{t("tv_over")}</p><Finale table={table!} {tour} />
        {:else}
          <h2>{t("whatIf")}</h2>
          <p>{late ? call : t("tv_guess")}</p>
        {/if}
      </div>{/key}
    {:else}
      <div class={["board", look]}>
        {#if !table}
          <div class="leaf code"><span>{t("scan", location.host)}</span><b>{code.slice(0, 3)} {code.slice(3)}</b><span>{!seats.length ? t("firstLeads") : seats.length < 3 ? t("waitingPlayers") : t("waitHost", seats[s.host].name)}</span></div>
          <div class="leaf qr" role="img" aria-label="QR">{@html qr}</div>
          {#if warming}
            {const w = $derived(warmupOf(code, warm!.turn))}
            {#key warm!.turn}<div class="leaf warm slap">
              <h3>{t("warmup")}</h3>
              <p class="question">{w.text}</p>
              {#if warm!.done}<p class="result pop">{onWarmup(w, warm!.votes)}</p>
              {:else}<p>{t("warmupHow", warm!.votes.filter((v) => v >= 0).length, seats.length)}</p>{/if}
            </div>{/key}
          {:else}
            <div class="leaf howto">
              <h3>{t("noRules")}</h3>
              <ol><li>{t("h1")}</li><li>{t("h2")}</li><li>{t("h3")}</li><li>{t("h4")}</li></ol>
            </div>
          {/if}
        {:else if phase === "case"}
          {#key table.round}
            <div class="leaf slap" style:--d={0.1}><Story thesis={table.thesis} decision hooks={false} /></div>
          {/key}
          <ul class="readers">
            {#each seats as p, i (p.name)}{const done = $derived(!(table.pending ?? []).includes(i))}<li class={{ done }}>{p.name}{#if done}<small>{t("ready")}</small>{/if}</li>{/each}
          </ul>
        {:else if phase === "cards"}
          {#key table.round}
            <div class="leaf case slap" style:--d={0.1}>
              <p>{x(table.thesis.story)}</p>
              <span class="label pop" style:--d={1}>{t("proposed")}</span>
              <h2 class="fade" style:--d={1.3}>{x(table.thesis.text)}</h2>
            </div>
            {#each sides as side, k (side)}
              <div class={["leaf", "stake", side, "slap"]} style:--d={2 + k * 0.25}>
                <b>{t(side)}: {table.players[table.debaters[k]]}</b><span>{t("raises", x(table.thesis.values[k]))}</span>{#if table.thesis.hooks[k]}<span class="hook">{x(table.thesis.hooks[k])}</span>{/if}
              </div>
            {/each}
          {/key}
        {:else if phase === "clues"}
          <Verdict {table} />
        {:else}
          <div class="leaf mini"><p>{x(table.thesis.story)} <strong>{t("heroIs", x(table.thesis.hero))}</strong></p><p class="verdict"><b>{t("proposed")}</b> {x(table.thesis.text)}</p></div>
          {#each sides as side, k (side)}
            <section class={["column", side, cardsOf(k).length === 3 && "snug", cardsOf(k).length > 3 && "strips", cardsOf(k).length > 5 && "tight", cardsOf(k).length > 7 && "packed"]}>
              <h3><b>{t(side)}</b><span>{table.players[table.debaters[k]]}</span><small>{x(table.thesis.values[k])}</small></h3>
              <div class="cards">
                {#each cardsOf(k) as c, n (c.id)}
                  <div class="fly" style:--d={0.2 + n * 0.25 + k * 0.12} style:--from={k ? "-6cqw" : "18cqw"}>
                    <Card card={c} label={c.kind === "modifier" ? t("modifierOpen") : undefined} fromDeck={c.fromDeck} truth={c.kind === "modifier"} />
                  </div>
                {:else}<p>{t("noCards")}</p>{/each}
              </div>
            </section>
          {/each}
          {#if phase === "speech"}
            <ol class="order">
              {#each [0, 1, 1, 0] as k, n (n)}
                <li class={[sides[k], n < table.step && "past"]} aria-current={n === table.step ? "step" : undefined}><b>{table.players[table.debaters[k]]}</b> {t(n < 2 ? "turnSpeech" : "turnReply")}</li>
              {/each}
            </ol>
          {/if}
        {/if}
      </div>
    {/if}
    {#if director.stray}<Stray />{/if}
    {#if phase === "over" && mode() === "full" && !fresh}
      <div class="scraps" aria-hidden="true" style:--d={allOpen + 0.7}>{#each { length: 22 } as _, i (i)}<i style:--n={i} style:left={`${(i * 37) % 59}cqw`}></i>{/each}</div>
    {/if}
  </main>
{/if}
