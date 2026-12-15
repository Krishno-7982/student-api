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

//post /student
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

//get /student

func (h *Handler) GetStudents(w http.ResponseWriter, r *http.Request) {

    // Execute SELECT query
    rows, err := h.DB.QueryContext(
        r.Context(),
        "SELECT id, name, email, age FROM students",
    )

    if err != nil {
        http.Error(w, "Failed to fetch students", http.StatusInternalServerError)
        return
    }

    defer rows.Close()


    students := []Student{}

    for rows.Next() {

        var s Student

        err := rows.Scan(&s.ID, &s.Name, &s.Email, &s.Age)

        if err != nil {
            http.Error(w, "Failed to read student data", http.StatusInternalServerError)
            return
        }

        
        students = append(students, s)
    }

   
    if err := rows.Err(); err != nil {
        http.Error(w, "Error while reading students", http.StatusInternalServerError)
        return
    }

    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(students)
}
