package student


import (
	"database/sql"
	"encoding/json"
	"net/http"
)


type Student struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
    Age   int    `json:"age"`
}

type Handler struct {
    DB *sql.DB
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{
		DB: db,
	}
}


func (h *Handler) CreateStudent(w http.ResponseWriter, r *http.Request) {
	var student Student

	err := json.NewDecoder(r.Body).Decode(&student)

	if(err != nil){
		http.Error(w, "Invalid json body", http.StatusBadRequest)
		return
	}

	if student.Name == "" || student.Email == "" || student.Age <= 0 {
    	http.Error(w, "Name, email and valid age are required", http.StatusBadRequest)
    	return
	}

	result, err := h.DB.ExecContext (
		r.Context(),
		"insert into students (name, email, age) values(?, ?, ?)",
		student.Name,
		student.Email,
		student.Age,
	)

	if err != nil {
		http.Error(w, "Failed to create student", http.StatusInternalServerError)
		return 
	}

	id, err := result.LastInsertId()
	if err != nil {
		http.Error(w, "Failed to get student ID", http.StatusInternalServerError)
		return
	}

	student.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(student)

}