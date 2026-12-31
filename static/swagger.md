# API documentations

## What's this for

API documentations using OpenAPI specification. Swagger is a set of open-source tools built around the OpenAPI Specification that can help you design, build, document and test REST APIs right into your service.

## Swagger.json

The APIs are defined here. This is read by the swagger-ui generator.

## Embedding

The files under `static/swagger` are embedded into the binary with `//go:embed` (see `static/static.go`) and served at `/docs/`. Keep `.map` source maps out of `static/`: browsers fetch them only with DevTools open, and they add ~18 MB to the binary.

## References

1. [swagger editor docker](https://hub.docker.com/r/swaggerapi/swagger-editor/)
2. [swagger-editor](https://editor.swagger.io/)
3. [OpenAPI specification](https://swagger.io/resources/open-api/)
4. [go-resource](https://github.com/newm4n/go-resource)