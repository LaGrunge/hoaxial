<script lang="ts">
  import Home from "./Home.svelte";
  import Join from "./Join.svelte";
  import Phone from "./Phone.svelte";
  import TableOnPhone from "./TableOnPhone.svelte";
  import Tv from "./Tv.svelte";
  import { lang, setLang, t } from "./lib/i18n.svelte";
  import { seat } from "./lib/net.svelte";
  import { screenSize } from "./lib/screen.svelte";

  let path = $state(location.pathname);
  const route = $derived(path.match(/^\/(tv|r)\/(\d{6})\/?$/));
  let joined = $state(0); // grows when the seat changes, so that it is read again
  const token = $derived(joined >= 0 && route?.[1] === "r" ? seat.get(route[2]) : null);

  // A phone gets its own page instead of the television, unless the player insists.
  let forced = $state("");
  const tv = $derived(route?.[1] === "tv");
  const table = $derived(tv && (!screenSize.small || forced === route![2]));

  function go(to: string) {
    history.pushState(null, "", to);
    path = to;
    joined++;
  }

  $effect(() => {
    document.documentElement.lang = lang.now;
    document.title = t("title");
  });
</script>

<svelte:window onpopstate={() => (path = location.pathname)} />

{#if route && table}
  {#key route[2]}<Tv code={route[2]} {go} />{/key}
{:else if route && tv}
  {#key route[2]}<TableOnPhone code={route[2]} {go} show={() => (forced = route[2])} />{/key}
{:else if route && token}
  {#key token}<Phone code={route[2]} {token} {go} />{/key}
{:else if route}
  <Join code={route[2]} {go} />
{:else}
  <Home {go} />
{/if}

{#if !table}
  <footer>
    <button class="quiet" lang={lang.now === "ru" ? "en" : "ru"} onclick={() => setLang(lang.now === "ru" ? "en" : "ru")}>
      {lang.now === "ru" ? "English" : "Русский"}
    </button>
  </footer>
{/if}
