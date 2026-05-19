
build: 
	go build -o bin/main.exe main.go

# Run the server (no live reload)
run: build
	./bin/main.exe

