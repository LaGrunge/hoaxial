<script lang="ts">
  import { errorText, t } from "./lib/i18n.svelte";
  import { api, seat } from "./lib/net.svelte";
  import type { RoomInfo } from "./lib/server.gen";

  let { code, go }: { code: string; go: (to: string) => void } = $props();
  let name = $state(localStorage.getItem("hoaxial:name") ?? "");
  let error = $state("");
  let busy = $state(false);

  $effect(() => {
    api<RoomInfo>(`/api/rooms/${code}`).then(
      (r) => (error = r.started ? errorText("already_started") : r.full ? errorText("room_full") : ""),
      (e) => (error = errorText(e.message)),
    );
  });

  async function join(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    try {
      const { token } = await api<{ token: string }>(`/api/rooms/${code}/join`, { name, avatar: "plain" });
      localStorage.setItem("hoaxial:name", name);
      seat.set(code, token);
      go(`/r/${code}`);
    } catch (e) {
      error = errorText((e as Error).message);
    } finally {
      busy = false;
    }
  }
</script>

<main class="narrow">
  <h1>{t("room", code)}</h1>
  <form onsubmit={join}>
    <label>
      {t("yourName")}
      <input bind:value={name} maxlength="16" required autocomplete="nickname" />
    </label>
    <button class="main" disabled={busy}>{t("join")}</button>
    {#if error}<p class="error" role="alert">{error}</p>{/if}
  </form>
  <button class="quiet" onclick={() => go("/")}>{t("home")}</button>
</main>
