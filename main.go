package main

import (
	"bufio"
	"context"
	"fmt"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

// Заполни свои данные
const (
	phone      = "+380929000002"
	apiID      = 11111111
	apiHash    = "dsadsadadsadsa" // твой api_hash
	channelID  = 516560130
	accessHash = 4342343432432432423
)

func mustEnvStr(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("env %s is required", k)
	}
	return v
}
func mustEnvInt(k string) int {
	v := mustEnvStr(k)
	n, err := strconv.Atoi(v)
	if err != nil {
		log.Fatalf("env %s must be int", k)
	}
	return n
}
func mustEnvInt64(k string) int64 {
	v := mustEnvStr(k)
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		log.Fatalf("env %s must be int64", k)
	}
	return n
}

// --- консольная авторизация
type consoleAuth struct {
	phone string
}

func (c consoleAuth) AcceptTermsOfService(ctx context.Context, tos tg.HelpTermsOfService) error {
	//TODO implement me
	panic("implement me")
}

func (c consoleAuth) SignUp(ctx context.Context) (auth.UserInfo, error) {
	//TODO implement me
	panic("implement me")
}

func (c consoleAuth) Phone(ctx context.Context) (string, error) { return c.phone, nil }
func (c consoleAuth) Code(ctx context.Context, _ *tg.AuthSentCode) (string, error) {
	fmt.Print("Введите код из Telegram: ")
	r := bufio.NewReader(os.Stdin)
	code, _ := r.ReadString('\n')
	return strings.TrimSpace(code), nil
}
func (c consoleAuth) Password(ctx context.Context) (string, error) {
	fmt.Print("Введите пароль 2FA (если есть, иначе Enter): ")
	r := bufio.NewReader(os.Stdin)
	pass, _ := r.ReadString('\n')
	return strings.TrimSpace(pass), nil
}

func main() {

	client := telegram.NewClient(apiID, apiHash, telegram.Options{
		SessionStorage: &telegram.FileSessionStorage{Path: "session.json"},
	})

	err := client.Run(context.Background(), func(ctx context.Context) error {
		// Авторизация
		if err := client.Auth().IfNecessary(ctx, auth.NewFlow(consoleAuth{phone: phone}, auth.SendCodeOptions{})); err != nil {
			return fmt.Errorf("auth failed: %w", err)
		}
		api := tg.NewClient(client)

		peer := &tg.InputPeerChannel{ChannelID: channelID, AccessHash: accessHash}

		// Базовый чек доступа и начальная инициализация lastID по последнему сообщению
		lastID := 0
		if hist, err := api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
			Peer:  peer,
			Limit: 1,
		}); err == nil {
			switch m := hist.(type) {
			case *tg.MessagesChannelMessages:
				for _, x := range m.Messages {
					if msg, ok := x.(*tg.Message); ok && msg.ID > lastID {
						lastID = msg.ID
					}
				}
			}
		} else {
			return fmt.Errorf("history check failed: %w", err)
		}

		log.Printf("Подключено. Стартовый lastID=%d. Жду новые сообщения…\n", lastID)

		ticker := time.NewTicker(1500 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-ticker.C:
				// Берём последние N сообщений и печатаем те, у которых ID > lastID
				h, err := api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
					Peer:  peer,
					Limit: 50,
				})
				if err != nil {
					log.Printf("getHistory error: %v\n", err)
					continue
				}
				var maxID = lastID
				switch mm := h.(type) {
				case *tg.MessagesChannelMessages:
					for i := len(mm.Messages) - 1; i >= 0; i-- { // от старых к новым
						if msg, ok := mm.Messages[i].(*tg.Message); ok {
							if msg.ID > lastID {
								printMsg("NEW", msg)
								if msg.ID > maxID {
									maxID = msg.ID
								}
							}
						}
					}
				case *tg.MessagesMessages:
					for i := len(mm.Messages) - 1; i >= 0; i-- {
						if msg, ok := mm.Messages[i].(*tg.Message); ok {
							if msg.ID > lastID {
								printMsg("NEW", msg)
								if msg.ID > maxID {
									maxID = msg.ID
								}
							}
						}
					}
				}
				lastID = maxID
			}
		}
	})
	if err != nil {
		log.Fatal(err)
	}
}

func printMsg(kind string, m *tg.Message) {
	ts := time.Unix(int64(m.Date), 0).Format("2006-01-02 15:04:05")
	from := "unknown"
	if m.FromID != nil {
		switch f := m.FromID.(type) {
		case *tg.PeerUser:
			from = fmt.Sprintf("user#%d", f.UserID)
		case *tg.PeerChannel:
			from = fmt.Sprintf("channel#%d", f.ChannelID)
		case *tg.PeerChat:
			from = fmt.Sprintf("chat#%d", f.ChatID)
		}
	}
	text := m.Message
	if text == "" && m.Media != nil {
		text = "[media message]"
	}
	log.Printf("[%s] %s id=%d from=%s: %s\n", kind, ts, m.ID, from, text)
}
