.PHONY: build clean deploy

build:
	env GOARCH=amd64 GOOS=linux CGO_ENABLED=0 go build -tags lambda.norpc -ldflags="-s -w" -o bootstrap ./bot

clean:
	rm -rf ./bin ./bootstrap

deploy: clean build
	sls deploy --verbose
