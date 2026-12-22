<script lang="ts">
  import type { PlayerView, Role } from "../lib/game.gen";
  import { t } from "../lib/i18n.svelte";
  import type { Room } from "../lib/net.svelte";

  let { room, me, roles }: { room: Room; me: PlayerView; roles: Role[] } = $props();
  let guesses = $state<Record<number, string>>({});

  function send() {
    room.send({ type: "guess", roles: Object.fromEntries(Object.entries(guesses).filter(([, r]) => r)) });
  }
</script>

<h2>{t("guessQ")}</h2>
<p class="muted">{t("guessHint")}</p>
{#each me.table.players as name, p (p)}
  {#if p !== me.you}
    <label>
      {name}
      <select onchange={(e) => (guesses[p] = e.currentTarget.value)}>
        <option value="">{t("dontKnow")}</option>
        {#each roles.filter((r) => r.name !== me.role.name) as r (r.name)}<option value={r.name}>{r.name} ({r.loves.join(", ")})</option>{/each}
      </select>
    </label>
  {/if}
{/each}
<button class="main" onclick={send}>{t("sendGuess")}</button>
