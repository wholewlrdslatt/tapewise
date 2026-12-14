BIN := tapewise

.PHONY: build run test clean

build:
	go build -o $(BIN) .

run: build
	./$(BIN)

test:
	go test ./...

clean:
	rm -f $(BIN)
