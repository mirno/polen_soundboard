# ---- Settings ----
PORT ?= 8080
HTML_FILE := Polen soundboard V2.html

# ---- Local serve targets ----
.PHONY: serve serve-python
serve: ## Serve via Go on $(PORT)
	@PORT=$(PORT) go run cmd/server/main.go

# ---- Deploy to GitHub Pages (gh-pages branch) ----
# Keeps your source filename, but publishes it as index.html for Pages
.PHONY: deploy-ghpages
deploy-ghpages: ## Deploy current directory to gh-pages (copies HTML_FILE to index.html)
	@git rev-parse --is-inside-work-tree >/dev/null 2>&1 || { echo "Not a git repo"; exit 1; }
	@git remote get-url origin >/dev/null 2>&1 || { echo "No 'origin' remote set"; exit 1; }
	rm -rf .gh-pages
	git worktree add -B gh-pages .gh-pages
	# Sync everything except git internals and the worktree dir itself
	rsync -av --delete \
		--exclude '.git' --exclude '.gh-pages' \
		./ .gh-pages/
	# Ensure Pages sees an index.html without renaming your source file in repo
	cp -f "$(HTML_FILE)" ".gh-pages/index.html"
	touch .gh-pages/.nojekyll
	cd .gh-pages && git add . && (git commit -m "Deploy soundboard" || true) && git push -u origin gh-pages
	git worktree remove .gh-pages

# ---- Clean (local) ----
.PHONY: clean
clean:
	rm -rf .gh-pages
