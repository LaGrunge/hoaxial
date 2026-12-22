<script lang="ts">
  import Yard from "./Yard.svelte";
  import { errorText, t } from "./lib/i18n.svelte";
  import { choose, motion } from "./lib/motion.svelte";
  import { api, seen } from "./lib/net.svelte";
  import { screenSize } from "./lib/screen.svelte";
  import type { Listing } from "./lib/server.gen";

  let { go }: { go: (to: string) => void } = $props();
  let code = $state("");
  let error = $state("");
  let minutes = $state(5);
  let rooms = $state<Listing[]>([]);

  async function refresh() {
    rooms = await api<Listing[]>("/api/rooms").catch(() => rooms);
  }
  $effect(() => {
    void refresh();
    const timer = setInterval(refresh, 5000);
    return () => clearInterval(timer);
  });

  async function openTable() {
    try {
      go(`/tv/${(await api<{ code: string }>("/api/rooms", { seen: seen.list(), minutes, still: !motion.rooms })).code}`);
    } catch (e) {
      error = errorText((e as Error).message);
    }
  }

  async function enter(e: SubmitEvent) {
    e.preventDefault();
    try {
      await api(`/api/rooms/${code}`);
      go(`/r/${code}`);
    } catch (e) {
      error = errorText((e as Error).message);
    }
  }
</script>

<main class="narrow home">
  <div class="roof"><h1>{t("title")}</h1><p>{t("tagline")}</p></div>
  <Yard people={["hood", "bun", "mug", "dog", "headphones", "balloon"].map((avatar) => ({ avatar }))} acts={["blink", "blink", "glance", "quirk", "quirk", "hello"]} />
  <div class="notices">
    <form class="leaf" onsubmit={enter}>
      <h2>{t("joinPhone")}</h2>
      <label>
        {t("code")}
        <input bind:value={code} inputmode="numeric" autocomplete="off" pattern="[0-9]{'{6}'}" maxlength="6" required class="code" />
      </label>
      <button class="main">{t("next")}</button>
      {#if error}<p class="error" role="alert">{error}</p>{/if}
    </form>
    <section class="leaf rooms">
      <h2>{t("openRooms")}</h2>
      {#each rooms as r (r.code)}
        <button class="wide" onclick={() => go(`/r/${r.code}`)}>{t("roomOf", r.host)} <span>{r.players}/{r.max}</span></button>
      {:else}
        <p class="muted">{t("noOpenRooms")}</p>
      {/each}
    </section>
    <section class="leaf newroom">
      <h2>{t("newRoom")}</h2>
      <p class="muted">{t(screenSize.small ? "makeRoomHint" : "makeTvHint")}</p>
      <button class="wide" onclick={openTable}>{t(screenSize.small ? "makeRoom" : "makeTv")}</button>
      <label>
        {t("moveTime")}
        <select bind:value={minutes}>
          {#each [1, 2, 3, 5, 7, 10] as m (m)}<option value={m}>{t("minutes", m)}</option>{/each}
        </select>
      </label>
      <p class="muted">{t("moveTimeHint")}</p>
      <label class="check"><input type="checkbox" checked={motion.rooms} onchange={(e) => choose("rooms", e.currentTarget.checked)} />{t("animations")}</label>
      <p class="muted">{t("animationsHint")}</p>
    </section>
  </div>
</main>
