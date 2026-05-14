.PHONY: install-hooks
install-hooks: ## Install pre-commit hooks
	@echo "Installing pre-commit hooks..."
	@if ! command -v pre-commit &> /dev/null; then \
		echo "Error: pre-commit not found"; \
		echo ""; \
		echo "Please install pre-commit first:"; \
		echo "  pip install pre-commit"; \
		echo "  # or"; \
		echo "  brew install pre-commit"; \
		echo ""; \
		echo "See: https://pre-commit.com/#install"; \
		exit 1; \
	fi
	pre-commit install
	@echo ""
	@echo "✓ Pre-commit hooks installed successfully!"
	@echo ""
	@echo "Hooks configured in .pre-commit-config.yaml:"
	@grep -E '^\s+- id:' .pre-commit-config.yaml | sed 's/- id:/  -/' || echo "  (see .pre-commit-config.yaml for details)"
	@echo ""
	@echo "The hooks will run automatically on every 'git commit'."

.PHONY: help
help: ## Display this help
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)
