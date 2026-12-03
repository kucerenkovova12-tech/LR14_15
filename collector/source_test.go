package main

import (
	"testing"
	"time"
)

const testPath = "/api/wb/reviews"
const testRecords = 3
const testBody = `{"marketplace":"wb","reviews":[
 {"id":"r1","product":" Наушники ","rating":5,"text":" Супер ","date":"2026-01-10"},
 {"id":"r2","product":"Чайник","rating":null,"text":"","date":"2026-01-11"},
 {"id":"r3","product":"Чайник","rating":2,"text":"Сломался","date":"плохая дата"}]}`

func TestParseReviews(t *testing.T) {
	recs, err := parse("src", []byte(testBody), time.Now())
	if err != nil || len(recs) != 3 {
		t.Fatalf("err=%v n=%d", err, len(recs))
	}
	r := recs[0].(Review)
	if r.Marketplace != "wb" || r.Product != "Наушники" || r.Text != "Супер" || r.Rating == nil || *r.Rating != 5 {
		t.Fatalf("%+v", r)
	}
	if recs[1].(Review).Rating != nil {
		t.Fatal("rating null должен остаться nil")
	}
}

func TestParseBad(t *testing.T) {
	if _, err := parse("src", []byte("{"), time.Now()); err == nil {
		t.Fatal("ожидалась ошибка json")
	}
	if _, err := parse("src", []byte(`{"reviews":[]}`), time.Now()); err == nil {
		t.Fatal("ожидалась ошибка: нет marketplace")
	}
}
