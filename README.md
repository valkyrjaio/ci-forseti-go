<p align="center"><a href="https://valkyrja.io" target="_blank">
    <img src="https://raw.githubusercontent.com/valkyrjaio/art/refs/heads/26.x/long-banner/orange/go.png" width="100%">
</a></p>

# Valkyrja Forseti (Go)

The Go harness for the test vectors of
[`valkyrjaio/forseti`][forseti url]. A vector states one behavior of Valkyrja as
data, and every language port runs the same vectors.

<p>
    <a href="https://pkg.go.dev/github.com/valkyrjaio/ci-forseti-go/v27"><img src="https://pkg.go.dev/badge/github.com/valkyrjaio/ci-forseti-go/v27.svg" alt="Go Reference"></a>
    <a href="https://github.com/valkyrjaio/ci-forseti-go/releases"><img src="https://img.shields.io/github/v/release/valkyrjaio/ci-forseti-go" alt="Latest Version"></a>
    <a href="https://github.com/valkyrjaio/ci-forseti-go/blob/master/LICENSE.md"><img src="https://img.shields.io/github/license/valkyrjaio/ci-forseti-go.svg" alt="License"></a>
    <a href="https://github.com/valkyrjaio/ci-forseti-go/actions/workflows/ci.yml?query=branch%3Amaster"><img src="https://github.com/valkyrjaio/ci-forseti-go/actions/workflows/ci.yml/badge.svg?branch=master" alt="CI Status"></a>
    <a href="https://coveralls.io/github/valkyrjaio/ci-forseti-go?branch=master"><img src="https://coveralls.io/repos/github/valkyrjaio/ci-forseti-go/badge.svg?branch=master" alt="Coverage Status"></a>
    <a href="https://sonarcloud.io/summary/new_code?id=valkyrjaio_ci-forseti-go"><img src="https://sonarcloud.io/api/project_badges/measure?project=valkyrjaio_ci-forseti-go&metric=sqale_rating" alt="Maintainability Rating"></a>
</p>

Installation
------------

```bash
go get github.com/valkyrjaio/ci-forseti-go/v27
```

Versioning and Release Process
------------------------------

This package follows [semantic versioning][semantic versioning url] with a
major release every year, and support for each major version for 2 years
from the date of release.

For more information see our
[Versioning and Release Process documentation][Versioning and Release Process url].

Contributing
------------

This package is an open-source, community-driven project.

See [`CONTRIBUTING.md`][contributing url] for the submission process and
[`VOCABULARY.md`][vocabulary url] for the terminology used across Valkyrja.

Security Issues
---------------

If you discover a security vulnerability, please follow our
[disclosure procedure][security vulnerabilities url].

License
-------

This package is open-source software licensed under the
[MIT license][MIT license url]. See [`LICENSE.md`](./LICENSE.md).

[forseti url]: https://github.com/valkyrjaio/forseti
[vocabulary url]: https://github.com/valkyrjaio/.github/blob/26.x/VOCABULARY.md
[contributing url]: https://github.com/valkyrjaio/.github/blob/26.x/CONTRIBUTING.md
[security vulnerabilities url]: https://github.com/valkyrjaio/.github/blob/26.x/SECURITY.md
[Versioning and Release Process url]: https://github.com/valkyrjaio/architecture/blob/26.x/convention/VERSIONING.md
[semantic versioning url]: https://semver.org/
[MIT license url]: https://opensource.org/licenses/MIT
