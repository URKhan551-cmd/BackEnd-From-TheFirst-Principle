// main.go implementaton of semantics of methods.

package main
import (
  "encoding/json"
  "net/http"
  "io"
  "log"
  "strings"
  "sync"
)

type User struct {
  ID string `json:"id"`
  name string `json:"name"`
  email string `json:"email"`
}

type API struct{
  mu sync.RWMutex
  users map[string]User
}

func sendJSON(w http.ResponseWriter, statusCode int, data any){
  w.Header().Set("Content-Type": "Application/json")
  w.WriteHeader(statusCode)

  if statusCode != http.StatusNoContent {
    _ := json.NewEncode(w).Encode(data)
  }
}

func readJSON(r *http.Request, target any) error{
  defer r.Body.Close()

  decoder := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
  
 return decoder.Decode(target)
}

//server function craeet server
func (api *API) userHandler(w http.ResposneWriter, r *http.Request){
  // handdle through swith statement
  switch r.Method {
    case http.MethodGET:
      api.mu.RLock()
      defer api.mu.RUnlock()
    result := make([]User, 0, len(api.users))

    for _, user := range  api.users {
      result = append(result, user)
    }
    sendJSON(w, http.StatusOK, result)


    case http.MethodPost:
     var input User 
    if err, := readJSON(r, &input); err != nil {
      sendJSON(w, http.StatusBadRequest, map[string]string{
        "error": "invalid req body"
      })
      return
    }

    if input.Name == "" || input.Email == "" {
      sendJSON(w, http.StatusBadRequest, map[string]string{
        "error": "name and email are required"
      })
      return
    }

    input.ID = "123"

    api.mu.Lock()
    api.users[input.ID] = input
    api.mu.Unlock()

    w.Header().Set("Location": "api/v1/users/"+input.ID)
    sendJSON(w, http.StatusCreated, input)


    default: 
    w.Header().Set("Allow", "GET, POST")
    sendJSON(w, http.StatusMethodNotAllowed, map[string]string{
      "error": "req Method not allowed"
    })
    
  }
}


func (api *API) userHandler(w http.ResponseWriter, r *http.Request){
  id := strings.TrimPrefix(r.URL.Path, "/api/v1/users/")

  if id == "" || strings.Contains(id, "/"){
  http.NotFound(w, r)
  return
}

  switch r.Method {
    case http.MethodGet :
    api.mu.RLock()
    user, exists := api.users[id]
    api.mu.RUnlock()

    if !exists {
      http.NotFound(w, r)
      return
    }

    sendJSON(w, http.StatusOK, user)


    case http.MethodPut, http.MethodPatch:
    var input User

    if err := readJSON(r, &input); err != nil {
      sendJSON(w, http.StatusBadRequest, map[string]string{
        "error": "Invalid bad request body"
      })
      return
    }

    api.mu.Lock()
    current, exists := api.users[id]

    if !exists {
      api.mu.Unlock()
      http.NotFound(w, r)
      return
    }

    if r.Method == http.MethodPut {
      if input.Name == "" || input.Email == "" {
        api.mu.Unlock()
        sendJSON(w, http.StatusBadRequest, map[string]string{
          "error": "Complete user representation required"
        })
        return
      }

      current.Name = input.Name
      current.Email = input.Email
    } else {
      if input.Name != "" {
        current.Name = input.Name
      }
      if input.Email != "" {
        current.Email = input.Email
      }
      
    }

    api.users[id] = current
    api.mu.Unlock()
    sendJSON(w, http.StatusOK, current)


    case http.MethodDelete:
    api.mu.Lock()

    _, exists := api.users[id]

    if exists {
      delete(api.users, id)
    }
    
    api.mu.Unlock()

    if !exists {
      http.NotFound(w, r)
      return
    }

    w.WriteHeader(http.StatusNoContent)

    default:
    w.Header().Set("Allow", "GET, PUT, PATCH, DELETE")
    sendJSON(w, http.StatusMethodNotAllowed, map[string]string{
      "error": "Method not allowed"
    })
  }
}


func main(){
  api := &API{
    users: map[string]User{
      "123"{
        ID: "123",
        Name: "umair",
        Email: "example@gmainl.com",
      },
    },
  }

  mux := http.NewServeMux()

  mux.HandleFunc("/api/v1/users", api.usersHandler)
  mux.HandleFunc("api/v1/users/", api.userHandler)

  log.Println("Server listening on: 8080")

  if err := http.ListenAndServe(":8080", mux); err != nil &&
  err != http.ErrServerClosed &&
  err != io.EOF {
    log.Fatal(err)
  }
  
}

// A few deliberate engineering details:
// 1. The mutex protects shared in-memory state because Go's HTTP server can handle requests concurrently.
// 2. RLock() allows multiple readers.
// 3. Lock() protects modifications.
// 4. The JSON decoder reads directly from the request body.
// 5. http.MaxBytesReader places a limit on request-body size.
// 6. The Allow header communicates supported methods after a 405 response.
// This is still an educational implementation. We will improve its validation, identifier generation, routing and error architecture in subsequent work.

// One subtle issue to remember: using ordinary Go structs for PATCH can make omitted fields indistinguishable from zero values. 
// A pointer-based or explicit field-presence representation is needed for a reliable update contract.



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
