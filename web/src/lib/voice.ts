// The voice of the yard: the caretaker comments on the match from the television. It talks
// only about what everybody can see and keeps quiet during the speeches. The lines avoid
// the gender of a player: a name does not tell it.
import type { Result, TableView } from "./game.gen";
import { lang } from "./i18n.svelte";

type Line = [ru: string, en: string];

const verdict: Record<string, Line[]> = {
  unanimous: [
    ["Единогласно. Такого не было с голосования против домофона.", "Unanimous. Last time that happened, we voted against the intercom."],
    ["Судьи заодно. Проверьте, не договорились ли они у лифта.", "All judges agree. Somebody check if they met by the lift."],
    ["Ни одного жетона против. Кот и тот удивился.", "Not one token against. Even the cat is surprised."],
    ["Полное согласие. Запишем в журнал рядом с потопом.", "Full agreement. It goes in the logbook, next to the flood."],
  ],
  close: [
    ["Перевес в один жетон. Кот воздержался, а мог бы всё решить.", "One token decided it. The cat abstained and could have settled it."],
    ["Один жетон! В прошлый раз из-за такого делили лавочку.", "One token! Last time that split the bench in half."],
    ["На волоске. Дворник уже нёс рулетку.", "By a hair. The janitor was already fetching a tape measure."],
    ["Почти поровну. Двор теперь неделю не поздоровается.", "Nearly even. The yard will not say hello for a week."],
  ],
  same: [
    ["Суд решил так же. Двору пора выдавать мантии.", "The court decided the same. Time to give the yard some robes."],
    ["Как в суде, только с семечками.", "Just like in court, but with snacks."],
    ["Двор и суд заодно. Кто у кого списал, выясняем.", "The yard and the court agree. We are finding out who copied."],
    ["Совпало с судом. А говорили, на лавочке ничего не понимают.", "Same as the court. And they say the bench knows nothing."],
  ],
  other: [
    ["Суд решил иначе. Суду виднее, но во двор его не звали.", "The court decided otherwise. It knows better, but nobody invited it here."],
    ["Суд с двором не согласен. Двор готов принять извинения.", "The court disagrees with the yard. The yard accepts apologies."],
    ["В жизни вышло наоборот. Зато у нас с печатью.", "Real life went the other way. But ours has a stamp."],
    ["Суд решил иначе. У судей не было такой лавочки.", "The court saw it differently. Its judges had no bench like ours."],
  ],
  trick: [
    ["Уловка прошла мимо ушей. Уши просьба проверить.", "A fallacy slipped past your ears. Please have them checked."],
    ["Кто-то слукавил, и почти никто не заметил. Двор краснеет.", "Somebody cheated a little, and hardly anyone noticed. The yard blushes."],
    ["Уловка сработала. Даже почтальон поверил.", "The fallacy worked. Even the postman bought it."],
  ],
  caught: [
    ["Уловку раскусили. Во дворе всё слышно.", "The fallacy was spotted. This yard hears everything."],
    ["Не прошло! Бабушки такое ловят на лету.", "Nice try! Grannies catch those in mid-air."],
    ["Уловка поймана и сдана в бюро находок.", "The fallacy was caught and handed in to lost property."],
  ],
  broken: [
    ["Условие сорвано. Управдом всё видел и всё записал.", "The condition was broken. The caretaker saw it and wrote it down."],
    ["Условие было простое. Казалось бы.", "The condition was simple. Or so it seemed."],
    ["Не удержались от нарушения. Жетон ушёл соседу.", "Rules were bent. The token went next door."],
  ],
  loud: [
    ["{0}: спор проигран, зато речь лучшая. Обидно, но красиво.", "{0}: lost the debate with the better speech. It hurts, but in style."],
    ["Лучшая речь и проигранное дело: {0}. Так бывает и с адвокатами.", "The best speech and a lost case: {0}. It happens to lawyers too."],
    ["Заслушались и решили наоборот. {0}, двор извиняется.", "We loved the speech and voted the other way. {0}, the yard is sorry."],
  ],
  plain: [
    ["Решено. Расходимся, но недалеко.", "Settled. Off you go, but not far."],
    ["Печать стоит, обжаловать негде.", "It is stamped, and there is nowhere to appeal."],
    ["Дело закрыто. Кот просит следующее.", "Case closed. The cat asks for the next one."],
    ["Постановили. Лавочка довольна наполовину.", "Resolved. The bench is half happy."],
  ],
};

const late: Line[] = [
  ["Двор стареет.", "The yard is getting old."],
  ["Чайник остыл дважды.", "The kettle has gone cold twice."],
  ["Кот уже проголосовал.", "The cat has already voted."],
  ["Мы никуда не спешим. Почти.", "We are in no hurry. Almost."],
  ["Весь двор ждёт. Кого — написано на экране.", "The whole yard is waiting. The name is on the screen."],
  ["Тук-тук. Остался один телефон.", "Knock, knock. One phone to go."],
  ["Кто-то у нас задумался. Имя — на экране.", "Somebody is deep in thought. The name is on the screen."],
  ["Не торопим. Просто смотрим. Всем двором.", "No rush. We are just looking. The whole yard."],
];
/** Recordings of the lines above, in the same order: the ear and the eye get the same words. */
const lateFiles = ["m-01", "m-02", "m-03", "m-04", "f-01", "f-02", "f-03", "f-04"].map((n) => `wait-last-${n}.mp3`);

const fill = ([ru, en]: Line, args: string[]) =>
  (lang.now === "ru" ? ru : en).replace(/\{(\d)\}/g, (_, i: string) => args[Number(i)] ?? "");

function hash(s: string): number {
  let h = 7;
  for (const c of s) h = (h * 31 + c.codePointAt(0)!) >>> 0;
  return h;
}
/** The same match always hears the same line, and neighbouring rounds hear different ones. */
const pick = (lines: Line[], seed: string, turn: number) => lines[(hash(seed) + turn) % lines.length];

/** What the caretaker says about a verdict: the rarest event wins. */
export function onVerdict(table: TableView, r: Result): string {
  const sum = [0, 1].map((s) => r.votes[s] + r.bonus[s]);
  const loser = 1 - r.winner;
  const cast = r.votes[0] + r.votes[1];
  const events: [string, boolean][] = [
    ["unanimous", cast > 3 && r.votes[loser] === 0],
    ["loud", r.speech[loser] > 2 * r.speech[r.winner]],
    ["trick", r.tricks.some((t) => t.success)],
    ["broken", r.broken.some(Boolean)],
    ["close", cast > 0 && Math.abs(sum[0] - sum[1]) === 1],
    ["caught", r.tricks.some((t) => t.name && !t.success)],
  ];
  // Two events of one round take turns from round to round, so that no topic takes over.
  const now = events.filter(([, on]) => on).map(([code]) => code);
  const code = now.length ? now[table.round % now.length] : "plain";
  return fill(pick(verdict[code], table.players.join() + code, table.round), [table.players[table.debaters[loser]]]);
}

/** The remark about the real decision, or nothing if there was none to compare with. */
export function onCourt(table: TableView, r: Result): string {
  if (r.court == null) return "";
  return fill(pick(verdict[r.court === r.winner ? "same" : "other"], table.players.join(), table.round), []);
}

/** How the yard teases the last one. Where some of the lines are recorded, it takes one of those. */
export function onLate(table: TableView, recorded: string[]): { text: string; file: string } {
  const all = late.map((line, i) => ({ line, file: lateFiles[i] }));
  const heard = all.filter((l) => recorded.includes(l.file));
  const from = heard.length ? heard : all;
  const { line, file } = from[(hash(table.players.join()) + table.round) % from.length];
  return { text: fill(line, []), file };
}

const awards: Record<string, { name: Line; why: Line }> = {
  ownEnemy: { name: ["Сам себе враг", "Own Worst Enemy"], why: ["Блестящая победа в споре во вред своей роли", "Won a debate that hurt their own role"] },
  sweetDefeat: { name: ["Сладкое поражение", "Sweet Defeat"], why: ["Спор проигран, роль в восторге", "Lost the debate, and the role loved it"] },
  postman: { name: ["Почтальон", "The Postman"], why: ["Карт для одного адресата, {1}: {0}", "Cards for one address, {1}: {0}"] },
  ownLawyer: { name: ["Своя рубашка", "Charity Begins at Home"], why: ["Карт на свою сторону: {0}", "Cards played on themselves: {0}"] },
  mask: { name: ["Тёмная лошадка", "Dark Horse"], why: ["Роль не угадал никто, а пытались", "Nobody guessed the role, and they tried"] },
  openBook: { name: ["Открытая книга", "Open Book"], why: ["Роль угадали все, кто пробовал", "Everybody who tried guessed the role"] },
  nose: { name: ["Нюх на враньё", "A Nose for Nonsense"], why: ["Верно названо уловок: {0}", "Fallacies named right: {0}"] },
  fox: { name: ["Лис года", "Fox of the Year"], why: ["Уловок, которых не заметили: {0}", "Fallacies nobody noticed: {0}"] },
  rebel: { name: ["Особое мнение", "Dissenting Opinion"], why: ["Голосов против решения двора: {0}", "Votes against the yard: {0}"] },
  cat: { name: ["Кот", "The Cat"], why: ["Раундов без карты: {0}. Наблюдение с подоконника", "Rounds without a card: {0}. Watched from the windowsill"] },
  falseAlarm: { name: ["Ложная тревога", "False Alarm"], why: ["Уловок, которых не было: {0}", "Fallacies that were not there: {0}"] },
  tongue: { name: ["Язык без костей", "Silver Tongue"], why: ["Жетонов за речи: {0}", "Tokens for speeches: {0}"] },
  absolute: { name: ["Либо так, либо никак", "All or Nothing"], why: ["Голосов 3:0 без полутонов: {0}", "Votes of 3:0, no half-tones: {0}"] },
  diplomat: { name: ["И нашим, и вашим", "Friend of Both Sides"], why: ["Голосов 2:1, чтобы никого не обидеть: {0}", "Votes of 2:1, to hurt nobody: {0}"] },
  snoop: { name: ["Глаз в глазке", "Eye at the Peephole"], why: ["Потрачено улик: {0}", "Clues spent: {0}"] },
  saver: { name: ["На чёрный день", "For a Rainy Day"], why: ["Улик в чулане: {0}", "Clues still in the cupboard: {0}"] },
  soul: { name: ["Душа двора", "Soul of the Yard"], why: ["Без лишних подвигов, зато рядом", "No heroics, but always there"] },
  neighbour: { name: ["Сосед мечты", "Dream Neighbour"], why: ["Не шумит и не подставляет", "Quiet and harmless"] },
  witness: { name: ["Ценный свидетель", "Key Witness"], why: ["Всё видно, ничего не сказано", "Saw everything, said nothing"] },
  bench: { name: ["Хранитель лавочки", "Keeper of the Bench"], why: ["Место нагрето", "The seat is warm"] },
  plaster: { name: ["Опора фасада", "Pillar of the Facade"], why: ["Дом стоит, и на том спасибо", "The house still stands, thank you"] },
  balcony: { name: ["Вид с балкона", "Balcony View"], why: ["Лучшее место в зале", "The best seat in the house"] },
  bulb: { name: ["Свет в окне", "Light in the Window"], why: ["Горит всю партию", "On for the whole match"] },
  doormat: { name: ["Коврик у двери", "Welcome Mat"], why: ["Встречает всех одинаково", "Greets everybody alike"] },
};

/** The joke title of a player and what it is for. */
export function award(table: TableView, p: number): { name: string; why: string } {
  const a = table.final!.awards[p];
  const text = awards[a.code];
  return { name: fill(text.name, []), why: fill(text.why, [String(a.count ?? ""), a.about == null ? "" : table.players[a.about]]) };
}

/** Joke cases for the lobby: phones vote, windows light up, nobody is hurt. */
const warmups: { text: Line; pro: Line; con: Line }[] = [
  { text: ["Кота пустить в подъезд", "Let the cat into the hallway"], pro: ["Кот прошёл. Он и не спрашивал.", "The cat is in. It never asked."], con: ["Коту отказано. Кот не читал.", "The cat is refused. The cat did not read it."] },
  { text: ["Пиццу с ананасом признать едой", "Declare pineapple pizza a food"], pro: ["Признано. Италия вызывает посла.", "Declared. Italy recalls its ambassador."], con: ["Отказано. Ананас подаст апелляцию.", "Refused. The pineapple will appeal."] },
  { text: ["Храпящего соседа выселить на балкон", "Move the snoring neighbour to the balcony"], pro: ["Выселен. Теперь храп слышит весь двор.", "Moved. Now the whole yard hears it."], con: ["Остаётся. Беруши за счёт двора.", "He stays. The yard pays for earplugs."] },
  { text: ["Последний пельмень отдать гостю", "Give the last dumpling to the guest"], pro: ["Отдан. Хозяин плачет, но держится.", "Given. The host weeps bravely."], con: ["Гость уходит голодным, но с уважением.", "The guest leaves hungry, but with respect."] },
  { text: ["Будильник по выходным запретить", "Ban alarm clocks at weekends"], pro: ["Запрещён. Петух ушёл в подполье.", "Banned. The rooster went underground."], con: ["Разрешён. Подъём в семь, сами решили.", "Allowed. Up at seven, your own choice."] },
  { text: ["Голубей переписать поимённо", "Register the pigeons by name"], pro: ["Перепись начата. Двенадцать Геннадиев.", "The census has begun. Twelve are called Kevin."], con: ["Голуби остаются инкогнито.", "The pigeons stay anonymous."] },
];
const tie: Line = ["Поровну. Дело передано коту.", "A tie. The case goes to the cat."];

/** A joke case in the language of the screen. Every room starts from its own one. */
export function warmupOf(code: string, turn: number) {
  const w = warmups[(hash(code) + turn) % warmups.length];
  return { text: fill(w.text, []), ends: [fill(w.pro, []), fill(w.con, [])] };
}
export function onWarmup(w: { ends: string[] }, votes: number[]): string {
  const [pro, con] = [0, 1].map((side) => votes.filter((v) => v === side).length);
  return `${pro}:${con}. ${pro === con ? fill(tie, []) : w.ends[pro > con ? 0 : 1]}`;
}
