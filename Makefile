PROJECT_PATH=${PWD}
DOCKER_HAPROXY_VERSION?=3.5
SWAGGER_VERSION=v0.32.3
GO_VERSION:=${shell go mod edit -json | jq -r .Go}
GOLANGCI_LINT_VERSION=2.15.0
CHECK_COMMIT=5.7.1
GO_METHOD_GEN_VERSION:=${shell go mod edit -json | jq -r '.Require[] | select(.Path == "github.com/haproxytech/go-method-gen") | .Version'}
GOFUMPT_VERSION:=${shell go mod edit -json | jq -r '.Require[] | select(.Path == "mvdan.cc/gofumpt") | .Version'}
GOTEST_VERSION=v1.0.4

.PHONY: test
test:
	go test ./...

.PHONY: test-equal
test-equal:
	go test -tags equal ./...

.PHONY: e2e
e2e:
	go install github.com/oktalz/gotest@${GOTEST_VERSION}
	gotest -t integration

.PHONY: e2e-docker
e2e-docker:
	docker build -f e2e/Dockerfile --build-arg GO_VERSION=${GO_VERSION} --build-arg HAPROXY_VERSION=${DOCKER_HAPROXY_VERSION} --build-arg GOTEST_VERSION=${GOTEST_VERSION} -t client-native-test:${DOCKER_HAPROXY_VERSION} .
	docker run --rm -t client-native-test:${DOCKER_HAPROXY_VERSION}

# config-parser auto-generated types
.PHONY: gentypes
gentypes:
	cd config-parser && go run generate/*.go ${PROJECT_PATH}/config-parser

.PHONY: spec
spec:
	go run cmd/specification/*.go -file specification/haproxy-spec.yaml > specification/build/haproxy_spec.yaml

.PHONY: models
models: gentypes spec swagger-check go-method-gen-check
	rm -rf models/*.go
	./bin/swagger generate model --additional-initialism=FCGI -f ${PROJECT_PATH}/specification/build/haproxy_spec.yaml -r ${PROJECT_PATH}/specification/copyright.txt -m models -t ${PROJECT_PATH}
	./bin/go-method-gen --go-method-gen-version=${GO_METHOD_GEN_VERSION} --header-file=specification/copyright.txt --scan=models --debug --overrides=models/funcs/overrides.yaml && find ./generated -name "*.go" -exec cp {} ./models \; && rm -rf generated
	go run cmd/struct_equal_generator/*.go -l ${PROJECT_PATH}/specification/copyright.txt ${PROJECT_PATH}/models
	go run cmd/struct_tags_checker/*.go ${PROJECT_PATH}/models
	go run cmd/kubebuilder_marker_generator/*.go  ${PROJECT_PATH}/models
	go run cmd/server_params_runtime/*.go ${PROJECT_PATH}/models
	go run cmd/defaults-setter/main.go ${PROJECT_PATH}/specification/build/haproxy_spec.yaml ${PROJECT_PATH}/models
	$(MAKE) gofumpt

.PHONY: go-method-gen-check
go-method-gen-check:
	@GO_METHOD_GEN_BIN_NAME="go-method-gen"; \
	GO_METHOD_GEN_GITHUB="github.com/haproxytech/go-method-gen/cmd/go-method-gen@${GO_METHOD_GEN_VERSION}"; \
	if [ -f "$$GO_METHOD_GEN_BIN_NAME" ]; then \
		echo "✅ $$GO_METHOD_GEN_BIN_NAME already installed"; \
	else \
		GOBIN=$(PWD)/bin go install $$GO_METHOD_GEN_GITHUB && \
		echo "✅ $$GO_METHOD_GEN_BIN_NAME installed"; \
	fi

.PHONY: swagger-check
swagger-check:
	cd bin; SWAGGER_VERSION=${SWAGGER_VERSION} sh swagger-check.sh

.PHONY: lint
lint:
	cd bin;GOLANGCI_LINT_VERSION=${GOLANGCI_LINT_VERSION} sh lint-check.sh
	bin/golangci-lint run --timeout 5m --color always --max-issues-per-linter 0 --max-same-issues 0

.PHONY: lint-yaml
lint-yaml:
	docker run --rm -v ${PROJECT_PATH}:/data cytopia/yamllint .

.PHONY: gofumpt
gofumpt:
	go install mvdan.cc/gofumpt@${GOFUMPT_VERSION}
	gofumpt -l -w .

# rewrites the module major in all files: make module-major V=36
# after a cherry-pick from a branch on another major: make module-major V=35 FROM=36
.PHONY: module-major
module-major:
	sh bin/set-module-major.sh $(V) $(FROM)

.PHONY: go-licenses
go-licenses:
	go install github.com/google/go-licenses@v1.6.0

.PHONY: check-commit
check-commit:
	cd bin;CHECK_COMMIT=${CHECK_COMMIT} sh check-commit.sh
	bin/check-commit
