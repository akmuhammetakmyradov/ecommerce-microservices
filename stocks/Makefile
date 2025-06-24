include makefiles/golang.mk
include makefiles/migration.mk
include makefiles/docker.mk

.PHONY: help

help:
	@echo "📘 Available commands:\n"
	@echo "🔹 Go Commands:"
	@grep -hE '^[a-zA-Z_-]+:.*?## ' makefiles/golang.mk Makefile | grep -E 'build|run|test|clean' | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

	@echo "\n🐳 Docker Commands:"
	@grep -hE '^[a-zA-Z_-]+:.*?## ' makefiles/docker.mk Makefile | grep -E 'docker_|create-network' | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

	@echo "\n🧬 Migration Commands:"
	@grep -hE '^[a-zA-Z_-]+:.*?## ' makefiles/migration.mk Makefile | grep -E 'migrate' | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'
