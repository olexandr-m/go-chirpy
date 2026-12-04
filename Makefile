run:
	bootdev run
sub:
	yes | bootdev run -s
go:
	go run .
test:
	go test ./...
build:
	go build -o out && ./out
up:
	goose -dir sql/schema postgres 'postgres://olexandr:@localhost:5432/chirpy' up
generate:
	sqlc generate
db-start:
	brew services start postgresql@15
db-stop:
	brew services stop postgresql@15
