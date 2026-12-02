# Let it be here for historical reasons.

# proxy.golang.org: Failed to connect to github.com port 443: Connection refused #72121
# https://github.com/golang/go/issues/72121
# opened by troian on 2025-03-06
#
# seankhliao on Mar 6, 2025
# seems to be temporary, but whatever the cause, it's GitHub's load balancer that's the one that rejects the connection, I don't think there's much that can be done about it.
# https://github.com/golang/go/issues/72121#issuecomment-2702467737

# Failed to connect to github.com port 443 after 6 ms: Could not connect to server #83494
# https://github.com/golang/go/issues/83494
# opened by vault-thirteen on 2026-11-29
#
# @seankhliao 3d ago
# thats a github problem
# https://github.com/golang/go/issues/83494#issuecomment-7262953746

$env:GOPROXY="direct"
$env:GONOSUMDB="github.com/vault-thirteen/auxie"

go mod tidy
go mod vendor

Remove-Item Env:\GOPROXY, Env:\GONOSUMDB
