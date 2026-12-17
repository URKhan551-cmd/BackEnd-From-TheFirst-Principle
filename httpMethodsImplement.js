// server.js     file implement semantics methods 
const http = require("node:http")
// users array of objects
const users = [     
  {
    id: "67837",
    name: "umair",
    email: "example@gmail.com",
  }
];

function sendJSON(res, statusCode, data){
  res.writeHead(200, {"Content-Type": "Application/json});

  res.send(JSON.stringify(data));
}

async function readJSON(req){
  let body;

  for await (let chunks of req){
    body += chunks;
    if(Buffer.byteLength(body) > 1024 * 1024){
      throw new Error("Request body is too large);
    }
  }
  return JSON.parse(body);
}

const server = http.createServer(async (req, res) => {
  const url = new URL(req.url, "http://localhost:3000");

  if(url.pathname === "api/vi/users" && req.method === "GET"){
    return sendJSON(res, 200, users);
  }

  if(url.pathname === "api/v1/users" && req.method === "POST"){
    try{
       const input = await readJSON(req);

      if(!input.name || !input.email){
        return sendJSON(res, 400, { error: "Name and Email are required."});
      }

      const user = {
        id: String(Date.now()),
        name: input.name,
        email: input.email,
      }

      users.push(user);

      res.writeHead(201, {
        "Content-Type": "Application/json",
        "Location": `api/v1/users/${user.id}`,
      });

      return res.end(JSON.stringify(users));
    }catch(error) {
      return sendJSON(res, 400, {
        error: error.message,
      })
    }
  }

const match = url.pathname.match(/^\/api\/v1\/users\/([^/]+)$/);
  
  if(match) {
    const id = match[1];
    const index = users.findIndex((user) => user.id === id);

    if(req.method === "GET"){
      if(index === -1){  // no user present the requested id indexed one.
        return sendJSON(res, 403, { 
           error: "User not found" 
             });
      }               
      return sendJSON(res, 200, users[index]);
      }

    
     if(req.method === "PUT" || req.method === "PATCH"){
       if(index === -1){
         return sendJSON(res, 404, {error: "User not found"});
       }
         try{
           const input = await readJSON(req);
           if(req.method === "PUT"){
             if(!input.name || !input.email){
               return sendJSON(res, 400, {error: "User name  and email must be there"});
             }

             users[index] = {
               id,
               name: input.name,
               email: input.email,
             };
             
           } else {
             users[index] = {
               ...users[index],
               ...input,
               id,
             }
           }

        return sendJSON(res, 200, users[index]);           
         }catch(error){
           return sendJSON(res, 400, {error: error.message,});
         }
     } 

    if(req.method === "DELETE"){
      if(index === -1){
        return sendJSON(res, 404, {error: "User not found"});
      }

      users.splice(index, 1);
      res.writeHead(204);
      res.end();
    }
  }

  sendJSON(res, 404, {error: "Route not found"});
  
});

server.listen(8080, () => {
  console.log("server has been listening on 8080");
});
// Important limitations of this teaching implementation:
// - Data disappears when the process restarts.
// - The timestamp-based ID is not a production-grade identifier.
// - PATCH uses a simplified JSON merge-like contract, not a full RFC 7396 implementation.
// - The example doesn't yet implement authentication, authorization or robust schema validation.
// - Error handling and request-body limits will be improved in later modules.
// - Unsupported methods on an existing path should eventually produce 405 Method Not Allowed, rather than falling through to a generic 404.
// We will improve the architecture rather than treat this as finished production code.






function getUser(req, res){
  const user = {
    id: "636353",
    name:"umair",
    email: "hasbab@example.com",
  };

  res.writeHead(200, {"Content-Type": "Application/json});

  res.end(JSON.stringify(user));
}

