const express = require("express");

const app = express();
const port = process.env.PORT;

app.get("/api/hello", (req, res) => res.json({ message: "hello from the server" }));

app.listen(port, () => console.log(`api listening on ${port}`));
