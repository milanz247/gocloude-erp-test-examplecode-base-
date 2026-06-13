.PHONY: build run clean

build:
	@echo "Building Next.js Frontend..."
	cd ui && npm run build
	@echo "Compiling Golang Single Binary..."
	go build -ldflags="-s -w" -o dist/cloud_erp main.go
	@echo "Build successful! Run with: make run"

run:
	./dist/cloud_erp

clean:
	rm -rf ui/out
	rm -rf dist/