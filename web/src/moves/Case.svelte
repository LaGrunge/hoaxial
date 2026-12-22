<script lang="ts">
  // Everybody reads the case: together on the television or each on their own phone.
  import Story from "../Story.svelte";
  import type { PlayerView } from "../lib/game.gen";
  import { t } from "../lib/i18n.svelte";
  import type { Room } from "../lib/net.svelte";

  let { room, me }: { room: Room; me: PlayerView } = $props();
</script>

<div class="leaf thesis">
  <Story thesis={me.table.thesis} decision />
</div>
<div class="dock"><button class="main" onclick={() => room.send({ type: "ready" })}>{t("readDone")}</button></div>
