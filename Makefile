.PHONY: build plugins test clean

build:
	go build -o bin/mr .

plugins:
	for f in internal/mrapps/*.go; do go build -buildmode=plugin -o $${f%.go}.so $$f || exit 1; done

test: build plugins
	mkdir -p internal/main && cp pre/pg-*.txt internal/main/
	go test -v ./internal/mr/...

clean:
	rm -rf bin run internal/main internal/mrapps/*.so internal/mr/mr-tmp-*
