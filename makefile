build:
	@go build -o xnote .

run: build
	@./xnote