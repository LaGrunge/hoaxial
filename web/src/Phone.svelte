<script lang="ts">
  import { onDestroy } from "svelte";
  import Clock from "./Clock.svelte";
  import Finale from "./Finale.svelte";
  import Guide from "./Guide.svelte";
  import Intro from "./Intro.svelte";
  import Status from "./Status.svelte";
  import CardsMove from "./moves/Cards.svelte";
  import CluesMove from "./moves/Clues.svelte";
  import GuessMove from "./moves/Guess.svelte";
  import SpeechMove from "./moves/Speech.svelte";
  import VoteMove from "./moves/Vote.svelte";
  import Thesis from "./Thesis.svelte";
  import type { CardInfo } from "./lib/server.gen";
  import { errorText, lang, t, type Key } from "./lib/i18n.svelte";
  import { avatar, quip, roleFigure } from "./lib/people";
  import { api, Room, seat } from "./lib/net.svelte";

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
  const meeting = $derived(!!me && table?.phase === "cards" && table.round === 0 && met !== me.role.name);
  function introduced() {
    met = me!.role.name;
    sessionStorage.setItem(metKey, met);
  }

  // A new stage starts from the top, where the guide says what to do.
  const stage = $derived(table && [table.phase, table.round, table.step, meeting, pending].join());
  $effect(() => {
    if (stage) scrollTo(0, 0);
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

  function leave() {
    room.send({ type: "leave" });
    seat.drop(code);
    go("/");
  }
</script>

<Status {room} {go} />
{#if s && room.status !== "gone" && room.status !== "no_seat"}
  <main class="narrow">
    {#if room.error}<p class="error" role="alert">{errorText(room.error)}</p>{/if}
    {#if s.you !== undefined}
      <p class="me"><span class="portrait">{@html avatar(s.seats[s.you].avatar)}</span>{s.seats[s.you].name}{#if table}<span>{t("room", code)}</span>{/if}</p>
    {/if}
    {#if !me || !table}
      <h1>{t("room", code)}</h1>
      <ul class="seats">
        {#each s.seats as p, i (p.name)}
          <li class={{ off: !p.online }}>
            <span class="portrait">{@html avatar(p.avatar)}</span>
            <span>
              {p.name}{#if i === s.you}, {t("you")}{/if}{#if i === s.host}, {t("host")}{/if}{#if !p.online}, {t("offline")}{/if}
            </span>
            {#if isHost && i !== s.you}<button onclick={() => room.send({ type: "kick", player: i })}>{t("kick")}</button>{/if}
          </li>
        {/each}
      </ul>
      {#if isHost}
        <label class="check">
          <input type="checkbox" checked={s.open} onchange={(e) => room.send({ type: "open", on: e.currentTarget.checked })} />
          {t("listed")}
        </label>
        <button class="main" disabled={s.seats.length < 3} onclick={() => room.send({ type: "start" })}>{t("start")}</button>
        {#if s.seats.length < 3}<p class="muted">{t("needPlayers")}</p>{/if}
      {:else}
        <p>{t("waitHost", s.seats[s.host].name)}</p>
      {/if}
      <div class="leaf howto">
        <h3>{t("howToPlay")}</h3>
        <ol><li>{t("h1")}</li><li>{t("h2")}</li><li>{t("h3")}</li><li>{t("h4")}</li></ol>
      </div>
      <button class="quiet" onclick={leave}>{t("leave")}</button>
    {:else if meeting}
      <Intro role={me.role} done={introduced} />
    {:else}
      <header>
        <p>{t("round", table.round + 1, table.rounds)}</p>
        {#if table.phase !== "over"}<Clock {room} />{/if}
      </header>

      {#if table.phase === "over"}
        <div class="leaf"><Finale {table} /></div>
        {#if isHost}<button class="main" onclick={() => room.send({ type: "again" })}>{t("again")}</button>{/if}
      {:else}

        {#if s.paused}
          <p class="banner">{t("paused")}</p>
        {:else}
          <Guide {me} />
          {#key `${table.phase}${table.round}${table.step}`}
            {#if table.phase === "speech"}
              <SpeechMove {room} {me} marked={s.marked ?? []} trickMarked={s.trickMarked ?? false} tricks={box.tricks} />
            {:else if !pending}
              {#if table.phase !== "guess"}<Thesis thesis={table.thesis} />{/if}
            {:else if table.phase === "cards"}
              <CardsMove {room} {me} />
            {:else if table.phase === "vote"}
              <VoteMove {room} {me} tricks={box.tricks} />
            {:else if table.phase === "clues"}
              <CluesMove {room} {me} />
            {:else if table.phase === "guess"}
              <GuessMove {room} {me} roles={box.roles} />
            {/if}
          {/key}
        {/if}

        <section class="role">
          <button class={["curtained", roleShown && "open"]} aria-expanded={roleShown} onclick={() => (roleShown = !roleShown)}>
            <span class="portrait">{#if roleShown}{@html roleFigure(me.role.name)}{/if}<i></i><i></i></span>
            <span><b>{roleShown ? me.role.name : t("role")}</b><small>{roleShown ? `«${quip(me.role.name, lang.now)}»` : t("peek")}</small><u>{t(roleShown ? "closeCurtain" : "openCurtain")}</u></span>
          </button>
          {#if roleShown}
            <p>{t("loves", me.role.loves.join(", "))}<br />{t("hates", me.role.hates.join(", "))}</p>
            {#if table.phase !== "clues" && table.phase !== "guess"}<p>{t(`wish${me.wish}` as Key)}</p>{/if}
          {/if}
        </section>

        {#if me.findings?.length}
          <details open={table.phase === "guess"}>
            <summary>{t("notebook")} ({me.findings.length})</summary>
            <ul>
              {#each me.findings as f, i (i)}
                <li>
                  {#if f.card}
                    {t("round", f.round + 1, table.rounds)}: «{f.card.text}», {t("playedBy", table.players[f.author!])}
                  {:else}
                    {table.players[f.voter!]}. {t("votedAs", (f.votes ?? []).map((v) => `${v.values[0]} ${v.tokens[0]}:${v.tokens[1]} ${v.values[1]}`).join("; "))}
                  {/if}
                </li>
              {/each}
            </ul>
          </details>
        {/if}
        <details>
          <summary>{t("howToWin")}</summary>
          <div class="leaf">
            <p>{t("winHow")}</p>
            <p><strong>{t("orator")}.</strong> {t("winOrator")}</p>
            <p><strong>{t("ideologue")}.</strong> {t("winIdeologue")}</p>
            <p><strong>{t("detective")}.</strong> {t("winDetective")}</p>
          </div>
        </details>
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
