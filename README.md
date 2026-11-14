# spendbot

A small Telegram bot for tracking expenses. A learning project in Go.

You send the bot a message like `250 coffee` and it saves it to a SQLite
database. Then you can ask how much you spent today or this month.

## Commands

- `/today` - expenses for today
- `/month` - expenses for this month
- `/last` - last 5 expenses
- `/undo` - delete the last expense

Message format: `amount category note`. Category and note are optional.

```
250 coffee
1200.50 food groceries
```

## How to run

1. Create a bot with [@BotFather](https://t.me/BotFather) and copy the token.
2. Run:

```bash
BOT_TOKEN=your_token go run .
```

The bot creates a file `spendbot.db` in the same folder. You can open it in
[SQLiteStudio](https://sqlitestudio.pl) and look at the `expenses` table.

## What I used

- [telegram-bot-api](https://github.com/go-telegram-bot-api/telegram-bot-api) to talk to Telegram
- [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) for the database
