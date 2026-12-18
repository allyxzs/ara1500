package main

import (
	"strings"
	"testing"
)

func TestOnlineRegretWindow(t *testing.T) {
	r, err := Explain(DemoCase())
	if err != nil {
		t.Fatal(err)
	}
	if !r.WindowOpen || r.DaysLeft != 4 || r.WindowDays != 7 {
		t.Fatalf("unexpected: %+v", r)
	}
	if !strings.Contains(r.Message["pt"], "protocolo") || !strings.Contains(r.Disclaimer, "does not replace a lawyer") {
		t.Fatal("message/disclaimer missing")
	}
}

func TestNonDurableShorterWindow(t *testing.T) {
	r, err := Explain(Case{Situation: "defective_product", DaysSince: 40, Durable: false})
	if err != nil {
		t.Fatal(err)
	}
	if r.WindowDays != 30 || r.WindowOpen {
		t.Fatalf("non-durable should be 30d closed: %+v", r)
	}
	r2, _ := Explain(Case{Situation: "defective_product", DaysSince: 40, Durable: true})
	if r2.WindowDays != 90 || !r2.WindowOpen {
		t.Fatalf("durable should be 90d open: %+v", r2)
	}
}

func TestUnknownSituationRejected(t *testing.T) {
	if _, err := Explain(Case{Situation: "nope"}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := AnalyzeJSON([]byte("{bad")); err == nil {
		t.Fatal("expected JSON error")
	}
}

func TestTrilingualRights(t *testing.T) {
	for sit := range rules {
		r, err := Explain(Case{Situation: sit, DaysSince: 1})
		if err != nil {
			t.Fatal(err)
		}
		for _, lang := range []string{"en", "pt", "es"} {
			if r.Right[lang] == "" || r.NextStep[lang] == "" || r.Message[lang] == "" {
				t.Fatalf("%s missing %s", sit, lang)
			}
		}
	}
	if !strings.Contains(DemoText("pt"), "janela ABERTA") {
		t.Fatal("pt demo text")
	}
}
