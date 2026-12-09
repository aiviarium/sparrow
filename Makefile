# Targets that are not part of the normal test runs. Everything else runs
# with the go, npm and node commands in go/README.md, packages/*/README.md and CI.

.PHONY: bench-hub

# The hub at fleet scale over the mem binding: 100 nodes x 100 feature
# facets and 300 nodes with three facets each, with 20 see-everything
# sessions each (go/hub/scale_test.go). It fails if a budget is exceeded.
bench-hub:
	cd go && go test -tags hubbench -run TestHubScale -count=1 -v -timeout 10m ./hub
