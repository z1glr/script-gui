set windows-shell := ["powershell"]

build $GOOS="windows" $GOARCH="amd64": install_frontend
	python generate_licenses.py
	wails3 build .

dev:
	wails3 dev .

[working-directory: 'frontend']
@install_frontend:
	pnpm i 

changelog:
	git cliff --latest
