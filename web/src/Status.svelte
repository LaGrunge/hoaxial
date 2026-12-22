<script lang="ts">
  import { t } from "./lib/i18n.svelte";
  import { seat, type Room } from "./lib/net.svelte";

  let { room, go }: { room: Room; go: (to: string) => void } = $props();
</script>

{#if room.status === "gone" || room.status === "no_seat"}
  <main class="narrow">
    <h1>{t(room.status === "gone" ? "gone" : "noSeat")}</h1>
    <button
      class="main"
      onclick={() => {
        seat.drop(room.code);
        go("/");
      }}>{t("home")}</button>
  </main>
{:else if !room.state}
  <main class="narrow"><p role="status">{t("connecting")}</p></main>
{:else if room.status === "lost"}
  <p class="banner" role="status">{t("lost")}</p>
{/if}
