OPENAPI := tsp-output/@typespec/openapi3/openapi.yaml

.PHONY: generate openapi

generate: openapi
	go run -mod=mod github.com/ogen-go/ogen/cmd/ogen -config ogen.yml -target internal/api -package api -clean $(OPENAPI)
	go mod tidy

openapi:
	./node_modules/.bin/tsp compile .
