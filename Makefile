BINARY := gclean

.PHONY: build test lint install clean demo

build:
	go build -o $(BINARY) .

test:
	go test ./...

lint:
	go vet ./...

install: build
	install -m 0755 $(BINARY) $(HOME)/.local/bin/$(BINARY)

clean:
	rm -f $(BINARY)
	rm -rf dist

demo: build
	chmod +x demo/setup.sh
	vhs demo/demo.tape
