"""Проверяет, что набор карт симметричен для всех ролей. Запуск: python3 balance/check.py"""
import itertools as it
import json
import re
import sys
from collections import Counter
from pathlib import Path

C = json.loads(Path(__file__).with_name('cards.json').read_text(encoding='utf-8'))
OPP = {a: b for x, y in C['opposites'] for a, b in ((x, y), (y, x))}
ROLES = C['roles']
failed = 0


def check(name, ok, info=''):
    global failed
    failed += not ok
    print('OK  ' if ok else 'СБОЙ', name, info)


def attitude(role, value):
    """+1 любит, -1 не выносит, 0 всё равно."""
    return (value in ROLES[role]) - (OPP[value] in ROLES[role])


def even(counter, keys):
    return len({counter[k] for k in keys}) == 1


# Кольцо из шести ценностей: соседние не противоположны. Каждая один раз стоит за «за» и один раз за «против».
RINGS = [[(r[i], r[(i + 1) % 6]) for i in range(6)] for r in it.permutations(OPP)
         if r[0] == min(OPP) and all(OPP[r[i]] != r[(i + 1) % 6] for i in range(6))]


# Роли
check('роли: все пары ценностей с разных осей, по одному разу',
      {frozenset(r) for r in ROLES.values()} == {frozenset(p) for p in it.combinations(OPP, 2) if OPP[p[0]] != p[1]}
      and len(ROLES) == 12)

# Тезисы
pairs = Counter()
for c in C['cases']:
    a, b = c['acquit'][1], c['condemn'][1]
    d = Counter(attitude(r, a) - attitude(r, b) for r in ROLES)
    pairs[frozenset((a, b))] += 1
    if not (a != b and OPP[a] != b and all(d[k] == d[-k] for k in d)):
        check(f"дело «{c['name']}»", False, 'выгодно не поровну ролей')
fit = [frozenset(p) for p in it.combinations(OPP, 2) if OPP[p[0]] != p[1]]
check('дела: на каждую пару ценностей поровну', even(pairs, fit), f"{len(C['cases'])} дел, {len(fit)} пар")
sides = {p: {c['acquit'][1] for c in C['cases'] if {c['acquit'][1], c['condemn'][1]} == p} for p in fit}
check('дела: в каждой паре герой бывает на обеих сторонах', all(sides[p] == p for p in fit), [sorted(p) for p in fit if sides[p] != p])
check('дела: названия не повторяются', len({c['name'] for c in C['cases']}) == len(C['cases']))
long = [c['name'] for c in C['cases'] if len(c['story']) > 100 or len(c['outcome']) > 65 or max(len(c['acquit'][0]), len(c['condemn'][0])) > 40]
check('дела: тексты помещаются на экран', not long, long)
long = [c['name'] for c in C['cases'] if not 200 <= len(c['details']) <= 400 or len(c['hooks']) != 2 or not all(20 <= len(h) <= 120 for h in c['hooks'])]
check('дела: у каждого есть подробности и по зацепке для сторон', not long, long)
drawn = {p.stem for p in (Path(__file__).parent.parent / 'web/src/art').glob('*.svg')}
check('дела: у каждого свой рисунок', {c['art'] for c in C['cases']} == drawn and len(drawn) == len(C['cases']))

# Карты
f, m, k = C['facts'], C['modifiers'], C['complications']
check('факты: поровну за героя и против', len(f['за героя']) == len(f['против героя']), {a: len(b) for a, b in f.items()})
check('модификаторы: каждая ценность поровну и в обе стороны',
      even(Counter((v, s) for _, v, s in m), list(it.product(OPP, ('за героя', 'против героя')))))
per = {r: tuple(sum(attitude(r, v) == x for _, v, _ in m) for x in (1, -1, 0)) for r in ROLES}
check('модификаторы: полезных и вредных поровну у каждой роли', all(a == b for a, b, _ in per.values()), set(per.values()))
check('усложнители: запретов и заданий поровну', len(k['запрет']) == len(k['задание']), {a: len(b) for a, b in k.items()})
texts = [*sum(f.values(), []), *(x[0] for x in m), *sum(k.values(), [])]
long = [t for t in texts if len(t) > 65]
check('карты: тексты помещаются на экран', not long, long)
names = C['names']
check('имена: есть у каждой карты, не повторяются и помещаются', set(names) == set(texts) and len(set(names.values())) == len(names)
      and max(map(len, names.values())) <= 26)
check('дела: указано, как решили в жизни', all(c['court'] in ('acquit', 'condemn', '') for c in C['cases']))
check('тексты карт не повторяются', len(texts) == len(set(texts)))

check('уловки: у каждой есть объяснение и короткий пример', all(0 < len(k.get('text', '')) <= 60 and 0 < len(k.get('example', '')) <= 65 for k in C['tricks'].values()))
check('у каждого дела есть герой, история и исход', all(c.get('hero') and c.get('story') and c.get('outcome') for c in C['cases']))
# Любая карта ложится на любое дело, поэтому обязательный текст не должен нарушать запрет
said = [x[0] for x in m] + [c[k][0] for c in C['cases'] for k in ('acquit', 'condemn')]
banned = [x for x in said if set(re.findall(r'\w+', x.lower())) & {'все', 'всегда', 'никогда', 'справедливо', 'несправедливо', 'считаю', 'думаю'} or '?' in x]
check('тезисы и модификаторы не заставляют нарушить запрет', not banned, banned)

# Перевод: каждый текст карты есть в en.json и помещается на те же места
E = json.loads(Path(__file__).with_name('en.json').read_text(encoding='utf-8'))
need = {*OPP, *ROLES, *texts, *names.values(), *C['tricks'], *(v for k in C['tricks'].values() for v in k.values()),
        *(t for c in C['cases'] for t in (c['hero'], c['story'], c['details'], *c['hooks'], c['outcome'], c['acquit'][0], c['condemn'][0]))}
check('перевод: есть всё и ничего лишнего', need == set(E), sorted(need ^ set(E))[:5])
long = [E.get(t, '') for c in C['cases'] for t, n in ((c['details'], 440), (c['hooks'][0], 132), (c['hooks'][1], 132), (c['story'], 100), (c['outcome'], 65), (c['acquit'][0], 40), (c['condemn'][0], 40)) if len(E.get(t, '')) > n]
check('перевод: тексты помещаются на экран', not long, long)
banned = [E[x] for x in said if x in E and (set(re.findall(r'\w+', E[x].lower())) & {'all', 'always', 'never', 'fair', 'unfair', 'think', 'believe'} or '?' in E[x])]
check('перевод: тезисы и модификаторы не нарушают запрет', not banned, banned)

# Раздача на шестерых: каждому один раз выгодна своя сторона и один раз чужая
sets = [s for s in it.combinations(ROLES, 6) if even(Counter(v for r in s for v in ROLES[r]), OPP)]


def deal(roles, ring):
    """Точный перебор: порядок тезисов и мест или None. Игрок i спорит «за» в раунде i и «против» в раунде i - 1."""
    def grow(seats, order, left):
        i = len(order)
        if i == 6:
            return (seats, order) if wants(seats[0], order[0], order[5]) else None
        for t in left:
            for r in roles:
                if r not in seats and (i == 0 or wants(r, t, order[i - 1])):
                    found = grow(seats + [r], order + [t], [x for x in left if x != t])
                    if found:
                        return found
            if i == 0:
                break  # круг можно начать с любого тезиса

    def wants(r, pro, con):
        own = attitude(r, pro[0]) - attitude(r, pro[1])
        other = attitude(r, con[1]) - attitude(r, con[0])
        return own * other < 0

    return grow([], [], ring)


good = [s for s in sets if any(deal(s, r) for r in RINGS)]
check('раздача: у каждого один спор выгодно выиграть, один проиграть', len(good) >= 12 and all(any(r in s for s in good) for r in ROLES),
      f'годных наборов ролей {len(good)} из {len(sets)}')
print('     сколько раз роль входит в годные наборы:', dict(Counter(r for s in good for r in s)))

# На семерых и восьмерых поровну не делится: каждую ценность любят двое или трое
for n in (7, 8):
    big = [s for s in it.combinations(ROLES, n) if all(2 <= x <= 3 for x in Counter(v for r in s for v in ROLES[r]).values())
           and len({v for r in s for v in ROLES[r]}) == 6]
    part = Counter(r for s in big for r in s)
    check(f'раздача на {n}: наборы есть, все роли входят в них одинаково часто', big and even(part, ROLES), f'{len(big)} наборов')

# Сила одного жетона вердикта: четыре судьи голосуют случайно, ничья = 1/2
win = lambda bonus: sum((s + bonus > 12 - s) + .5 * (s + bonus == 12 - s) for v in it.product(range(4), repeat=4) for s in [sum(v)]) / 256
print(f'Справка: лишний жетон в вердикте даёт стороне {win(1):.0%} вместо {win(0):.0%}, два жетона {win(2):.0%}')

# Голос: имена файлов, по которым телевизор находит реплики
V = json.loads((Path(__file__).parent.parent / 'voice/lines.json').read_text(encoding='utf-8'))
files = [v['file'] for v in V]
check('голос: имена записей верные и не повторяются', len(set(files)) == len(files)
      and all(re.fullmatch(re.escape(v['cue']) + r'-([a-z]+-)?' + v['voice'] + r'-\d\d\.wav', v['file']) for v in V))
shown = (Path(__file__).parent.parent / 'web/src/lib/voice.ts').read_text(encoding='utf-8').replace('\xa0', ' ')
lost = [v['file'] for v in V if v['cue'] in ('wait-last', 'remark') and v['text'].replace('\xa0', ' ') not in shown]
check('голос: реплики с экрана совпадают с листом записи', not lost, lost)
sys.exit(bool(failed))
