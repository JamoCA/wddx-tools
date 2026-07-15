# build.ps1 - builds wddx.exe, json2wddx.exe and wddxtab.wlx64 into dist/
param(
	[switch]$SkipPlugin,   # skip the DLL if MinGW-w64 is not installed
	[switch]$SkipTests
)
$ErrorActionPreference = "Stop"
New-Item -ItemType Directory -Force dist | Out-Null

# vet/test exclude cmd/wddxtab: its unsafe.Pointer findings are accepted
# Win32 idiom (checked manually), and the package needs cgo, so vet/test
# on it fail outright in a shell without gcc. It has no test files; its
# compile check happens at the exit-code-checked plugin build below.
if (-not $SkipTests) {
	go vet ./internal/... ./cmd/wddx ./cmd/json2wddx
	if ($LASTEXITCODE -ne 0) { throw "go vet failed" }
	go test ./internal/... ./cmd/wddx ./cmd/json2wddx
	if ($LASTEXITCODE -ne 0) { throw "tests failed" }
}

go build -trimpath -ldflags "-s -w" -o dist/wddx.exe ./cmd/wddx
if ($LASTEXITCODE -ne 0) { throw "build failed: wddx.exe" }
go build -trimpath -ldflags "-s -w" -o dist/json2wddx.exe ./cmd/json2wddx
if ($LASTEXITCODE -ne 0) { throw "build failed: json2wddx.exe" }

if (-not $SkipPlugin) {
	if (-not (Get-Command gcc -ErrorAction SilentlyContinue)) {
		Write-Warning "gcc (MinGW-w64) not found - skipping wddxtab.wlx64. Use -SkipPlugin to silence."
	} else {
		$env:CGO_ENABLED = "1"
		go build -trimpath -buildmode=c-shared -ldflags "-s -w" -o dist/wddxtab.wlx64 ./cmd/wddxtab
		if ($LASTEXITCODE -ne 0) { throw "build failed: wddxtab.wlx64" }
		Remove-Item dist/wddxtab.h -ErrorAction SilentlyContinue
	}
}
Get-ChildItem dist
