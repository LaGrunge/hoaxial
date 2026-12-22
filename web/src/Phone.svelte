<script lang="ts">
  import { onDestroy, onMount, tick } from "svelte";
  import Clock from "./Clock.svelte";
  import Finale from "./Finale.svelte";
  import Guide from "./Guide.svelte";
  import Intro from "./Intro.svelte";
  import Win from "./Win.svelte";
  import Stakes from "./Stakes.svelte";
  import Status from "./Status.svelte";
  import CaseMove from "./moves/Case.svelte";
  import CardsMove from "./moves/Cards.svelte";
  import CluesMove from "./moves/Clues.svelte";
  import GuessMove from "./moves/Guess.svelte";
  import SpeechMove from "./moves/Speech.svelte";
  import VoteMove from "./moves/Vote.svelte";
  import Thesis from "./Thesis.svelte";
  import Yard from "./Yard.svelte";
  import type { Finding } from "./lib/game.gen";
  import type { CardInfo } from "./lib/server.gen";
  import { errorText, t, x, type Key, quote } from "./lib/i18n.svelte";
  import { idle, length, Life } from "./lib/life.svelte";
  import { choose, motion, skipScenes } from "./lib/motion.svelte";
  import { avatar, roleFigure } from "./lib/people";
  import { api, Room, seat } from "./lib/net.svelte";
  import { onWarmup, warmupOf } from "./lib/voice";

  let { code, token, go }: { code: string; token: string; go: (to: string) => void } = $props();
  // svelte-ignore state_referenced_locally
  const room = new Room(code, token);
  onDestroy(() => room.close());
  let box = $state.raw<CardInfo>({ roles: [], tricks: {} });
  api<CardInfo>("/api/cards").then((c) => (box = c), () => {});

  const s = $derived(room.state);
  const me = $derived(s?.player);
  const table = $derived(me?.table);
  const isHost = $derived(s?.you === s?.host);
  const pending = $derived(!!me && (table?.pending ?? []).includes(me.you));
  let roleShown = $state(false);

  // The role is introduced once a match. A reload does not repeat it.
  // svelte-ignore state_referenced_locally
  const metKey = `hoaxial:met:${code}`;
  let met = $state(sessionStorage.getItem(metKey));
  const meeting = $derived(!!me && (table?.phase === "case" || table?.phase === "cards") && table.round === 0 && met !== me.role.name);
  function introduced() {
    met = me!.role.name;
    sessionStorage.setItem(metKey, met);
  }

  // A new stage starts from the top, where the guide says what to do.
  const stage = $derived(table && [table.phase, table.round, table.step, meeting, pending].join());
  $effect(() => {
    if (stage) scrollTo(0, 0);
  });

  // What the clue has told is shown at once, not only in the notebook.
  const fresh = $derived.by(() => {
    const f = me?.findings?.at(-1);
    const round = table?.phase === "case" || table?.phase === "cards" ? table.round - 1 : table?.phase === "clues" ? table.round : -1;
    return f?.round === round ? f : undefined;
  });

  // How my speech went: everybody sees it on the television, here it is about me.
  const mySide = $derived(me && table ? table.debaters.indexOf(me.you) : -1);
  const speech = $derived.by(() => {
    const r = table?.phase === "clues" ? table.result : undefined;
    return r && mySide >= 0 ? [r.speech[mySide], r.speech[0] + r.speech[1]] : undefined;
  });

  // The table waits for me: buzz where the phone can.
  const myMove = $derived(pending && stage);
  $effect(() => {
    if (myMove && navigator.userActivation?.hasBeenActive) navigator.vibrate?.(180);
  });

  // Keep the screen awake during the match, where the browser allows it.
  $effect(() => {
    if (!table) return;
    let lock: WakeLockSentinel | undefined;
    let over = false;
    const ask = () =>
      navigator.wakeLock?.request("screen").then((l) => (over ? void l.release() : (lock = l)), () => {});
    const again = () => !document.hidden && ask();
    ask();
    document.addEventListener("visibilitychange", again);
    return () => {
      over = true;
      document.removeEventListener("visibilitychange", again);
      void lock?.release();
    };
  });

  // The lobby: you wave when you come in, then everybody fidgets a little.
  const life = new Life();
  onMount(() => idle(life, () => (table ? [] : (s?.seats.map((_, i) => i) ?? [])), ["blink", "glance", "quirk", "quirk", "hello"]));
  let first = true;
  $effect(() => {
    if (!s || !first) return;
    first = false;
    if (table) void tick().then(skipScenes);
    else if (s.you !== undefined) life.cue(s.you, "hello", 350);
  });

  function leave() {
    room.send({ type: "leave" });
    seat.drop(code);
    go("/");
  }
</script>

{#snippet finding(f: Finding)}
  {#if f.card}{quote(x(f.card.text))} {t("playedBy", table!.players[f.author!])}
  {:else}{t("votedAs", table!.players[f.voter!])}
    {#each f.votes ?? [] as v (v.round)}{const top = $derived(v.tokens[0] > v.tokens[1] ? 0 : 1)}<br />{t("votedRound", v.round + 1, v.tokens[top], x(v.values[top]), x(v.values[1 - top]))}{/each}{/if}
{/snippet}

<Status {room} {go} />
{#if s && room.status !== "gone" && room.status !== "no_seat"}
  <main class="narrow">
    {#if room.error}<p class="error" role="alert">{errorText(room.error)}</p>{/if}
    {#if s.you !== undefined && (!table || meeting)}
      <p class="me"><span class="portrait">{@html avatar(s.seats[s.you].avatar)}</span>{s.seats[s.you].name}</p>
    {/if}
    {#if !me || !table}
      <h1>{t("room", code)}</h1>
      <ul class="seats">
        {#each s.seats as p, i (p.name)}
          <li class={{ off: !p.online }}>
            <span class="portrait" data-act={life.acts[i]} style:--t={`${length(life.acts[i])}ms`}>{@html avatar(p.avatar)}</span>
            <span>
              {p.name}<small>{[i === s.you && t("itsYou"), i === s.host && t("host"), !p.online && t("offline")].filter(Boolean).join(", ")}</small>
            </span>
            {#if isHost && i !== s.you}<button onclick={() => room.send({ type: "kick", player: i })}>{t("kick")}</button>{/if}
          </li>
        {/each}
      </ul>
      {#if s.warmup && s.you !== undefined && s.seats.length > 1}
        {const w = $derived(warmupOf(code, s.warmup.turn))}
        {const mine = $derived(s.warmup.votes[s.you])}
        <section class="leaf warm">
          <h2>{w.text}?</h2>
          {#if s.warmup.done}<p class="result">{onWarmup(w, s.warmup.votes)}</p>
          {:else}
            <div class="split">
              {#each ["pro", "con"] as const as side, k (side)}
                <button class={["side", side]} aria-pressed={mine === k} onclick={() => room.send({ type: "warmup", side: k })}>{t(side)}</button>
              {/each}
            </div>
            <p class="muted">{t(mine < 0 ? "warmupHint" : "warmupWait")}</p>
          {/if}
        </section>
      {/if}
      {#if isHost}
        <label class="check">
          <input type="checkbox" checked={s.open} onchange={(e) => room.send({ type: "open", on: e.currentTarget.checked })} />
          {t("listed")}
        </label>
        <button class="main" disabled={s.seats.length < 3} onclick={() => room.send({ type: "start" })}>{t("start")}</button>
        {#if s.seats.length < 3}<p class="muted">{t("needPlayers")}</p>{/if}
        <details>
          <summary>{t("tvHowTitle")}</summary>
          <ol class="plain"><li>{t("tvHow1", location.host)}</li><li>{t("tvHow2", code)}</li><li>{t("tvHow3", t("showTable"))}</li></ol>
        </details>
      {:else}
        <p>{t("waitHost", s.seats[s.host].name)}</p>
      {/if}
      {#if motion.room}
        <label class="check"><input type="checkbox" checked={motion.own} onchange={(e) => choose("own", e.currentTarget.checked)} />{t("animationsOwn")}</label>
      {/if}
      <div class="leaf howto">
        <h3>{t("howToPlay")}</h3>
        <ol><li>{t("h1")}</li><li>{t("h2")}</li><li>{t("h3")}</li><li>{t("h4")}</li></ol>
      </div>
      <button class="quiet" onclick={leave}>{t("leave")}</button>
    {:else if meeting}
      <Intro role={me.role} goals={table.goals} done={introduced} />
    {:else}
      <header>
        <p class="me"><span class="portrait">{@html avatar(s.seats[me.you].avatar)}</span><b>{me.table.players[me.you]}</b><small>{t("round", table.round + 1, table.rounds)}</small></p>
        {#if table.phase !== "over" && (s.paused || !s.untimed)}<Clock {room} />{/if}
      </header>

      {#if table.phase === "over"}
        <div class="leaf"><Finale {table} you={me.you} /></div>
        {#if isHost}<button class="main" onclick={() => room.send({ type: "again" })}>{t("again")}</button>
        {:else}<p>{t("waitHost", s.seats[s.host].name)}</p>{/if}
        <button class="quiet" onclick={leave}>{t("leave")}</button>
      {:else}

        {#if s.paused}
          <p class="banner">{t("paused")}</p>
        {:else}
          <Guide {me} />
          {#if table.phase === "speech" || table.phase === "vote"}<Stakes {me} />{/if}
          {#if speech}<p class="fresh"><strong>{t("mySpeech", ...speech)}</strong> {t(mySide >= 0 && table.result!.tricks[mySide].name ? (table.result!.tricks[mySide].success ? "myTrickWorked" : "myTrickCaught") : "myTrickNone")}</p>{/if}
          {#if table.phase === "speech"}{#each me.returned ?? [] as c (c.text)}<p class="fresh"><strong>{t("returned", x(c.name))}</strong> {t("returnedWhy", t(c.kind as Key).toLowerCase())}</p>{/each}{/if}
          {#if me.heard !== undefined && me.mine !== undefined}<p class="fresh"><strong>{t("yourFact", x(table.cards![me.mine].name))}</strong> {t(me.heard ? "factHeard" : "factUnheard")}</p>{/if}
          {#if fresh}<p class="fresh"><strong>{t("yourClue")}</strong> {@render finding(fresh)}</p>{/if}
          <section class="role">
            <button class={["curtained", "strip", roleShown && "open"]} aria-expanded={roleShown} onclick={() => (roleShown = !roleShown)}>
              <span class="portrait">{#if roleShown}{@html roleFigure(me.role.name)}{/if}<i></i><i></i></span>
              <span><b>{roleShown ? x(me.role.name) : t("role")}</b><small>{roleShown ? t("closeCurtain") : t("roleHelp")}</small></span>
            </button>
            {#if roleShown}
              <div class="leaf">
                {#if table.phase !== "clues" && table.phase !== "guess"}<p><strong>{t(`wish${me.wish}` as Key)}</strong></p>{/if}
                <p>{t("loves", me.role.loves.map(x).join(", "))}<br />{t("hates", me.role.hates.map(x).join(", "))}</p>
              </div>
            {/if}
          </section>
          {#key `${table.phase}${table.round}${table.step}${pending}`}
            <div class="stage">
            {#if table.phase === "speech"}
              <SpeechMove {room} {me} marked={s.marked ?? []} trickMarked={s.trickMarked ?? false} tricks={box.tricks} />
            {:else if !pending}
              <Yard people={s.seats.map((p, i) => ({ avatar: p.avatar, done: !(table.pending ?? []).includes(i) }))} acts={["blink", "tap", "yawn", "quirk", "glance"]} />
              {#if table.phase !== "guess"}<Thesis thesis={table.thesis} won={table.phase === "clues" ? table.result?.winner : undefined} />{/if}
            {:else if table.phase === "case"}
              <CaseMove {room} {me} />
            {:else if table.phase === "cards"}
              <CardsMove {room} {me} />
            {:else if table.phase === "vote"}
              <VoteMove {room} {me} tricks={box.tricks} />
            {:else if table.phase === "clues"}
              <CluesMove {room} {me} />
            {:else if table.phase === "guess"}
              <GuessMove {room} {me} roles={box.roles} />
            {/if}
            </div>
          {/key}
        {/if}


        {#if me.findings?.length}
          <details open={table.phase === "guess"}>
            <summary>{t("notebook")} ({me.findings.length})</summary>
            <ul>
              {#each me.findings as f, i (i)}
                <li>
                  {t("round", f.round + 1, table.rounds)}: {@render finding(f)}
                </li>
              {/each}
            </ul>
          </details>
        {/if}
        {#if table.history?.length}
          <details open={table.phase === "guess"}>
            <summary>{t("history")}</summary>
            <ul>
              {#each table.history as h, i (i)}
                <li><b>{t("round", i + 1, table.rounds)}. {x(h.resolved)}.</b> {t("historyLine", table.players[h.debaters[h.winner]], table.players[h.debaters[1 - h.winner]], h.raised.map(x).join(", "))}</li>
              {/each}
            </ul>
          </details>
        {/if}
        <details>
          <summary>{t("howToWin")}</summary>
          <Win goals={table.goals} />
        </details>
        {#if table.phase !== "guess"}
          <details>
            <summary>{t("allRoles")}</summary>
            <ul>{#each box.roles as r (r.name)}<li><b>{x(r.name)}.</b> {t("loves", r.loves.map(x).join(", "))}</li>{/each}</ul>
          </details>
        {/if}
        {#if isHost}
          <details>
            <summary>{t("hostTools")}</summary>
            <button onclick={() => room.send({ type: "pause", on: !s.paused })}>{t(s.paused ? "resume" : "pause")}</button>
            <button disabled={s.paused} onclick={() => room.send({ type: "skip" })}>{t("skip")}</button>
          </details>
        {/if}
      {/if}
    {/if}
  </main>
{/if}
