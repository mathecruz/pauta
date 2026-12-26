.PHONY: dev build run test

DIST := server/internal/webdist/dist

web/node_modules: web/package.json web/package-lock.json
	npm --prefix web install
	@touch $@

# Server on :8790 and Vite on :5174 (opens the browser). Ctrl+C stops both.
dev: web/node_modules
	@trap 'kill 0' INT TERM EXIT; \
	(cd server && go run ./cmd/pauta) & \
	npm --prefix web run dev -- --open & \
	wait

# One binary with the front end inside: bin/pauta.
build: web/node_modules
	npm --prefix web run build
	find $(DIST) -mindepth 1 ! -name .gitkeep -delete
	cp -R web/dist/. $(DIST)/
	cd server && go build -o ../bin/pauta ./cmd/pauta

# Builds, starts the server and opens http://localhost:8790. Ctrl+C stops it.
run: build
	@trap 'kill 0' INT TERM EXIT; \
	./bin/pauta & \
	sleep 1; open http://localhost:8790; \
	wait

test: web/node_modules
	cd server && go test ./...
	npm --prefix web test
