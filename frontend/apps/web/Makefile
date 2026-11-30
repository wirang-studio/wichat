.PHONY: dev tunnel tunnel-dev check lint format build docker-build

dev:
	pnpm dev

tunnel:
	pnpm tunnel

tunnel-dev:
	pnpm tunnel:dev

check:
	pnpm check

lint:
	pnpm lint

format:
	pnpm format

build:
	pnpm build

docker-build:
	docker build -f Dockerfile -t wichat/frontend:ci ../../
