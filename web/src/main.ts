import "@fontsource-variable/manrope";
import "@fontsource-variable/shantell-sans";
import { mount } from "svelte";
import App from "./App.svelte";
import "./style.css";
import "./tv.css";
import "./life.css";

export default mount(App, { target: document.getElementById("app")! });
