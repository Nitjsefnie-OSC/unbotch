# Try unbotch in a minute

Two small projects, each broken on purpose. Clone the repo, go into one and let unbotch
run it.

## A server and a client (`mern/`)

An Express API in `server/` and a Vite app in `client/`. The server's `.env` is missing
(only `.env.example` is there), and nothing is installed yet.

    cd try-it/mern
    unbotch up

unbotch lists what it will run and asks once. Then it offers to create `.env` from
`.env.example`, installs both parts, starts the server, and starts the client only once
the server is up, because `vite.config.js` points at the server's port. Ctrl+C stops
both. Needs Node 20.6 or newer.

## A Python script (`python/`)

`app.py` imports `tomlkit`, which `requirements.txt` lists but nothing installed.

    cd try-it/python
    unbotch app.py

unbotch runs it, shows the line that failed, checks that the package is listed but not
installed, and offers to install `requirements.txt` into a virtual environment
(`.venv`) and run the script again.

To try a busy port, start anything on port 4000 (for example `python3 -m http.server 4000`)
and run `unbotch up` in `mern/` again. It names the program holding the port and asks
before stopping it.
