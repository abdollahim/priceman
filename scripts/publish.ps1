# scripts/publish.ps1 - run from the project root
param(
    [string]$Tag = ""    # optional: publish one tag only, e.g. v0.15.0
)
$ErrorActionPreference = "Stop"

$remote = git remote get-url origin
$repo = [regex]::Match($remote, "github\.com[:/](.+?)(\.git)?$").Groups[1].Value
$dist = "dist"
New-Item -ItemType Directory -Force -Path $dist | Out-Null

if ($Tag) {
    $tags = @($Tag)
} else {
    $published = gh release list --repo $repo --limit 200 --json tagName --jq '.[].tagName'
    $local = git tag --list "v*"
    $tags = @($local | Where-Object { $published -notcontains $_ })
}

if ($tags.Count -eq 0) { Write-Host "Nothing to publish. All local tags have releases."; exit 0 }
Write-Host "Will publish: $($tags -join ', ')"

$changelog = (git show master:CHANGELOG.md) -join "`n"
$current = git rev-parse --abbrev-ref HEAD

foreach ($tag in $tags) {
    $v = $tag.TrimStart("v")
    Write-Host "=== $tag ==="

    $commit = git rev-parse --short "$tag^{commit}"
    $built  = (git log -1 --format=%cd --date=format-local:"%Y-%m-%dT%H:%M:%SZ" "$tag" 2>$null)
    if (-not $built) { $built = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ") }
    $flags  = "-X main.version=$v -X main.commit=$commit -X main.date=$built"

    $apkName = "pricewatch-android-$v-arm64.apk"
    $apkPath = "$dist\$apkName"
    $desk = 1; $head = 1; $apk = 1
    git checkout -q $tag
    try {
        $env:GOOS = "windows"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "1"
        go build -ldflags "-H=windowsgui -s -w $flags" -o "$dist\pricewatch-desktop-$v.exe" ./cmd/desktop
        $desk = $LASTEXITCODE

        $env:GOOS = "linux"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "0"
        go build -ldflags "-s -w $flags" -o "$dist\pricewatch-headless-$v-linux-amd64" ./cmd/headless
        $head = $LASTEXITCODE

        # Android only exists in tags that contain cmd/android
        $env:GOOS = "windows"; $env:CGO_ENABLED = "1"
        if (Test-Path cmd/android) {
            Push-Location cmd/android
            fyne package -os android/arm64 --release -app-id com.pricewatch.android -name Pricewatch `
                -app-version $v -icon ../desktop/icon.png
            $apk = $LASTEXITCODE
            Pop-Location
            if ($apk -eq 0) { Move-Item -Force cmd/android/Pricewatch.apk $apkPath }
        }
    } finally {
        $env:GOOS = "windows"; $env:CGO_ENABLED = "1"
        git checkout -q $current
    }

    $notesFile = "$dist\notes-$v.md"
    $m = [regex]::Match($changelog, "(?s)## \[$([regex]::Escape($v))\].*?(?=\r?\n## \[|\z)")
    if ($m.Success) { $m.Value | Out-File -Encoding utf8 $notesFile } else { "Release $tag" | Out-File -Encoding utf8 $notesFile }

    if ($desk -eq 0 -and $head -eq 0) {
        $assets = @("$dist\pricewatch-desktop-$v.exe", "$dist\pricewatch-headless-$v-linux-amd64")
        if ($apk -eq 0 -and (Test-Path $apkPath)) { $assets += $apkPath }
        gh release create $tag --repo $repo --title $tag --notes-file $notesFile @assets
    } else {
        Write-Host "build failed for $tag, creating notes-only release"
        gh release create $tag --repo $repo --title $tag --notes-file $notesFile
    }
}