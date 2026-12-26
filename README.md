<p align="center">
  <img src="rankan.png" alt="Ra'Nkan logo" width="260">
</p>

# Ra'Nkan Backend

The API for Ra'Nkan, an online store where many shops sell their products in one place. It handles accounts, shops, categories, products and orders.

Written in Go with Gin and PostgreSQL. SQL queries live in `db/queries` and [sqlc](https://sqlc.dev) turns them into typed Go code.

## What it does

- **Accounts:** register, log in with a password, sign up with Google, update details, change password, close an account
- **Email codes:** sends a 4-digit code by email and keeps it in Redis for 10 minutes
- **Shops and categories:** admins create shops, categories and subcategories
- **Products:** admins add products with images from a file or a link, stored on Cloudinary. Anyone can list and search them
- **Orders:** a signed-in customer places an order and the stock count of each product goes down

## Built with

| Part | Tool |
| --- | --- |
| Language and web framework | Go 1.22, Gin |
| Database | PostgreSQL 15, sqlc, golang-migrate |
| Short-lived codes | Redis 7 |
| Login | JWT, bcrypt, Google sign-in |
| Images | Cloudinary |
| Running and checks | Docker Compose, GitHub Actions |

## Run it on your machine

You need Go 1.22 or newer, Docker, and the [golang-migrate](https://github.com/golang-migrate/migrate) command.

```bash
git clone https://github.com/olartbaraq/Ra-Nkan_Backend.git
cd Ra-Nkan_Backend

# 1. Settings. Open app.env and set SIGNING_KEY to a long random string
cp app.env.example app.env

# 2. Start the two databases and Redis
docker compose up -d postgres postgres-live redis-live

# 3. Create the test database, then the tables in both databases
make db_up
make m_up

# 4. Start the API on http://localhost:8000
go run .
```

Check that it is up:

```bash
curl http://localhost:8000/
```

Cloudinary and Gmail settings can stay empty until you upload an image or send a code.

There are two databases on purpose: `spectrumshelf_db` on port 5432 is for tests, and `ra_nkan_db` on port 5433 is for the running API. The tests delete rows, so they never touch the API's data. `env.env` holds the test settings and `app.env` holds yours.

## Try it

```bash
# Create an account
curl -X POST http://localhost:8000/auth/register \
  -H "Content-Type: application/json" \
  -d '{"firstname":"Ada","lastname":"Obi","email":"ada@example.com","phone":"08012345678","address":"1 Ring Road, Ibadan","password":"Passw0rd!"}'

# Log in. The tokens come back as cookies, saved here in cookies.txt
curl -c cookies.txt -X POST http://localhost:8000/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"ada@example.com","password":"Passw0rd!"}'

# Send the access token to a protected route
TOKEN=$(awk '$6 == "access_token" {print $7}' cookies.txt)
curl http://localhost:8000/users/profile -H "Authorization: Bearer $TOKEN"
```

## Make an admin

Registering always creates a normal account. To make someone an admin, change it in the database, then have them log in again:

```bash
docker exec -it ra_nkan_live psql -U root ra_nkan_db \
  -c "UPDATE users SET is_admin = true WHERE email = 'ada@example.com'"
```

## Routes

"Signed in" means the request needs an `Authorization: Bearer <access token>` header.

| Method | Path | Who can use it |
| --- | --- | --- |
| POST | `/auth/register` | Anyone |
| POST | `/auth/login` | Anyone |
| GET | `/auth/refresh` | Anyone with a refresh cookie |
| GET | `/auth/logout` | Anyone |
| POST | `/oauth/google/create_user` | Anyone with a Google ID token |
| GET | `/users/profile` | Signed in |
| PUT | `/users/update` | Signed in, own account |
| PUT | `/users/update_password` | Signed in, own account |
| DELETE | `/users/deactivate` | Signed in, own account |
| GET | `/users/allUsers` | Admin |
| GET | `/users/get_email` | Anyone |
| GET | `/users/send_code_to_user` | Anyone |
| POST | `/users/verify_code` | Anyone |
| POST | `/shops/create_shops` | Admin |
| POST | `/category/create_category` | Admin |
| PUT | `/category/update_category` | Admin |
| GET | `/category/list_categories` | Admin |
| POST | `/category/search_category` | Admin |
| POST | `/subcategory/create_subcategory` | Admin |
| POST | `/subcategory/search_subcategory` | Admin |
| POST | `/products/create_product_file` | Admin |
| POST | `/products/create_product_url` | Admin |
| GET | `/products/list_products` | Anyone |
| GET | `/products/get_product_by_id` | Anyone |
| GET | `/products/get_products_by_name` | Anyone |
| GET | `/products/get_products_orders` | Anyone |
| POST | `/order/create_order` | Signed in, own account |

## Tests

With the databases from step 2 running and the tables created:

```bash
make test
```

The tests run against a real PostgreSQL database. They cover the queries for users, shops, categories, subcategories and products, plus passwords, tokens, and the register, profile, deactivate, email lookup and sign-in checks over HTTP. GitHub Actions runs them on every pull request to `main`.

## Folders

```
api/            routes and handlers
db/migrations/  database tables
db/queries/     SQL written by hand
db/sqlc/        Go code generated from the SQL
tests/          database, password and token tests
utils/          settings, tokens, passwords, random test data
```

After changing a file in `db/queries`, run `make sqlc`.

## Not done yet

- Orders have no automated tests
- An order does not check that enough stock is left, and stock is lowered outside a database transaction, so a product can be oversold
- Google sign-up saves an empty phone number, and phone numbers must be unique, so only the first new Google account can be created
- Shops can be created but not listed or edited through the API
- Checking an email code does not yet let a signed-out user set a new password
- Email codes have no limit on wrong guesses
- There is no payment step

## License

See [LICENSE](LICENSE).
