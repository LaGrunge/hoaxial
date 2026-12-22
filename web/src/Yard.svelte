<script lang="ts">
  // A strip of living windows on a phone. A dark one has nothing to do any more.
  import { onMount } from "svelte";
  import { idle, length, Life, type Act } from "./lib/life.svelte";
  import { avatar } from "./lib/people";

  let { people, acts }: { people: { avatar: string; done?: boolean }[]; acts?: Act[] } = $props();
  const life = new Life();
  onMount(() => idle(life, () => people.flatMap((p, i) => (p.done ? [] : [i])), acts));
</script>

<div class="yard" aria-hidden="true">
  {#each people as p, i (p.avatar)}
    <span class={["portrait", p.done && "done"]} data-act={life.acts[i]} style:--seat={i} style:--t={`${length(life.acts[i])}ms`}>
      {@html avatar(p.avatar)}<i></i><i></i>
    </span>
  {/each}
</div>
