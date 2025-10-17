.DEFAULT_GOAL := help

generate: ## Generate files
	go generate ./...

check: ## Run linter
	golangci-lint run -c ci.golangci.yml ./...

check-local: ## Run linter with local config
	golangci-lint run ./...

############################################################################

help:
# Self-Documented Makefile see https://marmelab.com/blog/2016/02/29/auto-documented-makefile.html
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'
	@echo "-----------------------------------------------------"
	@echo "               \  "
	@echo "                \  "
	@echo "                 \   ,_---~~~~~----._  "
	@echo "              _,,_,*^____      _____\`\`*g*\\\"*,  "
	@echo "             / __/ /'     ^.  /      \ ^@q   f  "
	@echo "            [  @f | @))    |  | @))   l  0 _/  "
	@echo "             \`/   \~____ / __ \_____/    \  "
	@echo "              |           _l__l_           I  "
	@echo "              }          [______]           I  "
	@echo "              ]            | | |            |  "
	@echo "              ]             ~ ~             |  "
	@echo "              |                            |  "
	@echo "               |                           |  "

# disallow any parallelism (-j) for Make. This is necessary since some
# commands during the build process create temporary files that collide
# under parallel conditions.
.NOTPARALLEL:

.PHONY: help generate check check-local
