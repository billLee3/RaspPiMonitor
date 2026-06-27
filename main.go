package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/billlee3/RaspPiMonitor/internal/database"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"html/template"
	"log"
	"net/http"
	"os"
)

func middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}

type StatRequest struct {
	Category string `json:"category"`
	Value    string `json:"value"`
}

type PageData struct {
	Title string
}

func main() {
	const filepathRoot = "."
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	dbQueries := database.New(db)
	handleStart := func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("templates/index.tmpl")
		if err != nil {
			http.Error(w, "Could not load template", http.StatusInternalServerError)
			return
		}

		data := PageData{
			Title: "Welcome!",
		}

		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, "Error rendering template", http.StatusInternalServerError)
		}
	}
	stats, err := dbQueries.GetAllStats(context.Background())
	if err != nil {
		fmt.Println("Unable to retreive stats table")
	}

	seedData := []string{"cat1", "cat2", "cat3"}
	if len(stats) == 0 {
		for _, v := range seedData {
			_, err := dbQueries.CreateStat(context.Background(), database.CreateStatParams{
				ID:       uuid.New(),
				Category: v,
				Value:    v,
			})
			if err != nil {
				fmt.Println("unable to seed data into stats table.")
			}
		}
	}

	handleStream := func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Stream")
	}

	handleEnd := func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("End Process")
	}

	type Data struct {
		ID       uuid.UUID
		Category string
		Value    string
	}

	handleAllData := func(w http.ResponseWriter, r *http.Request) {
		items, err := dbQueries.GetAllStats(r.Context())
		if err != nil {
			fmt.Println("Can't access the tables")
		}
		itemMap := map[string][]Data{
			"Data": {},
		}
		for _, item := range items {
			fmt.Printf("ID: %v Category: %s Value: %s\n", item.ID, item.Category, item.Value)
			record := Data{ID: item.ID, Category: item.Category, Value: item.Value}
			list := itemMap["Data"]
			list = append(list, record)
			itemMap["Data"] = list
		}
		fmt.Println(itemMap["Data"])
		tmpl := template.Must(template.ParseFiles("templates/alldata.tmpl"))
		tmpl.Execute(w, itemMap)
	}

	handleNewData := func(w http.ResponseWriter, r *http.Request) {
		var reqData StatRequest

		err := json.NewDecoder(r.Body).Decode(&reqData)
		if err != nil {
			http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		}

		stat, err := dbQueries.CreateStat(r.Context(), database.CreateStatParams{
			ID:       uuid.New(),
			Category: reqData.Category,
			Value:    reqData.Value,
		})

		if err != nil {
			http.Error(w, "Unable to create a new stat", http.StatusBadRequest)
		}
		fmt.Printf("Stat created uuid = %v", stat.ID)
	}

	http.HandleFunc("GET /{$}", handleStart)

	http.HandleFunc("GET /stream", handleStream)
	http.HandleFunc("GET /alldata", handleAllData)
	http.HandleFunc("POST /adddata", handleNewData)
	http.HandleFunc("GET /end", handleEnd)

	log.Fatal(http.ListenAndServe(":8000", nil))
}
