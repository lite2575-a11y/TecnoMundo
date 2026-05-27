package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/gorilla/sessions"
	"golang.org/x/crypto/bcrypt"

	_ "github.com/mattn/go-sqlite3"
)

var tpl *template.Template
var db *sql.DB

// Cambia esta clave por una propia en producción (mínimo 32 bytes)
var store = sessions.NewCookieStore([]byte("super-secret-key-por-favor-cambiar"))

type User struct {
	ID       int
	Username string
	Password string
}

type Item struct {
	ID        int
	Name      string
	Price     float64
	Available bool
	Quantity  int
}

func main() {
	// Templates
	tpl = template.Must(template.ParseGlob("templates/*.html"))

	// Abrir/crear DB
	var err error
	db, err = sql.Open("sqlite3", "./tecnomundo.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Crear tablas si no existen
	if err := createTables(); err != nil {
		log.Fatal(err)
	}

	// Router
	r := mux.NewRouter()
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Rutas públicas
	r.HandleFunc("/", indexHandler).Methods("GET")
	r.HandleFunc("/register", registerGetHandler).Methods("GET")
	r.HandleFunc("/register", registerPostHandler).Methods("POST")
	r.HandleFunc("/login", loginGetHandler).Methods("GET")
	r.HandleFunc("/login", loginPostHandler).Methods("POST")

	// Rutas protegidas
	s := r.PathPrefix("/app").Subrouter()
	s.Use(authMiddleware)
	s.HandleFunc("/dashboard", dashboardHandler).Methods("GET")
	s.HandleFunc("/logout", logoutHandler).Methods("GET")
	s.HandleFunc("/item/add", addItemGetHandler).Methods("GET")
	s.HandleFunc("/item/add", addItemPostHandler).Methods("POST")
	s.HandleFunc("/item/edit/{id}", editItemGetHandler).Methods("GET")
	s.HandleFunc("/item/edit/{id}", editItemPostHandler).Methods("POST")
	s.HandleFunc("/item/delete/{id}", deleteItemHandler).Methods("POST")
	s.HandleFunc("/item/search", searchHandler).Methods("GET")

	// Start server
	fmt.Println("Servidor iniciado en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

func createTables() error {
	userTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL
	);`
	itemTable := `
	CREATE TABLE IF NOT EXISTS items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		price REAL NOT NULL,
		available INTEGER NOT NULL DEFAULT 1,
		quantity INTEGER NOT NULL DEFAULT 0
	);`
	if _, err := db.Exec(userTable); err != nil {
		return err
	}
	if _, err := db.Exec(itemTable); err != nil {
		return err
	}
	return nil
}

// ------------ Handlers públicos ------------

func indexHandler(w http.ResponseWriter, r *http.Request) {
	tpl.ExecuteTemplate(w, "index.html", nil)
}

func registerGetHandler(w http.ResponseWriter, r *http.Request) {
	tpl.ExecuteTemplate(w, "register.html", nil)
}

func registerPostHandler(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")

	if username == "" || password == "" {
		tpl.ExecuteTemplate(w, "register.html", map[string]interface{}{"Error": "Ingrese usuario y contraseña"})
		return
	}

	// verificar si existe
	var exists int
	err := db.QueryRow("SELECT COUNT(1) FROM users WHERE username = ?", username).Scan(&exists)
	if err != nil {
		http.Error(w, "Error en DB", http.StatusInternalServerError)
		return
	}
	if exists > 0 {
		tpl.ExecuteTemplate(w, "register.html", map[string]interface{}{"Message": "YA USTED SE REGISTRO"})
		return
	}

	// hashear password
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Error al hashear", http.StatusInternalServerError)
		return
	}

	_, err = db.Exec("INSERT INTO users(username, password) VALUES(?, ?)", username, string(hash))
	if err != nil {
		http.Error(w, "Error al guardar usuario", http.StatusInternalServerError)
		return
	}

	tpl.ExecuteTemplate(w, "register.html", map[string]interface{}{"Message": "Registro exitoso. Ahora inicie sesión."})
}

func loginGetHandler(w http.ResponseWriter, r *http.Request) {
	tpl.ExecuteTemplate(w, "login.html", nil)
}

func loginPostHandler(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	if username == "" || password == "" {
		tpl.ExecuteTemplate(w, "login.html", map[string]interface{}{"Error": "Ingrese usuario y contraseña"})
		return
	}

	var user User
	err := db.QueryRow("SELECT id, username, password FROM users WHERE username = ?", username).Scan(&user.ID, &user.Username, &user.Password)
	if err == sql.ErrNoRows {
		tpl.ExecuteTemplate(w, "login.html", map[string]interface{}{"Error": "Usuario no registrado"})
		return
	} else if err != nil {
		http.Error(w, "Error DB", http.StatusInternalServerError)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		tpl.ExecuteTemplate(w, "login.html", map[string]interface{}{"Error": "Contraseña incorrecta"})
		return
	}

	// Crear sesión
	session, _ := store.Get(r, "session")
	session.Values["user_id"] = user.ID
	session.Values["username"] = user.Username
	session.Save(r, w)

	http.Redirect(w, r, "/app/dashboard", http.StatusSeeOther)
}

// ------------ Middleware ------------

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, _ := store.Get(r, "session")
		_, ok := session.Values["user_id"]
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ------------ Handlers protegidos (CRUD) ------------

func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, price, available, quantity FROM items ORDER BY id DESC")
	if err != nil {
		http.Error(w, "Error DB", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	items := []Item{}
	for rows.Next() {
		var it Item
		var availInt int
		if err := rows.Scan(&it.ID, &it.Name, &it.Price, &availInt, &it.Quantity); err != nil {
			http.Error(w, "Error al leer items", http.StatusInternalServerError)
			return
		}
		it.Available = availInt == 1
		items = append(items, it)
	}

	session, _ := store.Get(r, "session")
	username := session.Values["username"]

	data := map[string]interface{}{
		"Username": username,
		"Items":    items,
	}
	tpl.ExecuteTemplate(w, "dashboard.html", data)
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	session, _ := store.Get(r, "session")
	session.Options.MaxAge = -1
	session.Save(r, w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func addItemGetHandler(w http.ResponseWriter, r *http.Request) {
	tpl.ExecuteTemplate(w, "add_edit_item.html", nil)
}

func addItemPostHandler(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.FormValue("name"))
	priceStr := r.FormValue("price")
	avail := r.FormValue("available") == "on"
	qtyStr := r.FormValue("quantity")

	if name == "" || priceStr == "" {
		tpl.ExecuteTemplate(w, "add_edit_item.html", map[string]interface{}{"Error": "Nombre y precio obligatorios"})
		return
	}
	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil {
		tpl.ExecuteTemplate(w, "add_edit_item.html", map[string]interface{}{"Error": "Precio inválido"})
		return
	}
	qty, _ := strconv.Atoi(qtyStr)

	availInt := 0
	if avail {
		availInt = 1
	}
	_, err = db.Exec("INSERT INTO items(name, price, available, quantity) VALUES(?,?,?,?)", name, price, availInt, qty)
	if err != nil {
		http.Error(w, "Error al guardar item", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/app/dashboard", http.StatusSeeOther)
}

func editItemGetHandler(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, _ := strconv.Atoi(idStr)

	// Buscar producto por ID
	var it Item
	var availInt int
	err := db.QueryRow("SELECT id, name, price, available, quantity FROM items WHERE id = ?", id).
		Scan(&it.ID, &it.Name, &it.Price, &availInt, &it.Quantity)
	if err != nil {
		http.Error(w, "Item no encontrado", http.StatusNotFound)
		return
	}
	it.Available = availInt == 1

	// Traer todos los productos
	rows, err := db.Query("SELECT id, name, price, available, quantity FROM items ORDER BY id DESC")
	if err != nil {
		http.Error(w, "Error DB", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	items := []Item{}
	for rows.Next() {
		var item Item
		var availInt int
		if err := rows.Scan(&item.ID, &item.Name, &item.Price, &availInt, &item.Quantity); err != nil {
			http.Error(w, "Error al leer items", http.StatusInternalServerError)
			return
		}
		item.Available = availInt == 1
		items = append(items, item)
	}

	// Usuario de sesión
	session, _ := store.Get(r, "session")
	username := session.Values["username"]

	// Construir datos para el template
	data := map[string]interface{}{
		"ID":        it.ID,
		"Name":      it.Name,
		"Price":     it.Price,
		"Quantity":  it.Quantity,
		"Available": it.Available,
		"Items":     items,
		"Query":     "",
		"Username":  username,
	}

	tpl.ExecuteTemplate(w, "add_edit_item.html", data)
}

func editItemPostHandler(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, _ := strconv.Atoi(idStr)
	name := strings.TrimSpace(r.FormValue("name"))
	priceStr := r.FormValue("price")
	avail := r.FormValue("available") == "on"
	qtyStr := r.FormValue("quantity")

	if name == "" || priceStr == "" {
		tpl.ExecuteTemplate(w, "add_edit_item.html", map[string]interface{}{"Error": "Nombre y precio obligatorios"})
		return
	}
	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil {
		tpl.ExecuteTemplate(w, "add_edit_item.html", map[string]interface{}{"Error": "Precio inválido"})
		return
	}
	qty, _ := strconv.Atoi(qtyStr)
	availInt := 0
	if avail {
		availInt = 1
	}

	_, err = db.Exec("UPDATE items SET name=?, price=?, available=?, quantity=? WHERE id=?", name, price, availInt, qty, id)
	if err != nil {
		http.Error(w, "Error al actualizar", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/app/dashboard", http.StatusSeeOther)
}

func deleteItemHandler(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, _ := strconv.Atoi(idStr)
	_, err := db.Exec("DELETE FROM items WHERE id = ?", id)
	if err != nil {
		http.Error(w, "Error al eliminar", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/app/dashboard", http.StatusSeeOther)
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	rows, err := db.Query("SELECT id, name, price, available, quantity FROM items WHERE name LIKE ? ORDER BY id DESC", "%"+q+"%")
	if err != nil {
		http.Error(w, "Error DB", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	items := []Item{}
	for rows.Next() {
		var it Item
		var availInt int
		if err := rows.Scan(&it.ID, &it.Name, &it.Price, &availInt, &it.Quantity); err != nil {
			http.Error(w, "Error al leer items", http.StatusInternalServerError)
			return
		}
		it.Available = availInt == 1
		items = append(items, it)
	}
	session, _ := store.Get(r, "session")
	username := session.Values["username"]
	data := map[string]interface{}{
		"Username": username,
		"Items":    items,
		"Query":    q,
	}
	tpl.ExecuteTemplate(w, "dashboard.html", data)
}
