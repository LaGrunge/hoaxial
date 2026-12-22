<script lang="ts">
  // A window with a person in it. In the finale the curtain hides the person and
  // opens on the role.
  import type { Snippet } from "svelte";
  import { length, type Act, type Look } from "./lib/life.svelte";
  import { mode } from "./lib/motion.svelte";
  import { avatar, roleFigure } from "./lib/people";
  import { tenants } from "./lib/tenants";

  type Props = {
    who?: string; // avatar, or nobody
    role?: string;
    seat?: number; // picks the curtain colour
    flag?: "pro" | "con";
    flagText?: string;
    calm?: boolean;
    closed?: boolean;
    won?: boolean;
    delay?: number; // when the curtain opens, in seconds
    after?: number; // when all of them are open
    act?: Act;
    look?: Look;
    greeting?: string;
    children?: Snippet; // name plate
  };
  let { who, role, seat = 0, flag, flagText, calm = false, closed = false, won = false, delay = 0, after = 0, act, look, greeting, children }: Props = $props();

  // The one who leaves stays in the picture until the curtain hides them.
  let last: string | undefined;
  let ghost = $state<string>();
  $effect.pre(() => {
    const gone = !who && last;
    last = who;
    ghost = gone && mode() === "full" ? gone : undefined;
    if (!gone) return;
    const timer = setTimeout(() => (ghost = undefined), 420);
    return () => clearTimeout(timer);
  });
  const shown = $derived(who ?? ghost);
</script>

<div
  class={["window", !shown && !role && "dark", calm && "calm", role && who && "reveal", closed && "closed", won && "won", ghost && "leaving"]}
  data-act={act}
  style:--seat={seat}
  style:--d={delay}
  style:--after={after}
  style:--t={`${length(act)}ms`}
  style:--lx={look?.[0] ?? 0}
  style:--ly={look?.[1] ?? 0}
>
  <div class="glass">
    {#if shown || role}
      <div class="glow"></div>
      {#if won}<div class="rays"></div>{/if}
      {#if shown}{#key shown}<div class="person before"><div class="pose">{@html avatar(shown)}</div></div>{/key}{/if}
      {#if role}<div class="person after"><div class="pose">{@html roleFigure(role)}</div></div>{/if}
    {:else if act && tenants[act]}
      <div class="tenant">{@html tenants[act]}</div>
    {/if}
    <i class="curtain left"></i><i class="curtain right"></i><i class="bar"></i>
  </div>
  <div class="sill"></div>
  {#if flag}<span class={["flag", flag]}>{flagText}</span>{/if}
  {#if greeting}<span class="greeting">{greeting}</span>{/if}
  <div class="plate">{@render children?.()}</div>
</div>
