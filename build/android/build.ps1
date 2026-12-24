param(
    [ValidateSet('arm64', 'amd64')]
    [string]$Architecture = 'arm64'
)

$ErrorActionPreference = 'Stop'
$projectRoot = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
$sdkRoot = if ($env:ANDROID_HOME) { $env:ANDROID_HOME } else { $env:ANDROID_SDK_ROOT }
$localSdk = Join-Path $projectRoot 'bin/android-sdk'
if (-not $sdkRoot -and (Test-Path -LiteralPath $localSdk)) { $sdkRoot = $localSdk }
if (-not $sdkRoot) { throw 'Defina ANDROID_HOME ou ANDROID_SDK_ROOT para o Android SDK.' }
if (-not $env:JAVA_HOME) { $env:JAVA_HOME = [Environment]::GetEnvironmentVariable('JAVA_HOME', 'Machine') }
if (-not $env:JAVA_HOME -and -not (Get-Command java -ErrorAction SilentlyContinue)) {
    throw 'Instale um JDK e configure JAVA_HOME ou inclua java no PATH.'
}
if ($env:JAVA_HOME) { $env:Path = "$(Join-Path $env:JAVA_HOME 'bin');$env:Path" }
$env:ANDROID_HOME = $sdkRoot

$ndkRoot = if ($env:ANDROID_NDK_HOME) { $env:ANDROID_NDK_HOME } else { Join-Path $sdkRoot 'ndk/26.3.11579264' }
$toolchain = Join-Path $ndkRoot 'toolchains/llvm/prebuilt/windows-x86_64/bin'
if ($Architecture -eq 'arm64') {
    $compiler = 'aarch64-linux-android21-clang.cmd'
    $abi = 'arm64-v8a'
} else {
    $compiler = 'x86_64-linux-android21-clang.cmd'
    $abi = 'x86_64'
}
$compilerPath = Join-Path $toolchain $compiler
if (-not (Test-Path -LiteralPath $compilerPath)) { throw "Compilador Android NDK não encontrado: $compilerPath" }

Push-Location $projectRoot
try {
    Push-Location 'frontend'
    try {
        bun run build
        if ($LASTEXITCODE -ne 0) { throw 'Falha ao compilar o frontend.' }
    } finally { Pop-Location }

    $env:GOOS = 'android'
    $env:GOARCH = $Architecture
    $env:CGO_ENABLED = '1'
    $env:CC = $compilerPath
    $libraryDirectory = Join-Path $PSScriptRoot "app/src/main/jniLibs/$abi"
    New-Item -ItemType Directory -Force -Path $libraryDirectory | Out-Null
    go build -buildmode=c-shared -tags android,production -buildvcs=false -o (Join-Path $libraryDirectory 'libwails.so') ./cmd
    if ($LASTEXITCODE -ne 0) { throw 'Falha ao compilar o backend Android.' }

    Push-Location $PSScriptRoot
    try {
        $localGradle = Join-Path $projectRoot 'bin/gradle-dist/gradle-9.2.1/bin/gradle.bat'
        if (Test-Path -LiteralPath $localGradle) {
            & $localGradle assembleDebug
        } else {
            & './gradlew.bat' assembleDebug
        }
        if ($LASTEXITCODE -ne 0) { throw 'Falha ao gerar o APK.' }
    } finally { Pop-Location }
    Write-Host 'APK de teste: build/android/app/build/outputs/apk/debug/app-debug.apk'
} finally { Pop-Location }
