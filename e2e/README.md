# ![HAProxy](../assets/images/haproxy-weblogo-210x49.png "HAProxy")

## e2e Testing

testing can be done in two ways, locally if HAProxy is installed, or in docker image

## local machine

```bash
go test -tags integration ./...
```

or

```bash
make e2e
```

## docker environment

```bash
DOCKER_HAPROXY_VERSION=3.5 make e2e-docker
```

where DOCKER_HAPROXY_VERSION is set to desired version of HAProxy, 3.5 if omitted
