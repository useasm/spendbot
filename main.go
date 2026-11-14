package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	_ "modernc.org/sqlite"
)

const helpText = `Send me an expense like this:

250 coffee
1200.50 food groceries

Commands:
/today - expenses for today
/month - expenses for this month
/last - last 5 expenses
/undo - delete the last expense`

var db *sql.DB

func main() {
	token := os.Getenv("BOT_TOKEN")
	if token == "" {
		log.Fatal("BOT_TOKEN is empty")
	}

	var err error
	db, err = sql.Open("sqlite", "spendbot.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	err = createTable()
	if err != nil {
		log.Fatal(err)
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("bot started:", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 30
	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil || update.Message.Text == "" {
			continue
		}

		chatID := update.Message.Chat.ID
		answer := ""

		if update.Message.IsCommand() {
			now := time.Now()
			switch update.Message.Command() {
			case "start", "help":
				answer = helpText
			case "today":
				answer = report(chatID, "today", now.Format("2006-01-02"))
			case "month":
				answer = report(chatID, "this month", now.Format("2006-01"))
			case "last":
				answer = lastExpenses(chatID)
			case "undo":
				answer = undo(chatID)
			default:
				answer = "Unknown command. Try /help"
			}
		} else {
			answer = addExpense(chatID, update.Message.Text)
		}

		msg := tgbotapi.NewMessage(chatID, answer)
		_, err := bot.Send(msg)
		if err != nil {
			log.Println("send error:", err)
		}
	}
}

func createTable() error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS expenses (
        id       INTEGER PRIMARY KEY AUTOINCREMENT,
        chat_id  INTEGER,
        amount   REAL,
        category TEXT,
        note     TEXT,
        date     TEXT
    )`)
	return err
}

// addExpense reads a message like "250 coffee some note" and saves it.
func addExpense(chatID int64, text string) string {
	parts := strings.Fields(text)
	if len(parts) == 0 {
		return "Write the amount first, for example: 250 coffee"
	}

	// allow both 249.90 and 249,90
	amountText := strings.Replace(parts[0], ",", ".", 1)
	amount, err := strconv.ParseFloat(amountText, 64)
	if err != nil || !(amount > 0 && amount < 1000000000) {
		return "Write the amount first, for example: 250 coffee"
	}

	category := "other"
	if len(parts) > 1 {
		category = strings.ToLower(parts[1])
	}

	note := ""
	if len(parts) > 2 {
		note = strings.Join(parts[2:], " ")
	}

	date := time.Now().Format("2006-01-02 15:04:05")

	_, err = db.Exec(
		"INSERT INTO expenses (chat_id, amount, category, note, date) VALUES (?, ?, ?, ?, ?)",
		chatID, amount, category, note, date,
	)
	if err != nil {
		log.Println("insert error:", err)
		return "Something went wrong, try again"
	}

	return fmt.Sprintf("Saved: %.2f - %s", amount, category)
}

// report shows how much was spent in each category.
// datePrefix is "2006-01-02" for a day or "2006-01" for a month.
func report(chatID int64, period string, datePrefix string) string {
	rows, err := db.Query(
		`SELECT category, SUM(amount) FROM expenses
         WHERE chat_id = ? AND date LIKE ?
         GROUP BY category
         ORDER BY SUM(amount) DESC`,
		chatID, datePrefix+"%",
	)
	if err != nil {
		log.Println("report error:", err)
		return "Something went wrong, try again"
	}
	defer rows.Close()

	total := 0.0
	lines := ""
	for rows.Next() {
		var category string
		var sum float64
		err := rows.Scan(&category, &sum)
		if err != nil {
			log.Println("scan error:", err)
			continue
		}
		total += sum
		lines += fmt.Sprintf("%s - %.2f\n", category, sum)
	}

	if lines == "" {
		return "No expenses " + period
	}
	return fmt.Sprintf("Spent %s: %.2f\n\n%s", period, total, lines)
}

func lastExpenses(chatID int64) string {
	rows, err := db.Query(
		"SELECT amount, category, note, date FROM expenses WHERE chat_id = ? ORDER BY id DESC LIMIT 5",
		chatID,
	)
	if err != nil {
		log.Println("last error:", err)
		return "Something went wrong, try again"
	}
	defer rows.Close()

	result := ""
	for rows.Next() {
		var amount float64
		var category, note, date string
		err := rows.Scan(&amount, &category, &note, &date)
		if err != nil {
			log.Println("scan error:", err)
			continue
		}
		result += fmt.Sprintf("%s  %.2f - %s %s\n", date, amount, category, note)
	}

	if result == "" {
		return "No expenses yet"
	}
	return "Last expenses:\n\n" + result
}

func undo(chatID int64) string {
	var id int64
	var amount float64
	var category string

	row := db.QueryRow(
		"SELECT id, amount, category FROM expenses WHERE chat_id = ? ORDER BY id DESC LIMIT 1",
		chatID,
	)
	err := row.Scan(&id, &amount, &category)
	if err == sql.ErrNoRows {
		return "Nothing to delete"
	}
	if err != nil {
		log.Println("undo error:", err)
		return "Something went wrong, try again"
	}

	_, err = db.Exec("DELETE FROM expenses WHERE id = ?", id)
	if err != nil {
		log.Println("delete error:", err)
		return "Something went wrong, try again"
	}

	return fmt.Sprintf("Deleted: %.2f - %s", amount, category)
}
