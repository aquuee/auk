package main

import (
	"fmt"
	"html/template"
	"net/http"
	"sort"
	"strconv"
)

type Bid struct {
	Name  string
	Price int
}

type Lot struct {
	Title    string
	Slots    int
	MinPrice int
	Bids     []Bid
}

type PageData struct {
	Lots     []Lot
	Finished bool
	Message  string
}

var lots = []Lot{
	{Title: "iPhone", Slots: 2, MinPrice: 500},
}
var finished = false
var message = ""

const htmlPage = `
<!DOCTYPE html>
<html lang="ru">
<head>
	<meta charset="UTF-8">
	<title>Аукцион слотов</title>
	<link rel="stylesheet" href="/static/style.css">
</head>
<body>
	<h1>Аукцион слотов</h1>

	{{if .Message}}
		<div class="msg">{{.Message}}</div>
	{{end}}

	{{if .Finished}}
		<h2>ИТОГИ АУКЦИОНА</h2>
		{{range .Lots}}
			<div class="card">
				<h3>Лот: {{.Title}}</h3>
				{{if .Bids}}
					<ul>
					{{range $i, $b := .Bids}}
						<li>Слот {{add $i 1}}: <b>{{$b.Name}}</b> забирает за <b>{{$b.Price}} руб.</b></li>
					{{end}}
					</ul>
				{{else}}
					<p>Ставок не было сделано</p>
				{{end}}
			</div>
		{{end}}
		<form action="/reset" method="POST">
			<button type="submit">Начать заново</button>
		</form>
	{{else}}
		<div class="card">
			<h3>Добавить новый лот</h3>
			<form action="/add" method="POST">
				<input type="text" name="title" placeholder="Название лота" required>
				<input type="number" name="slots" placeholder="Количество слотов" min="1" required>
				<input type="number" name="minPrice" placeholder="Начальная цена" min="1" required>
				<button type="submit">Добавить лот</button>
			</form>
		</div>

		<h2>Текущие лоты</h2>
		{{if .Lots}}
			{{range $index, $lot := .Lots}}
				<div class="card">
					<div class="lot-header">
						<h3>{{$lot.Title}} (Слотов: {{$lot.Slots}}, Начальная цена: {{$lot.MinPrice}} руб.)</h3>
						<form action="/delete" method="POST" class="delete-form">
							<input type="hidden" name="index" value="{{$index}}">
							<button type="submit" class="danger">Удалить лот</button>
						</form>
					</div>

					{{if $lot.Bids}}
						<p><b>Лидеры:</b></p>
						<ol>
						{{range $lot.Bids}}
							<li>{{.Name}} — {{.Price}} руб.</li>
						{{end}}
						</ol>
					{{else}}
						<p>Ставок пока нет.</p>
					{{end}}

					<form action="/bid" method="POST">
						<input type="hidden" name="index" value="{{$index}}">
						<input type="text" name="name" placeholder="Ваше имя" required>
						<input type="number" name="price" placeholder="Ваша ставка" min="{{$lot.MinPrice}}" required>
						<button type="submit">Сделать ставку</button>
					</form>
				</div>
			{{end}}
		{{else}}
			<p>Лотов пока нет.</p>
		{{end}}

		<form action="/finish" method="POST">
			<button type="submit" class="finish">Подвести итоги</button>
		</form>
	{{end}}
</body>
</html>
`

func main() {
	tmpl := template.Must(template.New("index").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
	}).Parse(htmlPage))

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		data := PageData{
			Lots:     lots,
			Finished: finished,
			Message:  message,
		}
		message = ""
		tmpl.Execute(w, data)
	})

	http.HandleFunc("/add", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			title := r.FormValue("title")
			slots, _ := strconv.Atoi(r.FormValue("slots"))
			minPrice, _ := strconv.Atoi(r.FormValue("minPrice"))

			lots = append(lots, Lot{
				Title:    title,
				Slots:    slots,
				MinPrice: minPrice,
			})
			message = "Лот добавлен"
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	http.HandleFunc("/delete", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			index, err := strconv.Atoi(r.FormValue("index"))
			if err == nil && index >= 0 && index < len(lots) {
				lots = append(lots[:index], lots[index+1:]...)
				message = "Лот удален"
			}
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	http.HandleFunc("/bid", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			index, err := strconv.Atoi(r.FormValue("index"))
			name := r.FormValue("name")
			price, _ := strconv.Atoi(r.FormValue("price"))

			if err == nil && index >= 0 && index < len(lots) {
				if price < lots[index].MinPrice {
					message = "Ставка меньше начальной цены лота"
				} else {
					lots[index].Bids = append(lots[index].Bids, Bid{Name: name, Price: price})
					sort.Slice(lots[index].Bids, func(i, j int) bool {
						return lots[index].Bids[i].Price > lots[index].Bids[j].Price
					})
					if len(lots[index].Bids) > lots[index].Slots {
						lots[index].Bids = lots[index].Bids[:lots[index].Slots]
					}
					message = "Ставка принята"
				}
			}
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	http.HandleFunc("/finish", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			finished = true
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	http.HandleFunc("/reset", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			finished = false
			lots = []Lot{{Title: "iPhone", Slots: 2, MinPrice: 500}}
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	fmt.Println("Сервер запущен: http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
