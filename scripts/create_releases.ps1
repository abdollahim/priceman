$remote = git remote get-url origin
$repo = [regex]::Match($remote, "github\.com[:/](.+?)(\.git)?$").Groups[1].Value
New-Item -ItemType Directory -Force dist | Out-Null
$changelog = (git show master:CHANGELOG.md) -join "`n"

# Sort tags by version, oldest first
$tags = git tag --list "v*" | Sort-Object { [version]($_.TrimStart("v")) }
Write-Host "Tags: $($tags -join ', ')"

foreach ($tag in $tags) {
    $v = $tag.TrimStart("v")
    Write-Host "=== $tag ==="

    $notesFile = "dist\notes-$v.md"
    $m = [regex]::Match($changelog, "(?s)## \[$([regex]::Escape($v))\].*?(?=\r?\n## \[|\z)")
    if ($m.Success) { $m.Value | Out-File -Encoding utf8 $notesFile }
    else { "Release $tag" | Out-File -Encoding utf8 $notesFile }

    git checkout -q $tag
    if ($LASTEXITCODE -ne 0) {
        gh release create $tag --repo $repo --title $tag --notes-file $notesFile
        continue
    }

    $env:GOOS = "windows"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "1"
    go build -ldflags "-H=windowsgui -s -w -X main.version=$v" -o "dist\pricewatch-desktop-$v.exe" ./cmd/desktop 2>$null
    $desk = $LASTEXITCODE

    $env:GOOS = "linux"; $env:CGO_ENABLED = "0"
    go build -ldflags "-s -w -X main.version=$v" -o "dist\pricewatch-headless-$v-linux-amd64" ./cmd/headless 2>$null
    $head = $LASTEXITCODE

    $env:GOOS = "windows"; $env:CGO_ENABLED = "1"
    git checkout -q master

    if ($desk -eq 0 -and $head -eq 0) {
        gh release create $tag --repo $repo --title $tag --notes-file $notesFile `
            "dist\pricewatch-desktop-$v.exe" "dist\pricewatch-headless-$v-linux-amd64"
    } else {
        Write-Host "build failed for $tag, notes-only release"
        gh release create $tag --repo $repo --title $tag --notes-file $notesFile
    }
}
git checkout -q master
git status