<script lang="ts">
  import { t } from "./lib/i18n.svelte";
  import { clock, type Room } from "./lib/net.svelte";

  let { room }: { room: Room } = $props();
  const left = $derived(
    Math.max(0, Math.ceil((room.state?.paused ? room.state.timeLeft : room.deadline - clock.now) / 1000)),
  );
</script>

<p class={["clock", left <= 10 && "late"]} role="timer">
  {#if room.state?.paused}{t("paused")},{/if}
  {#if left > 0}
    <span class="hidden">{t("time")}</span>
    {Math.floor(left / 60)}:{String(left % 60).padStart(2, "0")}
  {:else}
    {t("timeUp")}
  {/if}
</p>
