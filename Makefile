.PHONY: all test test-race bench oracle audit clean

all: test

test:
	go test -v ./...

test-race:
	go test -v -race ./...

bench:
	go test -bench=. -benchmem -benchtime=2s ./...

audit:
	go test -v -run=TestAudit ./...

oracle:
	gcc -O2 -Wall -Wextra -std=gnu99 -pthread -Isources/uuidv7 sources/uuidv7/test_oracle_uuidv7.c sources/uuidv7/uuidv7.c -o bin_oracle_uuidv7
	./bin_oracle_uuidv7

clean:
	rm -f bin_oracle_uuidv7
