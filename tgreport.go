package main

// Отчёт одной кнопкой: программа шлёт отчёт (пароль вырезан, почта скрыта) в закрытую группу автора
// через Telegram-бота. Ключ бота и номер группы лежат в links.json — их можно сменить без новой версии.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"mime/multipart"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

var (
	ReportBot  string // ключ бота: 123456:AA…
	ReportChat string // номер закрытой группы: -100…

	tgAPIBase = "https://api.telegram.org"

	reBotToken = regexp.MustCompile(`^\d{6,12}:[A-Za-z0-9_-]{30,60}$`)
	reChatID   = regexp.MustCompile(`^-?\d{5,20}$`)

	reportMu   sync.Mutex
	reportLast time.Time
)

// setReportBot принимает ключ и группу только правильного вида; ключ сразу попадает в список «секретов»,
// которые вырезаются из журнала.
func setReportBot(token, chat string) {
	token, chat = strings.TrimSpace(token), strings.TrimSpace(chat)
	if !reBotToken.MatchString(token) || !reChatID.MatchString(chat) {
		return
	}
	if ReportBot != token {
		dropSecret(ReportBot)
		addSecret(token)
	}
	ReportBot, ReportChat = token, chat
}

func reportCanSend() bool { return ReportBot != "" && ReportChat != "" }

// hideToken вырезает ключ бота из текста ошибки (в адресе запроса он есть).
func hideToken(s string) string {
	if ReportBot != "" {
		s = strings.ReplaceAll(s, ReportBot, "•••")
	}
	return s
}

func newReportNo() string {
	return fmt.Sprintf("%05d", 10000+rand.New(rand.NewSource(time.Now().UnixNano())).Intn(90000))
}

// sendReport отправляет файл отчёта в группу. Возвращает номер отчёта.
func sendReport(ctx context.Context, path string) (string, error) {
	if !reportCanSend() {
		return "", errors.New("отправка отчётов пока не настроена")
	}
	reportMu.Lock()
	if time.Since(reportLast) < 20*time.Second {
		reportMu.Unlock()
		return "", errors.New("отчёт только что отправлен — подожди полминуты")
	}
	reportLast = time.Now()
	reportMu.Unlock()

	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	no := newReportNo()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("chat_id", ReportChat)
	_ = mw.WriteField("caption", fmt.Sprintf("Отчёт №%s\nДима Крохобор %s · %s", no, AppVersion, osName()))
	fw, _ := mw.CreateFormFile("document", "report-"+no+".txt")
	_, _ = fw.Write(data)
	_ = mw.Close()

	ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", tgAPIBase+"/bot"+ReportBot+"/sendDocument", &body)
	if err != nil {
		return "", errors.New(hideToken(err.Error()))
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		logf("отчёт №%s: Telegram не отвечает (%s)", no, hideToken(err.Error()))
		return "", errors.New("не получилось связаться с Telegram")
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	var r struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	_ = json.Unmarshal(raw, &r)
	if resp.StatusCode != 200 || !r.OK {
		logf("отчёт №%s: Telegram ответил %d (%s)", no, resp.StatusCode, hideToken(r.Description))
		return "", fmt.Errorf("Telegram не принял отчёт (%d)", resp.StatusCode)
	}
	logf("отчёт №%s отправлен автору", no)
	return no, nil
}
