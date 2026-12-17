## Use Claude Code，auto generate commit message and push to remote branch
.PHONY: up
up:
	@set -e; \
	if git diff --quiet HEAD && git diff --cached --quiet && [ -z "$$(git ls-files --others --exclude-standard)" ]; then \
		if git diff --quiet HEAD origin/$$(git branch --show-current) 2>/dev/null; then \
			echo "No changes to commit and nothing to push"; \
		else \
			echo "No local changes, pushing unpushed commits..."; \
			git push origin $$(git branch --show-current); \
		fi; \
		exit 0; \
	fi; \
	git add -A; \
	echo "Analyzing changes and generating commit message via AI (model: $(or $(m),haiku))..."; \
	MSG=$$(git diff --cached --stat && echo "---" && git diff --cached | head -2000 | \
		claude -p "Analyze the git diff above and generate a concise commit message (single line, max 72 chars, lowercase, no quotes). Output only the commit message itself, nothing else." \
		--model $(or $(m),haiku)) || { echo "Error: Claude command failed"; exit 1; }; \
	COMMIT_MSG=$$(echo "$$MSG" | tail -1); \
	if [ -z "$$COMMIT_MSG" ]; then \
		echo "Error: Failed to generate commit message"; \
		exit 1; \
	fi; \
	echo "Commit: $$COMMIT_MSG"; \
	git commit -m "$$COMMIT_MSG" && \
	git push origin $$(git branch --show-current)

# Upstream sources used to generate the skill. Override to reuse local checkouts:
#   make skills GF_DOCS_PATH=../gf-site/docs GF_EXAMPLES_PATH=../examples
UPSTREAM_DIR     ?= .upstream
GF_DOCS_PATH     ?= $(UPSTREAM_DIR)/gf-site/docs
GF_EXAMPLES_PATH ?= $(UPSTREAM_DIR)/examples

## Clone or update gogf/gf-site (docs only) and gogf/examples into UPSTREAM_DIR
.PHONY: sources
sources:
	@mkdir -p $(UPSTREAM_DIR)
	@if [ -d $(UPSTREAM_DIR)/gf-site/.git ]; then \
		git -C $(UPSTREAM_DIR)/gf-site pull --ff-only; \
	else \
		git clone --depth 1 --filter=blob:none --sparse https://github.com/gogf/gf-site $(UPSTREAM_DIR)/gf-site && \
		git -C $(UPSTREAM_DIR)/gf-site sparse-checkout set docs/docs docs/quick; \
	fi
	@if [ -d $(UPSTREAM_DIR)/examples/.git ]; then \
		git -C $(UPSTREAM_DIR)/examples pull --ff-only; \
	else \
		git clone --depth 1 https://github.com/gogf/examples $(UPSTREAM_DIR)/examples; \
	fi

## Regenerate skills/goframe-v2 from the upstream sources, then run the checks
.PHONY: skills
skills:
	@go run . -docs $(GF_DOCS_PATH) -examples $(GF_EXAMPLES_PATH)
	@$(MAKE) --no-print-directory test

## Check generator code, SKILL.md front matter, template sync and all relative links
.PHONY: test
test:
	@test -z "$$(gofmt -l main.go skills_test.go internal references examples/examples.go)" || { gofmt -l main.go skills_test.go internal references examples/examples.go; echo "run gofmt -w on the files above"; exit 1; }
	@go vet ./...
	@go test ./...
