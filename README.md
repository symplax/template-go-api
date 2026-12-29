# Go API

Sign up, sign in and notes, made with Go's own web server and Postgres.

## Change it

The routes are in `main.go`. Put `a.signedIn(...)` around any route that needs someone signed in. Push, and it is live a few minutes later.

## Run it on your computer

```
DATABASE_URL=postgres://... go run .
```

| Variable | What it is |
|---|---|
| `DATABASE_URL` | Your Postgres database. The tables are made on the first start |

Passwords are stored as bcrypt hashes. Sign-in stops for 15 minutes after 10 wrong tries for one email or 50 tries from one address; change it in `main.go`. There is no default password or key in this code. The `Dockerfile` makes an image of about 25 MB.

## Licence

MIT. Use it for anything.
