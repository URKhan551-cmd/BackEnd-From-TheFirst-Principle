// Go does not require Express or controller class it has standard library provides http.handler and http.HandlerFunc

package controller
import ("encoding/json" "net/http" "strconv" "myapp/services")

type BookController struct {
	Service *services.BookService
}


func (c *BookController) GetBook(w http.ResponseWriter, r *http.Request){
	idString := r.PathValue("id")
	id, err := strconv.Atoi(idString)

	if err != nil || id <= 0 {
		http.Error(w, "Invalid book ID", http.StatusBadRequest,) 
		return 
	}

	book, err := c.Service.GetBookByID(r.Context(), id)

	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError,)
		return
	}


	if book == nil {
		http.Error(w, "Book not found", http.StatusNotFound,)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(book)
}
  
// NODE          Go
// req           *http.Request 
// res            http.ResponseWriter
// req.params.id  r.PathValue("id")
// res..status()  w.WriteHeader()
// res.json()     json.NewEncoder(w).Encode()
// next(error)    Explicit error return/handling



