<script lang="ts">
  // The phone as a host: where we are in the round, who you are in it, what to do now
  // and what comes next.
  import type { PlayerView } from "./lib/game.gen";
  import { t, x, type Key } from "./lib/i18n.svelte";

  let { me }: { me: PlayerView } = $props();
  const table = $derived(me.table);
  const side = $derived(table.debaters.indexOf(me.you));
  // Your move looks different from waiting: people miss a quiet change of the heading.
  const mine = $derived((table.pending ?? []).includes(me.you));
  const steps = ["case", "cards", "speech", "vote", "clues"] as const;
  const now = $derived(steps.indexOf(table.phase as (typeof steps)[number]));
  const names = (who: number[]) => who.map((p) => table.players[p]).join(", ");

  const text = $derived.by((): [string, string] => {
    const pending = table.pending ?? [];
    const speaker = table.players[table.speaker ?? table.debaters[0]];
    if (table.phase === "speech") {
      if (table.speaker === me.you) {
        if (table.step >= 2) return [t("g_reply"), t("g_replyHow")];
        return [t("g_speak"), t("g_speakHow", x(side === 0 ? table.thesis.text : table.thesis.against))];
      }
      if (side < 0) return [t(table.step < 2 ? "g_listen" : "g_listenReply", speaker), t("g_listenHow")];
      if (table.step === 0) return [t("g_soon"), t("g_soonHow", speaker)];
      return side === 0 ? [t("g_soonReply"), t("g_soonReplyHow", speaker)] : [t("g_spoke"), t("g_spokeHow", speaker)];
    }
    if (!pending.includes(me.you)) {
      const last = table.round + 1 === table.rounds;
      const next = table.phase === "cards" ? t("n_cards", speaker) : t((table.phase === "clues" && last ? "n_last" : `n_${table.phase}`) as Key);
      return [t("g_done"), `${t("waitingFor", names(pending))}. ${next}`];
    }
    if (table.phase === "case") return [t("g_case"), side < 0 ? t("g_caseJudge", names(table.debaters)) : t("g_caseDebater", x(side === 0 ? table.thesis.text : table.thesis.against))];
    if (table.phase === "cards") return [t("g_cards"), t(side < 0 ? "g_cardsJudge" : "g_cardsDebater")];
    if (table.phase === "vote") return side < 0 ? [t("g_vote"), t("g_voteHow")] : [t("g_judged"), t("g_judgedHow")];
    if (table.phase === "clues") {
      const won = x(table.result?.winner === 1 ? table.thesis.against : table.thesis.text);
      const raised = t("raised", (table.result?.raised ?? []).map(x).join(", "));
      const tie = table.result?.tie ? `${t(table.result.tie === "facts" ? "tieFacts" : table.result.tie === "speech" ? "tieSpeech" : "tieDeck")} ` : "";
      const called = me.called === undefined ? "" : ` ${t(me.called ? "calledRight" : "calledWrong")}`;
      return [`${t("resolved")} ${won}`, `${tie}${raised}.${called} ${me.clues > 0 ? t(table.players.length > 3 ? "g_clue" : "g_clueCard", me.clues) : t("noClues")}`];
    }
    return [t("guessQ"), t("guessHint")];
  });
</script>

<section class={["guide", mine && "mine"]} aria-live="polite">
  {#if now >= 0}
    <ol class="steps">
      {#each steps as step, i (step)}<li class={{ past: i < now }} aria-current={i === now ? "step" : undefined}>{t(`step_${step}`)}</li>{/each}
    </ol>
    <p class={["duty", side === 0 && "pro", side === 1 && "con"]}>{t(side < 0 ? "youJudge" : side === 0 ? "youPro" : "youCon")}</p>
  {/if}
  {#key text[0]}
    <h2 class="rise">{text[0]}</h2>
    <p class="rise">{text[1]}</p>
  {/key}
</section>
