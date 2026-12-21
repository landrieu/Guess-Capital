# Guess-Capital

![Image of Game - Menu](https://raw.githubusercontent.com/landrieu/Guess-Capital/master/images/game_2.png)

![Image of Game - Guess](https://raw.githubusercontent.com/landrieu/Guess-Capital/master/images/game_1.png)


## Run the API

The API is one Go program without dependencies. It reads `countries.json` and `flags/` from the current folder.

```bash
GO111MODULE=off go build -o guess-countries . && ./guess-countries
```

It listens on `127.0.0.1:8087` (pass another address as the first argument). Tests: `GO111MODULE=off go test .`

## Country data

The data is saved in the repository, so the game needs no other website. To refresh it, set a newer commit in `tools/update-countries.py` and run it.

- Countries, capitals and flags: [mledoze/countries](https://github.com/mledoze/countries), under the Open Database License (ODbL)
- Population: [World Bank](https://data.worldbank.org/indicator/SP.POP.TOTL)

## Build the game page

```bash
cd views && npm ci && NODE_OPTIONS=--openssl-legacy-provider npm run build
```

The page is built without source maps (`views/.env.production`) and calls the API at `/guess/api`. Copy `views/build/` to `/var/www/guess` on the server.
