<script lang="ts">
  import Home from "./Home.svelte";
  import Join from "./Join.svelte";
  import Phone from "./Phone.svelte";
  import Tv from "./Tv.svelte";
  import { lang, setLang, t } from "./lib/i18n.svelte";
  import { seat } from "./lib/net.svelte";

  let path = $state(location.pathname);
  const route = $derived(path.match(/^\/(tv|r)\/(\d{6})\/?$/));
  let joined = $state(0); // grows when the seat changes, so that it is read again
  const token = $derived(joined >= 0 && route?.[1] === "r" ? seat.get(route[2]) : null);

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

{#if route?.[1] === "tv"}
  {#key route[2]}<Tv code={route[2]} {go} />{/key}
{:else if route && token}
  {#key token}<Phone code={route[2]} {token} {go} />{/key}
{:else if route}
  <Join code={route[2]} {go} />
{:else}
  <Home {go} />
{/if}

{#if route?.[1] !== "tv"}
  <footer>
    <button class="quiet" lang={lang.now === "ru" ? "en" : "ru"} onclick={() => setLang(lang.now === "ru" ? "en" : "ru")}>
      {lang.now === "ru" ? "English" : "Русский"}
    </button>
  </footer>
{/if}
