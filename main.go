package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type GitHubEvent struct {
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}

type DiscordMessage struct {
	Content string `json:"content"`
}

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Printf(".envファイルの読み込み失敗")
	}
	username := "Soseki-Natsume"

	count, err := fetchTodayCommitCount(username)
	if err != nil {
		fmt.Printf("エラー発生: %v\n", err)
		return
	}

	fmt.Printf("今日のPush回数: %d回\n", count)

	sendToDiscord(count)
	sendToSlack(count)
	sendToLine(count)
}

func fetchTodayCommitCount(username string) (int, error) {
	url := fmt.Sprintf("https://api.github.com/users/%s/events", username)
	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	var events []GitHubEvent
	if err := json.NewDecoder(resp.Body).Decode(&events); err != nil {
		return 0, err
	}

	count := 0
	today := time.Now().Format("2006-01-02")
	for _, event := range events {
		if event.Type == "PushEvent" && event.CreatedAt.Local().Format("2006-01-02") == today {
			count++
		}
	}
	return count, nil
}

func sendToDiscord(count int) {
	webhookURL := os.Getenv("DISCORD_WEBHOOK_URL")

	msg := DiscordMessage{
		Content: fmt.Sprintf("今日のGitHub Push回数は %d 回でした！お疲れ様です！", count),
	}

	payload, _ := json.Marshal(msg)

	resp, err := http.Post(webhookURL, "application/json", bytes.NewBuffer(payload))
	if err != nil {
		fmt.Printf("Discord送信エラー: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		fmt.Println("Discordへの通知に成功しました！")
	} else {
		fmt.Printf("Discordからエラーが返りました: %d\n", resp.StatusCode)
	}
}

func sendToLine(count int) {
	fmt.Println("LINE")
}
