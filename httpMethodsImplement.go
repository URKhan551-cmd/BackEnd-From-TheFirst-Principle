func getUser(w http.ResponseWriter, r *http.Request){
  user := map[string] string {
    "id": "35653",
    "name": "uamir",
    "email": "dkskhdb@gmail.com",
  }

  w.Header().Set("Content-Type", "Application/json")
  w.WriteHeader(http.StatusOK)

  json.NewEncoder(w).Encode(user)
}

