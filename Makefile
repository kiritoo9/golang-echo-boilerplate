APP_NAME=wecomerz-be
ENTRY_POINT=cmd/api/main.go

swag:
	swag init -g ${ENTRY_POINT}

migrate:
	go run cmd/migrate/main.go

seed:
	go run cmd/seed/main.go

run-dev:
	ENV=development go run ${ENTRY_POINT}

run-prod:
	ENV=production go run ${ENTRY_POINT}

build:
	ENV=production go run build -o build/${APP_NAME} ${ENTRY_POINT}