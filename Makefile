.PHONY: all test build-windows build-linux package clean

DIST := dist
WIN_STAGE := $(DIST)/Hemati-Screensaver-Windows
LINUX_STAGE := $(DIST)/Hemati-Screensaver-Linux-amd64

all: test build-windows build-linux

test:
	go test -v ./...

build-windows:
	@mkdir -p $(DIST)
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-H=windowsgui -s -w" -o $(DIST)/Hemati.scr .

build-linux:
	@mkdir -p $(DIST)
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o $(DIST)/hemati-screensaver .

package: build-windows build-linux
	@rm -rf $(WIN_STAGE) $(LINUX_STAGE) $(DIST)/Hemati-Screensaver-Windows.zip $(DIST)/Hemati-Screensaver-Linux-amd64.tar.gz
	@mkdir -p $(WIN_STAGE) $(LINUX_STAGE)
	cp $(DIST)/Hemati.scr $(WIN_STAGE)/
	cp windows/Install-Hemati-Screensaver.bat windows/Install-Hemati-Screensaver.ps1 \
	   windows/Uninstall-Hemati-Screensaver.bat windows/Uninstall-Hemati-Screensaver.ps1 \
	   windows/README.txt $(WIN_STAGE)/
	cd $(DIST) && python3 -c "import pathlib, zipfile; \
		root = pathlib.Path('Hemati-Screensaver-Windows'); \
		zf = zipfile.ZipFile('Hemati-Screensaver-Windows.zip', 'w', zipfile.ZIP_DEFLATED); \
		[zf.write(p, p.as_posix()) for p in sorted(root.iterdir()) if p.is_file()]; zf.close()"
	cp $(DIST)/hemati-screensaver screensaver.txt linux/install-omarchy.sh $(LINUX_STAGE)/
	chmod +x $(LINUX_STAGE)/hemati-screensaver $(LINUX_STAGE)/install-omarchy.sh
	tar -czf $(DIST)/Hemati-Screensaver-Linux-amd64.tar.gz -C $(DIST) Hemati-Screensaver-Linux-amd64

clean:
	rm -rf $(DIST) hemati-screensaver
