DB_NAME := stocks
DB_PASSWORD := stocks1234
DB_USER := user_stocks
POSTGRESQL_URL := "postgresql://${DB_USER}:${DB_PASSWORD}@localhost:5432/${DB_NAME}?sslmode=disable"
MIGRATE_VERSION := ${v}

.PHONY: migrate migrateup migratedown migratefix

migrate:
	migrate create -ext sql -dir internal/migrations -seq init_${DB_NAME}

migrateup:
	migrate -database ${POSTGRESQL_URL} -path internal/migrations -verbose up ${MIGRATE_VERSION}

migratedown:
	migrate -database ${POSTGRESQL_URL} -path internal/migrations -verbose down ${MIGRATE_VERSION}

migratefix:
	migrate -database ${POSTGRESQL_URL} -path internal/migrations -verbose force ${MIGRATE_VERSION}
