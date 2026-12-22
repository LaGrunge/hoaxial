<script lang="ts">
  // A window with a person in it. In the finale the curtain hides the person and
  // opens on the role.
  import type { Snippet } from "svelte";
  import { avatar, roleFigure } from "./lib/people";

  type Props = {
    who?: string; // avatar, or nobody
    role?: string;
    seat?: number; // picks the curtain colour
    flag?: "pro" | "con";
    flagText?: string;
    calm?: boolean;
    closed?: boolean;
    delay?: number; // when the curtain opens, in seconds
    children?: Snippet; // name plate
  };
  let { who, role, seat = 0, flag, flagText, calm = false, closed = false, delay = 0, children }: Props = $props();
</script>

<div class={["window", !who && !role && "dark", calm && "calm", role && who && "reveal", closed && "closed"]} style:--seat={seat} style:--d={delay}>
  <div class="glass">
    {#if who || role}
      <div class="glow"></div>
      {#if who}{#key who}<div class="person before">{@html avatar(who)}</div>{/key}{/if}
      {#if role}<div class="person after">{@html roleFigure(role)}</div>{/if}
    {/if}
    <i class="curtain left"></i><i class="curtain right"></i><i class="bar"></i>
  </div>
  <div class="sill"></div>
  {#if flag}<span class={["flag", flag]}>{flagText}</span>{/if}
  <div class="plate">{@render children?.()}</div>
</div>
