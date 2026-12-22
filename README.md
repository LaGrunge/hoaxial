# Hoaxial · Постановы

**[Play now / Играть: hoaxial.duckdns.org](https://hoaxial.duckdns.org)**

![A debate on the TV](docs/img/tv-speech.png)

[English](#english) · [Русский](#русский)

## English

A party game for 3 to 8 friends in one room. Two of you argue about a real moral
dilemma out loud, the rest judge. But everybody has a secret role with its own
interests, so sometimes it pays to lose the debate.

**What you need:** a TV or a laptop everybody can see and a phone for each player.
There is nothing to install and no accounts.

1. Open the site on the TV and press “Open the table on this screen”.
2. Point your phones at the QR code.
3. Press “Start”. There are no rules to learn: the phones guide every step.

![Phones: your secret role, your speech, voting](docs/img/phones.png)

**What happens in a round**

- The TV tells a real case, from a stolen sausage to a rooster in court.
- Everybody secretly plays a card to help a debater or to get in the way.
- Two debaters speak, twice each, and may slip in a fallacy.
- Judges decide who is right and, separately, who spoke better.
- Clues help to find out who is who before the curtains open in the finale.

![The finale: curtains open and roles are revealed](docs/img/tv-finale.png)

## Русский

Игра для компании от 3 до 8 человек в одной комнате. Двое вслух спорят о настоящей
моральной дилемме, остальные судят. Но у каждого есть тайная роль со своими
интересами, поэтому иногда выгодно проиграть спор.

**Что нужно:** телевизор или ноутбук, который видят все, и телефон у каждого.
Ничего скачивать и нигде регистрироваться не надо.

1. Откройте сайт на телевизоре и нажмите «Открыть стол на этом экране».
2. Наведите телефоны на QR-код.
3. Нажмите «Начать партию». Правила учить не надо: телефон подскажет каждый шаг.

Полные правила: [docs/rules.md](docs/rules.md), расчёт баланса:
[docs/balance.md](docs/balance.md), оформление: [DESIGN.md](DESIGN.md).

## Run it yourself / Свой сервер

You need Go and Node.js. / Нужны Go и Node.js.

```sh
cd web && npm ci && npm run build && cd ..
go run ./cmd/hoaxial    # http://127.0.0.1:8080
```

Checks / проверки: `go test ./...`, `python3 balance/check.py`.

Put your own music into the folder `music` next to the server, or point `-music` at another
one: `theme.mp3` plays in the lobby and the finale, the other `.mp3` files take turns by
round. Without the folder a built-in polka plays.

The television can also speak. Record the lines of [voice/LINES.md](voice/LINES.md) and put
them as `.mp3` files with the names from the list into `voice/ru` (another folder: `-voice`).
Record as many as you like: a moment without a file stays silent.

The server is one Go program with the Svelte screens built in. Matches live in
memory: there is no database, and a restart ends them. For a server with its own
domain and HTTPS see [deploy/install.sh](deploy/install.sh).

Свою музыку положите в папку `music` рядом с сервером или укажите другую ключом `-music`:
`theme.mp3` играет в лобби и финале, остальные `.mp3` сменяются по раундам. Без папки играет
встроенная полька.

Телевизор умеет говорить. Запишите реплики из [voice/LINES.md](voice/LINES.md) и положите их
файлами `.mp3` с именами из листа в папку `voice/ru` (другая папка: ключ `-voice`). Можно
записать не всё: момент без файла пройдёт молча.

Сервер — одна программа на Go, экраны на Svelte вшиты в неё. Партии живут в памяти:
базы данных нет, перезапуск их обрывает. Как поставить на свой домен с HTTPS, видно в
[deploy/install.sh](deploy/install.sh).

## License / Лицензия

[MIT](LICENSE)
