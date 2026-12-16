function getUser(req, res){
  const user = {
    id: "636353",
    name:"umair",
    email: "hasbab@example.com",
  };

  res.writeHead(200, {"Content-Type": "Application/json});

  res.end(JSON.stringify(user));
}

