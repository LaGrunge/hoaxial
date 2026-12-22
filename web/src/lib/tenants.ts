// Life behind the free windows of the lobby. Shadows, a cat and a pigeon: nobody here
// looks like an avatar or a role, so a free window does not seem taken.
const INK = "oklch(.2 .05 290)", PAPER = "oklch(.97 .012 100)", LIT = "oklch(.9 .14 92)", LEAF = "oklch(.6 .14 150)";
const GREY = "oklch(.74 .03 260)", DARK = "oklch(.5 .04 260)";

const svg = (inner: string) => `<svg viewBox="0 0 160 90" aria-hidden="true" focusable="false">${inner}</svg>`;
const eyes = (x: number, y: number, r: number, f: string) => `<g class="gaze"><circle class="eye" cx="${x - r * 1.6}" cy="${y}" r="${r}" fill="${f}"/><circle class="eye" cx="${x + r * 1.6}" cy="${y}" r="${r}" fill="${f}"/></g>`;

// Somebody in curlers walks by with a cup.
const walker = `<g class="walker" fill="${INK}"><path d="M52 92 Q52 56 74 54 H84 Q106 56 106 92Z"/><circle cx="79" cy="38" r="15"/>
  <circle cx="67" cy="26" r="6"/><circle cx="76" cy="21" r="6"/><circle cx="86" cy="22" r="6"/><circle cx="93" cy="30" r="6"/>
  <path d="M100 70 L118 60" stroke="${INK}" stroke-width="9" stroke-linecap="round"/><path d="M114 46 h13 v13 h-13z M127 49 q6 3 0 7" stroke="${INK}" stroke-width="2.500"/></g>`;

const cat = `<g class="sitter"><g class="tail"><path d="M99 88 Q122 86 118 66 Q116 58 122 52" fill="none" stroke="${INK}" stroke-width="7" stroke-linecap="round"/></g>
  <path d="M57 92 Q57 62 70 56 H90 Q103 62 103 92Z" fill="${INK}"/><g class="head"><path d="M58 52 V22 L70 31 H90 L102 22 V52 Q100 66 80 66 Q60 66 58 52Z" fill="${INK}"/>
  ${eyes(80, 45, 5.5, LIT)}<path d="M77 54 h6 l-3 3Z" fill="${PAPER}"/></g></g>`;

const pigeon = `<g class="flier"><path d="M52 74 L34 80 L40 70Z" fill="${DARK}"/><path d="M42 76 Q46 52 70 54 Q92 54 92 70 Q88 84 68 84 Q50 84 42 76Z" fill="${GREY}"/>
  <path class="wing" d="M48 72 Q56 58 78 62 Q76 76 58 78Z" fill="${DARK}"/><path d="M64 83 v7 M74 83 v7" stroke="oklch(.66 .16 40)" stroke-width="3"/>
  <g class="peck"><path d="M78 68 Q78 38 92 36 Q104 36 102 48 Q100 60 92 70Z" fill="${GREY}"/><path d="M80 60 Q90 66 97 58 L93 70 L80 70Z" fill="oklch(.58 .1 170)"/><path d="M102 44 l10 4 -10 3Z" fill="${INK}"/><circle cx="95" cy="44" r="2.200" fill="${INK}"/></g></g>`;

const water = `<g class="flower"><path d="M62 74 Q60 56 63 42" stroke="${LEAF}" stroke-width="4" fill="none"/><path d="M62 62 Q48 60 46 50 Q60 48 62 62Z M62 66 Q76 64 78 54 Q64 52 62 66Z" fill="${LEAF}"/>
  ${[0, 72, 144, 216, 288].map((a) => `<circle cx="63" cy="33" r="6" fill="${PAPER}" transform="rotate(${a} 63 41)"/>`).join("")}<circle cx="63" cy="41" r="5" fill="${LIT}"/></g>
  <path d="M46 73 H80 L76 92 H50Z" fill="oklch(.55 .13 40)"/>
  <g class="can"><path d="M108 24 h26 v22 h-26z" fill="${GREY}"/><path d="M109 40 L90 30 M86 34 l8 -8" stroke="${GREY}" stroke-width="5" stroke-linecap="round"/><path d="M134 28 q12 6 0 14" fill="none" stroke="${GREY}" stroke-width="4"/><path d="M140 35 L172 44" stroke="${INK}" stroke-width="13" stroke-linecap="round"/><circle cx="140" cy="35" r="7" fill="${INK}"/></g>
  <g class="drops" fill="oklch(.72 .11 225)"><circle cx="78" cy="36" r="2.200"/><circle cx="73" cy="46" r="2.200"/><circle cx="80" cy="54" r="2.200"/></g>`;

export const tenants: Record<string, string> = {
  lamp: svg(walker),
  spy: svg(eyes(80, 48, 5, PAPER)),
  cat: svg(cat),
  pigeon: svg(pigeon),
  water: svg(water),
};
