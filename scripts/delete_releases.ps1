$remote = git remote get-url origin
$repo = [regex]::Match($remote, "github\.com[:/](.+?)(\.git)?$").Groups[1].Value
$releases = gh release list --repo $repo --limit 100 --json tagName --jq '.[].tagName'
foreach ($t in $releases) {
    Write-Host "deleting release $t"
    gh release delete $t --repo $repo --yes
}
gh release list --repo $repo