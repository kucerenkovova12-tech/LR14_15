// mockserver — локальный API отзывов «маркетплейсов» для офлайн-запуска конвейера.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"hash/fnv"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

var products = []string{"Наушники Air", "Чайник Smart", "Рюкзак Urban", "Кроссовки Run", "Пылесос Robo", "Лампа Desk", "Часы Fit", "Термос Steel"}

var praise = []string{"Отличный товар, рекомендую", "Качество на высоте", "Доставили быстро, всё работает", "Хорошая цена и качество"}
var rants = []string{"Сломался через неделю", "Не соответствует описанию", "Брак, возврат", "Ужасное качество"}

func seedFor(name string) int64 {
	h := fnv.New64a()
	fmt.Fprintf(h, "%s|%d", name, time.Now().Unix()/15)
	return int64(h.Sum64())
}

type review struct {
	ID      string `json:"id"`
	Product string `json:"product"`
	Rating  *int   `json:"rating"`
	Text    string `json:"text"`
	Date    string `json:"date"`
}

func reviews(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 || parts[0] != "api" || (parts[1] != "wb" && parts[1] != "ozon") {
		http.NotFound(w, r)
		return
	}
	mp := parts[1]
	rng := rand.New(rand.NewSource(seedFor(mp)))
	now := time.Now().UTC()
	list := make([]review, 0, 40)
	for i := 0; i < 40; i++ {
		id := rng.Intn(150) // повторяющиеся id между опросами -> дубликаты
		irng := rand.New(rand.NewSource(int64(id) * 7919))
		rating := 1 + irng.Intn(5)
		if irng.Intn(3) == 0 {
			rating = 5
		}
		text := praise[irng.Intn(len(praise))]
		if rating <= 2 {
			text = rants[irng.Intn(len(rants))]
		}
		rv := review{
			ID:      fmt.Sprintf("%s-%d", mp, id),
			Product: products[irng.Intn(len(products))],
			Rating:  &rating,
			Text:    text,
			Date:    now.AddDate(0, 0, -irng.Intn(60)).Format("2006-01-02"),
		}
		switch irng.Intn(20) {
		case 0:
			rv.Rating = nil
		case 1:
			bad := 7 // невалидная оценка
			rv.Rating = &bad
		case 2:
			rv.Text = ""
		}
		list = append(list, rv)
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{"marketplace": mp, "reviews": list}); err != nil {
		log.Println("запись ответа:", err)
	}
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8099", "адрес")
	flag.Parse()
	http.HandleFunc("/api/", reviews)
	log.Println("mock-маркетплейсы на", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}
