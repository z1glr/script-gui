set windows-shell := ["powershell"]

build $GOOS="windows" $GOARCH="amd64":
	python generate_licenses.py
	wails3 build .

dev:
	wails3 dev .

changelog:
	git cliff --latest
