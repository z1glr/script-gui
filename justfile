set windows-shell := ["powershell"]

build: generate_licenses
	wails3 build .

dev: generate_licenses
	wails3 dev .

generate_licenses: install_frontend
	python generate_licenses.py

[working-directory: 'frontend']
@install_frontend:
	pnpm i 

changelog:
	git cliff --latest
