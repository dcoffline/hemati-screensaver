.PHONY: all test build-windows build-linux build-linux-arm64 build-darwin package clean

DIST := dist
WIN_STAGE := $(DIST)/Hemati-Screensaver-Windows
LINUX_AMD64_STAGE := $(DIST)/Hemati-Screensaver-Linux-amd64
LINUX_ARM64_STAGE := $(DIST)/Hemati-Screensaver-Linux-arm64
CHROMEBOOK_STAGE := $(DIST)/Hemati-Screensaver-Chromebook

all: test build-windows build-linux build-linux-arm64 build-darwin

test:
	go test -v ./...

build-windows:
	@mkdir -p $(DIST)
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-H=windowsgui -s -w" -o $(DIST)/Hemati.scr .

build-linux:
	@mkdir -p $(DIST)
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o $(DIST)/hemati-screensaver-linux-amd64 .

build-linux-arm64:
	@mkdir -p $(DIST)
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o $(DIST)/hemati-screensaver-linux-arm64 .

build-darwin:
	@mkdir -p $(DIST)
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o $(DIST)/hemati-screensaver-darwin-arm64 .
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o $(DIST)/hemati-screensaver-darwin-amd64 .

package: build-windows build-linux build-linux-arm64
	@rm -rf $(WIN_STAGE) $(LINUX_AMD64_STAGE) $(LINUX_ARM64_STAGE) $(CHROMEBOOK_STAGE) \
		$(DIST)/Hemati-Screensaver-Windows.zip \
		$(DIST)/Hemati-Screensaver-Linux-amd64.tar.gz \
		$(DIST)/Hemati-Screensaver-Linux-arm64.tar.gz \
		$(DIST)/Hemati-Screensaver-Chromebook.zip
	@# Windows bundle
	@mkdir -p $(WIN_STAGE)
	cp $(DIST)/Hemati.scr $(WIN_STAGE)/
	cp windows/Install-Hemati-Screensaver.bat windows/Install-Hemati-Screensaver.ps1 \
	   windows/Uninstall-Hemati-Screensaver.bat windows/Uninstall-Hemati-Screensaver.ps1 \
	   windows/README.txt $(WIN_STAGE)/
	cd $(DIST) && python3 -c "import pathlib, zipfile; \
		root = pathlib.Path('Hemati-Screensaver-Windows'); \
		zf = zipfile.ZipFile('Hemati-Screensaver-Windows.zip', 'w', zipfile.ZIP_DEFLATED); \
		[zf.write(p, p.as_posix()) for p in sorted(root.rglob('*')) if p.is_file()]; zf.close()"
	@# Linux amd64 bundle
	@mkdir -p $(LINUX_AMD64_STAGE)
	cp $(DIST)/hemati-screensaver-linux-amd64 $(LINUX_AMD64_STAGE)/hemati-screensaver
	cp screensaver.txt linux/install-omarchy.sh $(LINUX_AMD64_STAGE)/
	chmod +x $(LINUX_AMD64_STAGE)/hemati-screensaver $(LINUX_AMD64_STAGE)/install-omarchy.sh
	tar -czf $(DIST)/Hemati-Screensaver-Linux-amd64.tar.gz -C $(DIST) Hemati-Screensaver-Linux-amd64
	@# Linux arm64 bundle (Raspberry Pi & ARM Chromebooks)
	@mkdir -p $(LINUX_ARM64_STAGE)
	cp $(DIST)/hemati-screensaver-linux-arm64 $(LINUX_ARM64_STAGE)/hemati-screensaver
	cp screensaver.txt linux/install-omarchy.sh $(LINUX_ARM64_STAGE)/
	chmod +x $(LINUX_ARM64_STAGE)/hemati-screensaver $(LINUX_ARM64_STAGE)/install-omarchy.sh
	tar -czf $(DIST)/Hemati-Screensaver-Linux-arm64.tar.gz -C $(DIST) Hemati-Screensaver-Linux-arm64
	@# Chromebook bundle (MV3 auto-idle extension + offline PWA)
	@mkdir -p $(CHROMEBOOK_STAGE)/pwa $(CHROMEBOOK_STAGE)/extension
	cp chromebook/README.txt $(CHROMEBOOK_STAGE)/
	cp chromebook/index.html chromebook/app.js chromebook/hemati-engine.js \
	   chromebook/manifest.json chromebook/sw.js chromebook/icon-128.png chromebook/icon-512.png \
	   $(CHROMEBOOK_STAGE)/pwa/
	cp chromebook/extension/* $(CHROMEBOOK_STAGE)/extension/
	cd $(DIST) && python3 -c "import pathlib, zipfile; \
		root = pathlib.Path('Hemati-Screensaver-Chromebook'); \
		zf = zipfile.ZipFile('Hemati-Screensaver-Chromebook.zip', 'w', zipfile.ZIP_DEFLATED); \
		[zf.write(p, p.as_posix()) for p in sorted(root.rglob('*')) if p.is_file()]; zf.close()"

clean:
	rm -rf $(DIST) hemati-screensaver macos/build
