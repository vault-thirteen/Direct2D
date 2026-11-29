$env:GOPROXY="direct"
$env:GONOSUMDB="github.com/vault-thirteen/auxie"
go mod tidy
Remove-Item Env:\GOPROXY, Env:\GONOSUMDB


$env:GOPROXY="direct"
$env:GONOSUMDB="github.com/vault-thirteen/auxie"
go mod vendor
Remove-Item Env:\GOPROXY, Env:\GONOSUMDB
