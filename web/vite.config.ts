import { svelte } from "@sveltejs/vite-plugin-svelte";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [svelte()],
  build: { assetsInlineLimit: 0 }, // the security policy allows fonts from files only
  server: { proxy: { "/api": { target: "http://127.0.0.1:8080", ws: true } } },
});
