"""Проверяет, что набор карт симметричен для всех ролей. Запуск: python3 balance/check.py"""
import itertools as it
import json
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


def theses(flip):
    """Шесть основных тезисов: (ценность «за», ценность «против», «за» = за героя?)."""
    ring, out = [c for c in C['cases'] if c['core']], []
    nxt = {}
    for c in ring:
        a, b = c['acquit'][1], c['condemn'][1]
        nxt.setdefault(a, []).append((b, c, True))
        nxt.setdefault(b, []).append((a, c, False))
    v, used = ring[0]['acquit'][1], set()
    if flip:
        v = ring[0]['condemn'][1]
    want = ring[0]
    while len(out) < len(ring):
        b, c, hero = next(x for x in nxt[v] if x[1]['name'] not in used and (out or x[1] is want))
        used.add(c['name'])
        out.append((v, b, hero, c['name']))
        v = b
    return out


# Роли
check('роли: все пары ценностей с разных осей, по одному разу',
      {frozenset(r) for r in ROLES.values()} == {frozenset(p) for p in it.combinations(OPP, 2) if OPP[p[0]] != p[1]}
      and len(ROLES) == 12)

# Тезисы
for c in C['cases']:
    a, b = c['acquit'][1], c['condemn'][1]
    d = Counter(attitude(r, a) - attitude(r, b) for r in ROLES)
    check(f"кейс «{c['name']}»", a != b and OPP[a] != b and all(d[k] == d[-k] for k in d),
          f'выгодно оправдать {sum(n for k, n in d.items() if k > 0)}, осудить {sum(n for k, n in d.items() if k < 0)}, всё равно {d[0]}')
for flip in (False, True):
    t = theses(flip)
    check(f'шесть тезисов, порядок {1 + flip}',
          even(Counter(x[0] for x in t), OPP) and even(Counter(x[1] for x in t), OPP) and sum(x[2] for x in t) == 3,
          ', '.join(f"{x[3]}: «за» {'за героя' if x[2] else 'против героя'}" for x in t))

# Карты
f, m, k = C['facts'], C['modifiers'], C['complications']
check('факты: поровну за героя и против', len(f['за героя']) == len(f['против героя']), {a: len(b) for a, b in f.items()})
check('модификаторы: каждая ценность поровну и в обе стороны',
      even(Counter((v, s) for _, v, s in m), list(it.product(OPP, ('за героя', 'против героя')))))
per = {r: tuple(sum(attitude(r, v) == x for _, v, _ in m) for x in (1, -1, 0)) for r in ROLES}
check('модификаторы: полезных и вредных поровну у каждой роли', all(a == b for a, b, _ in per.values()), set(per.values()))
check('усложнители: запретов и заданий поровну', len(k['запрет']) == len(k['задание']), {a: len(b) for a, b in k.items()})
texts = [*sum(f.values(), []), *(x[0] for x in m), *sum(k.values(), [])]
check('тексты карт не повторяются', len(texts) == len(set(texts)))

check('у каждого кейса есть история и исход', all(c.get('story') and c.get('outcome') for c in C['cases']))
check('несовместимые карты существуют', all(x in texts and all(y in texts for y in ys) for x, ys in C['incompatible']))

# Раздача на шестерых: каждому один раз выгодна своя сторона и один раз чужая
sets = [s for s in it.combinations(ROLES, 6) if even(Counter(v for r in s for v in ROLES[r]), OPP)]


def deal(roles):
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

    return next(filter(None, (grow([], [], theses(f)) for f in (False, True))), None)


good = [s for s in sets if deal(s)]
check('раздача: у каждого один спор выгодно выиграть, один проиграть', len(good) >= 12 and all(any(r in s for s in good) for r in ROLES),
      f'годных наборов ролей {len(good)} из {len(sets)}')
print('     не раздавать вместе:', *('; '.join(s) for s in sets if s not in good), sep='\n       ')
print('     сколько раз роль входит в годные наборы:', dict(Counter(r for s in good for r in s)))

# Сила одного жетона вердикта: четыре судьи голосуют случайно, ничья = 1/2
win = lambda bonus: sum((s + bonus > 12 - s) + .5 * (s + bonus == 12 - s) for v in it.product(range(4), repeat=4) for s in [sum(v)]) / 256
print(f'Справка: лишний жетон в вердикте даёт стороне {win(1):.0%} вместо {win(0):.0%}, два жетона {win(2):.0%}')
sys.exit(bool(failed))
