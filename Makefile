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
