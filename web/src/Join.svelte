<script lang="ts">
  import { avatar, avatarIds } from "./lib/people";
  import { errorText, t, type Key } from "./lib/i18n.svelte";
  import { api, seat } from "./lib/net.svelte";
  import { screenSize } from "./lib/screen.svelte";
  import type { RoomInfo } from "./lib/server.gen";

  let { code, go }: { code: string; go: (to: string) => void } = $props();
  let name = $state(localStorage.getItem("hoaxial:name") ?? "");
  let error = $state("");
  let busy = $state(false);
  let taken = $state<string[]>([]);
  let wanted = $state(avatarIds[Math.floor(Math.random() * avatarIds.length)]);
  const chosen = $derived(taken.includes(wanted) ? avatarIds.find((a) => !taken.includes(a))! : wanted);

  async function look() {
    try {
      const r = await api<RoomInfo>(`/api/rooms/${code}`);
      taken = r.avatars;
      return r.started ? errorText("already_started") : r.full ? errorText("room_full") : "";
    } catch (e) {
      return errorText((e as Error).message);
    }
  }
  void look().then((e) => (error = e));

  async function join(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    try {
      const { token } = await api<{ token: string }>(`/api/rooms/${code}/join`, { name, avatar: chosen });
      localStorage.setItem("hoaxial:name", name);
      seat.set(code, token);
      go(`/r/${code}`);
    } catch (e) {
      const reason = (e as Error).message;
      await look();
      error = errorText(reason);
    } finally {
      busy = false;
    }
  }
</script>

<main class="narrow">
  <h1>{t("room", code)}</h1>
  {#if !screenSize.small}
    <section class="leaf">
      <p>{t("bigScreen")}</p>
      <button onclick={() => go(`/tv/${code}`)}>{t("showTable")}</button>
    </section>
  {/if}
  <form onsubmit={join}>
    <label>
      {t("yourName")}
      <input bind:value={name} maxlength="16" required autocomplete="nickname" />
    </label>
    <fieldset>
      <legend>{t("chooseAvatar")}</legend>
      <div class="avatars">
        {#each avatarIds as a (a)}
          <label class={{ off: taken.includes(a) }}>
            <input type="radio" name="avatar" value={a} checked={chosen === a} disabled={taken.includes(a)} onchange={() => (wanted = a)} />
            <span class="portrait">{@html avatar(a)}</span>
            <span>{taken.includes(a) ? t("taken") : t(`a_${a}` as Key)}</span>
          </label>
        {/each}
      </div>
    </fieldset>
    <button class="main" disabled={busy}>{t("join")}</button>
    {#if error}<p class="error" role="alert">{error}</p>{/if}
  </form>
  <button class="quiet" onclick={() => go("/")}>{t("home")}</button>
</main>
