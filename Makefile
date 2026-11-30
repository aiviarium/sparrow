# Targets that are not part of the normal test runs. Everything else runs
# with the go, npm and node commands in go/README.md, ts/README.md and CI.

.PHONY: bench-hub web

# The hub at fleet scale over the mem binding: 100 nodes x 100 feature
# facets and the 300-node shape of rookery spike 5, with 20 see-everything
# sessions each (go/hub/scale_test.go). It fails if a budget is exceeded.
bench-hub:
	cd go && go test -tags hubbench -run TestHubScale -count=1 -v -timeout 10m ./hub

# The web client the hub serves at / and the desktop shows: builds ts/ and
# client/ and copies their bundles into go/webclient/dist, which is
# committed so Go builds need no Node.
web:
	cd ts && npm run build
	cd client && npm run build
	node go/webclient/build.mjs
