# scripts/publish.ps1 - run from the project root
param(
    [string]$Tag = ""    # optional: build and publish one tag only, e.g. v0.12.1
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
    git checkout -q $tag
    try {
        $env:GOOS = "windows"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "1"
        go build -ldflags "-H=windowsgui -s -w -X main.version=$v" -o "$dist\pricewatch-desktop-$v.exe" ./cmd/desktop
        $desk = $LASTEXITCODE

        $env:GOOS = "linux"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "0"
        go build -ldflags "-s -w -X main.version=$v" -o "$dist\pricewatch-headless-$v-linux-amd64" ./cmd/headless
        $head = $LASTEXITCODE
    } finally {
        $env:GOOS = "windows"; $env:CGO_ENABLED = "1"
        git checkout -q $current
    }

    $notesFile = "$dist\notes-$v.md"
    $m = [regex]::Match($changelog, "(?s)## \[$([regex]::Escape($v))\].*?(?=\r?\n## \[|\z)")
    if ($m.Success) { $m.Value | Out-File -Encoding utf8 $notesFile } else { "Release $tag" | Out-File -Encoding utf8 $notesFile }

    if ($desk -eq 0 -and $head -eq 0) {
        gh release create $tag --repo $repo --title $tag --notes-file $notesFile "$dist\pricewatch-desktop-$v.exe" "$dist\pricewatch-headless-$v-linux-amd64"
    } else {
        Write-Host "build failed for $tag, creating notes-only release"
        gh release create $tag --repo $repo --title $tag --notes-file $notesFile
    }
}