// People of the yard. Flat shapes on a 100x100 field: a body, a head, a face and a
// prop that makes the silhouette. Avatars must not hint at a role.
import { lang } from "./i18n.svelte";

interface Figure {
  sw: string; // clothes
  sk: string; // skin
  back?: string;
  pat?: string;
  eyes?: string;
  mouth?: string;
  head?: string;
  prop?: string;
  noarm?: boolean;
}

const svg = (box: string, inner: string) => `<svg viewBox="${box}" aria-hidden="true" focusable="false">${inner}</svg>`;
const p = (d: string, f: string, x = "") => `<path d="${d}" fill="${f}" ${x}/>`;
const c = (cx: number, cy: number, r: number, f: string, x = "") => `<circle cx="${cx}" cy="${cy}" r="${r}" fill="${f}" ${x}/>`;
const l = (d: string, st: string, w = 2.5, x = "") =>
  `<path d="${d}" fill="none" stroke="${st}" stroke-width="${w}" stroke-linecap="round" stroke-linejoin="round" ${x}/>`;

const CI = "oklch(.2 .05 290)", CW = "oklch(.97 .012 100)", CY = "oklch(.9 .14 92)", CB = "oklch(.72 .14 25)";
const T1 = "oklch(.84 .07 60)", T2 = "oklch(.72 .09 55)", T3 = "oklch(.9 .05 65)", T4 = "oklch(.6 .09 50)";
const dk = (s: string) => s.replace(/oklch\(\.(\d+)/, (_, a: string) => "oklch(." + String(Math.max(10, parseInt(a.padEnd(2, "0")) - 9)));
/** Part of a figure that life.css moves. */
const g = (name: string, inner: string) => `<g class="${name}">${inner}</g>`;
const eye = (cx: number, cy: number, r = 1.8) => c(cx, cy, r, CI, 'class="eye"');
const mirror = (inner: string) => `<g transform="translate(100 0) scale(-1 1)">${inner}</g>`;

const cFig = (o: Figure) => {
  const sleeve = dk(o.sw);
  // Raised and clapping arms wait below the sill, a gesture brings them up.
  const raised = g("arm", l("M22 98 L18 74", sleeve, 11) + l("M13.5 62 l-2.5 -7 M17.5 60 v-8.5 M21.5 62 l2.5 -7", o.sk, 3.6) + c(17.5, 64.5, 6.3, o.sk));
  const clap = g("clap", l("M20 104 L40 84", sleeve, 11) + `<ellipse cx="44" cy="79" rx="5" ry="8" fill="${o.sk}" transform="rotate(14 44 79)"/>`);
  const say = g("say", p("M45.2 43.2 Q50 42.2 54.8 43.2 Q55 49.500 50 49.500 Q45 49.500 45.2 43.2Z", "oklch(.3 .1 20)") + `<ellipse cx="50" cy="47.700" rx="2.600" ry="1.300" fill="${CB}"/>`);
  return svg("0 0 100 100", `${o.back ? g("head", o.back) : ""}<path d="M4 125 V101 Q6 62 34 57 L66 57 Q94 62 96 101 V125Z" fill="${o.sw}"/>${o.pat || ""}
 <rect x="43" y="44" width="14" height="18" rx="6" fill="${dk(o.sk)}"/>${g("head", `<ellipse cx="50" cy="33" rx="15" ry="17" fill="${o.sk}"/>
 <circle cx="40.5" cy="40" r="3.4" fill="${CB}" opacity=".5"/><circle cx="59.5" cy="40" r="3.4" fill="${CB}" opacity=".5"/>
 ${o.eyes || eye(44.5, 34) + eye(55.5, 34)}${l("M50 34 q-2.5 6 1 7", dk(o.sk), 1.7)}${g("mouth", o.mouth || l("M46 44 q4 3.5 8 0", CI, 1.7))}${o.head || ""}${o.mouth === " " ? "" : say}`)}
 ${raised}${o.noarm ? "" : mirror(raised)}${o.noarm ? "" : g("folded", `<path d="M9 125 V101 Q9 83 28 83 H72 Q91 83 91 101 V125Z" fill="${sleeve}"/><ellipse class="paw left" cx="36" cy="85.5" rx="8.5" ry="5" fill="${o.sk}"/><ellipse class="paw right" cx="64" cy="85.5" rx="8.5" ry="5" fill="${o.sk}"/>`)}${o.prop ? g("prop", o.prop) : ""}${clap}${mirror(clap)}`);
};

export const avatars: Record<string, () => string> = {
  mug: ()=>cFig({sw:'oklch(.86 .15 95)',sk:T1,pat:l('M11 71 Q50 63 89 71',CW,4.5),
  head:p('M33 45 Q27 11 50 12 Q73 11 67 45 L63 45 Q67 28 57 23 Q46 31 37 26 Q33 34 37 45Z','oklch(.48 .13 35)'),
  prop:g("mug",g("steam",l('M61 62 q-2 -4 1 -7 M66 62 q-2 -4 1 -7',CW,1.6))+`<rect x="57" y="66" width="13" height="16" rx="2.5" fill="${CW}"/>`+l('M70 70 q6 3 0 8',CW,2.6))}),
  hood: ()=>cFig({sw:'oklch(.6 .12 150)',sk:T2,back:`<ellipse cx="50" cy="38" rx="25" ry="26" fill="oklch(.5 .11 150)"/>`,
  pat:l('M44 60 V74 M56 60 V74',CW,2),mouth:l('M46 46 q4 2 8 0',CW,1.7),
  head:p('M35 37 Q35 53 50 53 Q65 53 65 37 Q58 44 50 43 Q42 44 35 37Z','oklch(.38 .06 50)')+p('M35 30 Q33 14 50 14 Q67 14 65 30 Q58 21 50 21 Q42 21 35 30Z','oklch(.38 .06 50)'),
  prop:g("tail",l('M91 84 Q102 78 97 66 Q95 60 99 56',CI,4.5))+p('M71 64 L73 53 Q82 50 91 53 L93 64 Q91 72 82 72 Q73 72 71 64Z',CI)+p('M71 60 L69 46 L79 54Z',CI)+g("ear",p('M85 54 L95 46 L93 60Z',CI))+c(77.5,61,2.2,CY,'class="pet"')+c(86.5,61,2.2,CY,'class="pet"')+p('M80.5 65 h3 l-1.5 2Z',CB)}),
  bun: ()=>cFig({sw:'oklch(.55 .13 250)',sk:T3,pat:c(22,74,3,CW)+c(40,66,3,CW)+c(60,70,3,CW)+c(78,74,3,CW)+c(50,78,3,CW),
  head:c(50,11,8,'oklch(.82 .015 260)')+p('M34 33 Q32 14 50 14 Q68 14 66 33 Q62 22 50 21 Q38 22 34 33Z','oklch(.82 .015 260)')
   +g("glasses",c(44.5,34,5.5,'none',`stroke="${CI}" stroke-width="1.6"`)+c(55.5,34,5.5,'none',`stroke="${CI}" stroke-width="1.6"`))}),
  headphones: ()=>cFig({sw:'oklch(.65 .1 200)',sk:T4,mouth:p('M45 43.5 q5 6 10 0Z',CW),
  head:p('M35 29 Q35 15 50 15 Q65 15 65 29 Q58 20 50 20 Q42 20 35 29Z',CI)+l('M33 33 Q31 9 50 9 Q69 9 67 33',CI,3.2)
   +`<rect x="27" y="27" width="9" height="15" rx="4.5" fill="oklch(.8 .1 350)"/><rect x="64" y="27" width="9" height="15" rx="4.5" fill="oklch(.8 .1 350)"/>`,
  prop:g("tune",l('M80 40 V26 L90 23 V37',CI,2.4)+c(77.5,40.5,3,CI)+c(87.5,37.5,3,CI))}),
  plant: ()=>cFig({sw:'oklch(.5 .13 310)',sk:T3,back:p('M29 84 Q22 10 50 10 Q78 10 71 84Z',CI),
  mouth:l('M47 45 h6',CI,1.7),head:p('M35 31 Q36 15 50 15 Q64 15 65 31 Q50 23 35 31Z',CI),
  prop:g("leaves",p('M16 83 Q4 70 8 58 Q18 66 16 83Z M16 83 Q28 72 26 60 Q15 68 16 83Z M16 83 Q14 66 17 54 Q22 66 16 83Z','oklch(.6 .14 150)'))+p('M8 82 H24 L22 98 H10Z','oklch(.5 .12 40)')}),
  canary: ()=>cFig({sw:CW,sk:T1,pat:l('M12 69 Q50 61 88 69 M8 79 Q50 71 92 79','oklch(.4 .12 262)',3.6),
  head:[[37,23,7],[45,17,7.5],[55,17,7.5],[63,23,7],[34,31,5],[66,31,5]].map(a=>c(a[0],a[1],a[2],'oklch(.36 .07 45)')).join('')
   +g("bird",`<ellipse cx="56" cy="6.5" rx="7" ry="5" fill="oklch(.68 .13 230)"/>`+c(61,3.5,3.6,"oklch(.68 .13 230)")+p('M64 3 l5 1.2 -5 1.6Z','oklch(.66 .16 50)')+c(61.8,3,.8,CI)+p('M49 6 l-6 -3 1 6Z',"oklch(.55 .13 240)"))}),
  dog: () => cFig({ sw: "oklch(.7 .13 60)", sk: T4, mouth: p("M45 43.5 q5 6 10 0Z", CW),
    head: p("M33 34 Q28 10 50 11 Q72 10 67 34 Q64 24 58 22 L55 26 L51 21 L46 26 L43 22 Q36 24 33 34Z", CI),
    prop: p("M66 72 Q64 58 72 56 L88 56 Q96 58 94 72 Q92 84 80 84 Q68 84 66 72Z", "oklch(.93 .03 80)") + g("flap left", p("M68 57 Q60 58 61 72 Q66 74 70 64Z", "oklch(.5 .09 50)")) + g("flap right", p("M92 57 Q100 58 99 72 Q94 74 90 64Z", "oklch(.5 .09 50)")) + c(75, 67, 1.9, CI, 'class="pet"') + c(85, 67, 1.9, CI, 'class="pet"') + `<ellipse cx="80" cy="73" rx="3.4" ry="2.4" fill="${CI}"/>` + g("tongue", p("M78 77 h4 v4 q-2 2.500 -4 0Z", CB)) }),
  scarf: () => cFig({ sw: "oklch(.5 .1 25)", sk: T1,
    pat: p("M32 55 Q50 66 68 55 L71 64 Q50 76 29 64Z", "oklch(.68 .13 230)") + g("scarf", p("M58 66 L70 63 L73 88 H61Z", "oklch(.68 .13 230)") + l("M62 82 h11 M61 76 h11", CW, 2)),
    eyes: l("M42 34 q2.500 -3 5 0", CI, 1.8, 'class="eye"') + l("M53 34 q2.500 -3 5 0", CI, 1.8, 'class="eye"'),
    head: p("M33 30 Q30 6 50 7 Q70 6 67 30 Q50 22 33 30Z", "oklch(.68 .13 230)") + `<rect x="31" y="23" width="38" height="7" rx="3.500" fill="${CW}"/>` + c(50, 6, 5, CW, 'class="pompom"') }),
  fish: () => cFig({ sw: "oklch(.5 .09 170)", sk: T2,
    pat: p("M41 57 L50 68 L59 57Z", CW), mouth: l("M46 46.500 q4 2 8 0", CI, 1.7),
    head: p("M35 34 Q34 55 50 55 Q66 55 65 34 Q63 43 57 41 Q50 38 43 41 Q37 43 35 34Z", "oklch(.6 .15 45)") + l("M41 29 q3.500 -2 6 0 M53 29 q3.500 -2 6 0", "oklch(.6 .15 45)", 2.2) + l("M46 46 q4 2 8 0", CW, 1.8),
    prop: c(80, 72, 16, "oklch(.88 .06 220)", `stroke="${CW}" stroke-width="2.500"`) + p("M65.500 68 H94.500 Q96 86 80 87 Q64 86 65.500 68Z", "oklch(.72 .11 225)") + g("fish", p("M73 76 Q79 69 86 76 Q79 83 73 76Z M85 76 L92 71 V81Z", "oklch(.7 .19 45)") + c(77, 75, 1.2, CI)) + g("bubbles", c(74, 71, 1.3, CW) + c(76.500, 74, 0.9, CW)) + `<rect x="70" y="54" width="20" height="4" rx="2" fill="${CW}"/>` }),
  balloon: () => cFig({ sw: "oklch(.72 .12 350)", sk: T4, back: p("M31 34 Q28 9 50 9 Q72 9 69 34 L72 60 Q50 68 28 60Z", "oklch(.42 .1 30)"),
    pat: l("M50 60 V80", CW, 2.4) + c(45, 68, 1.8, CW) + c(55, 68, 1.8, CW), mouth: p("M45 43.5 q5 6 10 0Z", CW),
    head: p("M34 32 Q34 14 50 14 Q66 14 66 32 Q61 21 46 21 Q38 23 34 32Z", "oklch(.42 .1 30)"),
    prop: g("balloon", l("M84 34 Q80 58 66 84", CI, 1.4) + `<ellipse cx="85" cy="18" rx="12" ry="15" fill="oklch(.62 .21 25)"/>` + p("M82 36 L85 32 L88 36Z", "oklch(.62 .21 25)") + l("M79 12 q1.500 -4 5 -5", CW, 2)) }),
};

const roles: Record<string, () => string> = {
 'Вахтёр':()=>cFig({sw:'oklch(.36 .09 262)',sk:T1,pat:c(50,66,2.2,CY)+c(50,75,2.2,CY)+`<rect x="14" y="62" width="16" height="5" rx="1.5" fill="${CY}" transform="rotate(-14 22 64)"/><rect x="70" y="62" width="16" height="5" rx="1.5" fill="${CY}" transform="rotate(14 78 64)"/>`,
  eyes:l('M41 33 h7 M52 33 h7',CI,2)+eye(44.5,35.5,1.5)+eye(55.5,35.5,1.5),mouth:' ',
  head:p('M31 23 Q33 5 50 5 Q67 5 69 23Z','oklch(.36 .09 262)')+`<rect x="31" y="20" width="38" height="5.5" fill="${CI}"/>`+p('M28 25.5 H72 L76 31 H24Z',CI)+c(50,13,4,CY)
   +`<rect x="39" y="37" width="9.5" height="6.5" rx="1.5" fill="${CW}" fill-opacity=".5" stroke="${CI}" stroke-width="1.4"/><rect x="51.500" y="37" width="9.5" height="6.5" rx="1.5" fill="${CW}" fill-opacity=".5" stroke="${CI}" stroke-width="1.4"/>`
   +p('M36 46 Q43 40 50 45 Q57 40 64 46 Q58 53 50 49 Q42 53 36 46Z','oklch(.88 .01 260)'),
  prop:`<rect x="70" y="66" width="12" height="17" rx="1.5" fill="oklch(.7 .13 60)"/><rect x="69" y="72" width="14" height="11" rx="1.5" fill="oklch(.75 .02 260)"/>`+l('M83 74 q6 3 0 7','oklch(.75 .02 260)',2.4)+c(76,66,3.5,CY)+l('M73 61 q-2 -4 1 -7',CW,1.5,'opacity=".8"')}),
 'Хиппи':()=>cFig({sw:'oklch(.66 .2 340)',sk:T2,back:p('M24 90 Q12 8 50 8 Q88 8 76 90Z','oklch(.52 .12 50)'),
  pat:c(50,78,13,CY)+c(50,78,8,'oklch(.7 .13 200)')+c(50,78,3.5,CW),noarm:true,
  eyes:c(44,34,5.8,'oklch(.82 .1 350)',`stroke="${CI}" stroke-width="1.5"`)+c(56,34,5.8,'oklch(.82 .1 350)',`stroke="${CI}" stroke-width="1.5"`),mouth:p('M45 43.5 q5 6 10 0Z',CW),
  head:p('M35 33 Q33 15 50 15 Q67 15 65 33 Q60 22 50 22 Q40 22 35 33Z','oklch(.52 .12 50)')+`<rect x="35" y="23" width="30" height="4" fill="oklch(.72 .15 150)"/>`
   +c(62,20,2.8,CW)+c(67,21,2.8,CW)+c(68,26,2.8,CW)+c(63,28,2.8,CW)+c(65,24,2.4,CY),
  prop:p('M96 101 L80 72 L88 68 L101 96Z','oklch(.66 .2 340)')+l('M80 64 L76 52 M84 63 L86 51',T2,5)+c(83,68,6,T2)}),
 'Яжемать':()=>cFig({sw:'oklch(.62 .2 5)',sk:T3,noarm:true,
  eyes:l('M40 28.500 L48 31.5 M60 27 L52 31.5',CI,2.4)+eye(44.5,35,1.9)+eye(55.5,35,1.9),mouth:p('M47 44.500 Q50 42 53 44.500 Q50 47.500 47 44.500Z','oklch(.5 .19 18)'),
  head:c(50,8,8.5,'oklch(.38 .08 40)')+p('M34 33 Q31 13 50 13 Q69 13 66 33 Q62 22 50 21 Q38 22 34 33Z','oklch(.38 .08 40)')+c(34.500,42,2.4,CY)+c(65.5,42,2.4,CY),
  prop:p('M8 101 Q14 70 40 68 Q62 68 66 86 L70 101Z','oklch(.9 .05 200)')+c(34,76,11,T1)+p('M23 75 Q34 59 45 75Z',CW)+l('M28.500 78 q2.500 -2.200 5 0 M37 78 q2.500 -2.200 5 0',CI,1.4)+c(35,84,3.4,CY,`stroke="${CI}" stroke-width="1.2"`)
   +p('M96 101 L78 70 L86 65 L101 92Z','oklch(.62 .2 5)')+l('M80 62 L79 48',T3,5.5)+c(81,66,6,T3)}),
 'Бабушка у подъезда':()=>cFig({sw:'oklch(.46 .12 320)',sk:T1,back:p('M27 44 Q24 8 50 8 Q76 8 73 44 Q68 58 50 60 Q32 58 27 44Z','oklch(.68 .16 150)'),
  pat:c(20,76,2,CY)+c(36,68,2,CY)+c(64,70,2,CY)+c(80,76,2,CY),
  eyes:l('M42 34.500 q2.500 -2.800 5 0 M53 34.500 q2.500 -2.800 5 0',CI,1.8)+c(44.5,34,5,'none',`stroke="${CI}" stroke-width="1.4"`)+c(55.5,34,5,'none',`stroke="${CI}" stroke-width="1.4"`),
  mouth:l('M45 43.500 q5 5 10 0',CI,1.7)+`<rect x="48.500" y="45" width="3" height="3" fill="${CW}"/>`,
  head:p('M32 34 Q30 11 50 11 Q70 11 68 34 Q64 20 50 19 Q36 20 32 34Z','oklch(.68 .16 150)')+c(36,17,1.8,CW)+c(50,13.500,1.8,CW)+c(64,17,1.8,CW)
   +p('M50 54 L39 68 L48 64Z M50 54 L61 68 L52 64Z','oklch(.68 .16 150)')+c(50,55.5,4,'oklch(.54 .14 150)'),
  prop:p('M68 68 H88 L78 90Z','oklch(.78 .07 80)')+c(73,68,1.6,CI)+c(78,66,1.6,CI)+c(83,68,1.6,CI)+c(78,70,1.6,CI)}),
 'Либертарианец':()=>cFig({sw:'oklch(.4 .07 200)',sk:T2,pat:p('M40 57 L50 80 L60 57Z',CW)+p('M50 61 L41 56 V67Z M50 61 L59 56 V67Z',CY)+c(50,61,2,CI),
  eyes:l('M40.500 30 h7 M52.500 27.500 l7 2',CI,2.2)+eye(44.5,34.5)+eye(55.5,34),mouth:l('M45.500 44.500 q5 2 9 -3',CI,1.8),
  head:p('M33 32 Q29 9 51 9 Q70 9 67 30 Q63 18 46 20 Q37 22 35 32Z',CI)+l('M44 13.500 Q52 11 59 15',CW,1.4),
  prop:`<g transform="rotate(-5 76 74)"><rect x="62" y="66" width="28" height="15" rx="1.5" fill="${CW}"/><text x="76" y="77.500" font-size="10" font-weight="800" text-anchor="middle" fill="${CI}" font-family="Manrope,Arial,sans-serif">${lang.now === "ru" ? "МОЁ" : "MINE"}</text></g>`}),
 'Комиссар':()=>cFig({sw:'oklch(.3 .03 40)',sk:T3,pat:p('M24 62 L33 58 L62 101 H48Z','oklch(.55 .1 55)'),noarm:true,
  eyes:l('M40 30.500 L50 33 L60 30.500',CI,3.4)+eye(44.5,36)+eye(55.5,36),mouth:l('M45.500 45 h9',CI,2),
  head:p('M32 26 Q32 7 52 7 Q69 7 69 21 L80 25 L69 28.500 H32Z',CI),
  prop:p('M62 78 L88 62 V98Z','oklch(.66 .17 30)',`stroke="${CI}" stroke-width="2"`)+`<ellipse cx="88" cy="80" rx="5" ry="18" fill="${CW}" stroke="${CI}" stroke-width="2"/>`+`<rect x="55" y="75" width="9" height="11" rx="1" fill="${CY}"/>`+l('M94 68 L98 65 M95 80 H99 M94 92 L98 95',CW,2.2)+c(60,90,6.500,T3)}),
  "Зоозащитник": () => cFig({ sw: "oklch(.6 .12 145)", sk: T2, pat: c(32, 74, 4.5, CW) + c(25.5, 68, 2.2, CW) + c(30, 65.5, 2.2, CW) + c(35, 66, 2.2, CW) + c(39, 69, 2.2, CW),
    head: p("M34 32 Q32 13 50 13 Q68 13 66 32 Q58 22 34 32Z", "oklch(.55 .13 45)") + c(37, 12, 6.5, "oklch(.55 .13 45)") + c(63, 12, 6.5, "oklch(.55 .13 45)") + c(56, 24, 2.6, CY),
    prop: p("M62 60 L64 46 L73 53 H85 L94 46 L96 60 Q96 77 79 77 Q62 77 62 60Z", "oklch(.68 .02 260)") + p("M63 60 Q71 53 78 61 Q74 69 66 67Z M95 60 Q87 53 80 61 Q84 69 92 67Z", CI) + c(72, 62, 2.2, CW) + c(86, 62, 2.2, CW) + c(79, 69, 2.3, CI) + l("M66 88 q13 6 26 0", "oklch(.68 .02 260)", 6) + l("M74 90 v2 M82 90 v2", CI, 5) }),
  "Скрепный консерватор": () => cFig({ sw: CW, sk: T1, pat: p("M44 57 H56 V88 H44Z", "oklch(.55 .19 25)") + l("M47 63 l6 5 M53 63 l-6 5 M47 72 l6 5 M53 72 l-6 5", CW, 1.4),
    eyes: l("M39.500 29.500 h8 M52.500 29.500 h8", "oklch(.42 .07 50)", 3) + eye(44.5,34.5) + eye(55.5,34.5), mouth: " ",
    head: p("M34 36 Q34 66 50 68 Q66 66 66 36 Q60 42 50 41 Q40 42 34 36Z", "oklch(.42 .07 50)") + l("M46 47 h8", T3, 1.8) + p("M33 31 Q31 11 50 11 Q69 11 67 31 Q64 20 44 19 Q36 21 33 31Z", "oklch(.42 .07 50)"),
    prop: l("M74 88 V60 Q74 53 81 53 Q88 53 88 60 V84 Q88 95 79.500 95 M81 88 V63", "oklch(.62 .03 260)", 3.6) }),
  "Феминистка": () => cFig({ sw: "oklch(.52 .16 300)", sk: T4, noarm: true, pat: c(38, 78, 10, "none", `stroke="${CW}" stroke-width="3.5"`) + l("M33 75.500 h10 M33 80.500 h10", CW, 3),
    eyes: l("M40.500 29 L48 31 M59.500 29 L52 31", CI, 2.2) + eye(44.5,35,1.9) + eye(55.5,35,1.9), mouth: l("M45.500 45 q4.500 1.500 9 0", "oklch(.5 .19 18)", 2.4),
    head: p("M32 38 Q26 9 50 9 Q76 8 68 40 L64 36 Q66 24 56 20 Q40 26 36 22 Q34 28 32 38Z", "oklch(.68 .17 345)") + c(34, 45, 3, CY) + c(66, 45, 3, CY),
    prop: p("M99 101 L78 74 L87 69 L104 95Z", "oklch(.52 .16 300)") + l("M83 70 L82 56", T4, 7) + `<rect x="73" y="40" width="18" height="16" rx="5" fill="${T4}"/>` + l("M77.500 41 v7 M82 41 v7 M86.500 41 v7", dk(T4), 1.6) + l("M73 51 h11", dk(T4), 3) }),
  "Вольный казак": () => cFig({ sw: "oklch(.48 .13 25)", sk: T2, pat: p("M46 57 H54 V101 H46Z", CI) + l("M22 70 v9 M28 69 v9 M34 68 v9 M66 68 v9 M72 69 v9 M78 70 v9", CY, 3.4),
    eyes: l("M39.500 29 L48 31.500 M60.500 29 L52 31.500", CI, 2.8) + eye(44.5,35) + eye(55.5,35), mouth: " ",
    head: p("M28 27 Q24 3 50 3 Q76 3 72 27 Q50 20 28 27Z", "oklch(.35 .02 60)") + [31, 38, 45, 52, 59, 66].map((x) => c(x + 1.500, 24, 4.6, "oklch(.35 .02 60)")).join("") + p("M42 5 L50 1 L58 5 L56 13 H44Z", "oklch(.6 .2 25)") + p("M50 41 Q40 39 33 46 Q29 52 31 60 Q36 50 50 47 Q64 50 69 60 Q71 52 67 46 Q60 39 50 41Z", CI),
    prop: l("M88 96 Q98 74 90 50", "oklch(.82 .02 260)", 4) + l("M81 84 L97 89", CY, 4) }),
  "Санинспектор": () => cFig({ sw: CW, sk: T3, pat: l("M50 60 V101", "oklch(.8 .02 260)", 2) + p("M22 72 h12 v4 h-12Z", "oklch(.68 .13 200)"),
    eyes: `<rect x="35" y="27" width="30" height="12" rx="6" fill="oklch(.88 .06 210)" stroke="${CI}" stroke-width="2"/>` + eye(44.5,33.5,1.9) + eye(55.5,33.5,1.9), mouth: " ",
    head: p("M32 24 Q30 5 50 5 Q70 5 68 24Z", "oklch(.75 .1 200)") + `<rect x="31" y="20" width="38" height="5.500" rx="2" fill="oklch(.62 .11 200)"/>` + p("M36 40 Q50 37 64 40 Q65 52 50 53 Q35 52 36 40Z", "oklch(.82 .07 200)") + l("M40 44.500 h20 M41.500 48 h17", "oklch(.62 .11 200)", 1.2),
    prop: `<rect x="70" y="64" width="16" height="21" rx="4" fill="oklch(.68 .13 200)"/>` + p("M74 54 H89 V59 H82 V64 H74Z", CI) + l("M66 54 l-5 -3 M66 57 h-6 M66 60 l-5 3", CW, 2) + l("M78 69 v8 M74 73 h8", CW, 2.600) }),
  "Шовинист": () => cFig({ sw: "oklch(.42 .05 262)", sk: T3, pat: p("M40 57 L50 82 L60 57Z", CW) + p("M47 60 H53 L55 78 L50 84 L45 78Z", "oklch(.55 .19 25)"),
    eyes: l("M40 31 h8 M52.500 26.500 q4 -2 7 1", CI, 2.6) + eye(44.5,34.5) + eye(55.5,34), mouth: l("M45 45 q5 1 9.500 -3.500", CI, 2),
    head: p("M34 34 Q30 14 50 14 Q70 14 66 34 Q63 23 50 23 Q37 23 34 34Z", "oklch(.6 .1 75)") + p("M34 17 L31 4 L41 10 L50 2 L59 10 L69 4 L66 17Z", CW, `stroke="${CI}" stroke-width="1.600"`),
    prop: `<rect x="63" y="63" width="24" height="21" rx="2.500" fill="oklch(.6 .2 25)"/>` + l("M87 68 q7 5 0 11", "oklch(.6 .2 25)", 3.4) + `<text x="75" y="77" font-size="8" font-weight="800" text-anchor="middle" fill="${CW}" font-family="Manrope Variable,Arial,sans-serif">${lang.now === "ru" ? "БОСС" : "BOSS"}</text>` }),
};

export const avatarIds = Object.keys(avatars);
export const avatar = (id: string) => (avatars[id] ?? avatars.mug)();
/** Draws a role, or an empty window for a role that has no picture yet. */
export const roleFigure = (name: string) => roles[name]?.() ?? svg("0 0 100 100", "");

const quips: Record<string, [ru: string, en: string]> = {
  "Зоозащитник": ["Сначала спросим енота", "Let us ask the raccoon first"],
  "Яжемать": ["Я с ребёнком, мне без очереди", "I have a child, let me through"],
  "Хиппи": ["Мир, дружба, никого не казнить", "Peace, love, no executions"],
  "Бабушка у подъезда": ["Я всё видела из окна", "I saw everything from my window"],
  "Либертарианец": ["Не трогайте, оно само", "Leave it alone, it will fix itself"],
  "Вахтёр": ["Пропуск покажите", "Show me your pass"],
  "Комиссар": ["Всем поровну, возражения письменно", "Equal shares, objections in writing"],
  "Скрепный консерватор": ["При деде такого не было", "Grandfather would never allow this"],
  "Феминистка": ["А почему это решал он?", "And why was it his decision?"],
  "Вольный казак": ["Воля моя, шашка дедова", "My freedom, my grandfather's sabre"],
  "Санинспектор": ["Без бахил не входить", "No entry without shoe covers"],
  "Шовинист": ["Я тут главный, мама подтвердит", "I am the boss, ask my mum"],
};
export const quip = (role: string, lang: "ru" | "en") => quips[role]?.[lang === "ru" ? 0 : 1] ?? "";
