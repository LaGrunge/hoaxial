// How much this screen moves. "still" is chosen by people: for the whole room when it is
// opened, or for one phone. "calm" comes from the system: short fades instead of flights.

const read = (key: string) => localStorage.getItem(`hoaxial:${key}`) !== "off";
const query = matchMedia("(prefers-reduced-motion: reduce)");

export const motion = $state({
  rooms: read("animations"), // for rooms opened on this device
  own: read("motion"), // for this device alone
  room: read("animations"), // what the current room says; outside a room, the choice for new ones
  calm: query.matches,
});
query.onchange = () => (motion.calm = query.matches);

export const mode = () => (!motion.room || !motion.own ? "still" : motion.calm ? "calm" : "full");
/** Multiplies the delays of a scene: the same numbers as --k in tv.css. */
export const pace = () => ({ still: 0, calm: 0.4, full: 1 })[mode()];

/** The class goes to the page before the state does, so nothing starts to move. */
function apply() {
  document.documentElement.classList.toggle("still", mode() === "still");
}
apply();

export function setRoom(on = motion.rooms) {
  motion.room = on;
  apply();
}
export function choose(what: "rooms" | "own", on: boolean) {
  motion[what] = on;
  if (what === "rooms") motion.room = on;
  localStorage.setItem(`hoaxial:${what === "own" ? "motion" : "animations"}`, on ? "on" : "off");
  apply();
}

/** Ends every scene that is on now: a page opened in the middle shows the result. */
export function skipScenes() {
  for (const a of document.getAnimations()) if (a.effect?.getComputedTiming().endTime !== Infinity) a.finish();
}

/** Throws a copy of a card up, towards the television. */
export function fling(card: Element | null) {
  if (!card || mode() !== "full") return;
  const from = card.getBoundingClientRect();
  const copy = card.cloneNode(true) as HTMLElement;
  copy.setAttribute("aria-hidden", "true");
  copy.className += " flung";
  copy.style.cssText = `left:${from.left}px;top:${from.top}px;width:${from.width}px`;
  document.body.append(copy);
  const away = -from.bottom - 60;
  copy.animate(
    [
      { transform: "none" },
      { transform: "translateY(14px) scale(0.96) rotate(-2deg)", offset: 0.2, easing: "cubic-bezier(0.5, 0, 0.8, 0.5)" },
      { transform: `translateY(${away}px) scale(0.45) rotate(16deg)` },
    ],
    { duration: 620, easing: "ease-out" },
  ).onfinish = () => copy.remove();
}
