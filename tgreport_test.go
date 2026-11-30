package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testToken = "1234567890:AAH_test-token-0123456789abcdefghijk"

func TestSendReport(t *testing.T) {
	var gotPath, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	old := tgAPIBase
	tgAPIBase = srv.URL
	defer func() { tgAPIBase, ReportBot, ReportChat = old, "", "" }()
	reportLast = time.Time{}
	setReportBot(testToken, "-5421304930")
	if !reportCanSend() {
		t.Fatal("ключ не принят")
	}
	f := filepath.Join(t.TempDir(), "r.txt")
	os.WriteFile(f, []byte("журнал отчёта"), 0o644)
	no, err := sendReport(t.Context(), f)
	if err != nil || len(no) != 5 {
		t.Fatal(no, err)
	}
	if gotPath != "/bot"+testToken+"/sendDocument" {
		t.Fatal(gotPath)
	}
	for _, want := range []string{"-5421304930", "Отчёт №" + no, "журнал отчёта", "report-" + no + ".txt"} {
		if !strings.Contains(gotBody, want) {
			t.Errorf("в запросе нет %q", want)
		}
	}
	if _, err := sendReport(t.Context(), f); err == nil {
		t.Fatal("второй отчёт подряд должен быть отложен")
	}
}

func TestSendReportErrorHidesToken(t *testing.T) {
	defer func() { ReportBot, ReportChat = "", "" }()
	old := tgAPIBase
	tgAPIBase = "http://127.0.0.1:1" // никто не слушает
	defer func() { tgAPIBase = old }()
	reportLast = time.Time{}
	setReportBot(testToken, "-5421304930")
	f := filepath.Join(t.TempDir(), "r.txt")
	os.WriteFile(f, []byte("x"), 0o644)
	_, err := sendReport(t.Context(), f)
	if err == nil || strings.Contains(err.Error(), "AAH_test") {
		t.Fatal(err)
	}
	if m := mask("url /bot" + testToken + "/x"); strings.Contains(m, "AAH_test") {
		t.Fatal("ключ не вырезается из журнала:", m)
	}
}

func TestSetReportBotRejectsJunk(t *testing.T) {
	defer func() { ReportBot, ReportChat = "", "" }()
	setReportBot("не ключ", "-5421304930")
	setReportBot(testToken, "abc")
	if reportCanSend() {
		t.Fatal("мусор принят")
	}
}

// links.json из репозитория должен читаться и давать рабочую настройку бота.
func TestRepoLinksJSON(t *testing.T) {
	defer func() { ReportBot, ReportChat = "", "" }()
	data, err := os.ReadFile("links.json")
	if err != nil {
		t.Fatal(err)
	}
	applyLinks(data)
	if !reportCanSend() {
		t.Fatal("в links.json не найден правильный ключ бота или номер группы")
	}
}
